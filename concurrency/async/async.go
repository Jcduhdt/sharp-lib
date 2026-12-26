// Package async 提供零依赖的常用并发原语，统一保证：
// 尊重 context 取消、支持并发上限控制、panic 自动恢复不外溢。
package async

import (
	"context"
	"fmt"
	"runtime/debug"
	"sync"
)

// PanicError 封装任务中捕获的 panic 值及调用堆栈。
type PanicError struct {
	Value any
	Stack []byte
}

// Error 返回包含 panic 值与堆栈的错误描述。
func (e *PanicError) Error() string {
	return fmt.Sprintf("async: panic: %v\n%s", e.Value, e.Stack)
}

// Unwrap 在 panic 值实现了 error 接口时返回该 error，便于配合 errors.Is / errors.As 使用。
func (e *PanicError) Unwrap() error {
	err, _ := e.Value.(error)
	return err
}

func newPanicError(v any) *PanicError {
	return &PanicError{
		Value: v,
		Stack: debug.Stack(),
	}
}

type groupConfig struct {
	limit int
}

// GroupOption 配置 Group 行为。
type GroupOption func(*groupConfig)

// WithLimit 限制 Group 同时运行的 goroutine 上限；n <= 0 表示不限制。
// 注意：带限流时请勿在任务内部递归向同一个 Group 提交子任务，否则可能死锁。
func WithLimit(n int) GroupOption {
	return func(c *groupConfig) {
		c.limit = n
	}
}

// Group 管理一组并发任务，支持并发上限、首个错误取消派生 context 与 panic 自动转 error。
// 必须通过 NewGroup 创建，零值不可用。
type Group struct {
	ctx    context.Context
	cancel context.CancelFunc

	wg      sync.WaitGroup
	sem     chan struct{}
	errOnce sync.Once
	err     error
}

// NewGroup 创建新的 Group 及派生 context；任一任务返回错误或 panic 时会取消派生 context。
// 若 ctx 为 nil，默认使用 context.Background()。
func NewGroup(ctx context.Context, opts ...GroupOption) (*Group, context.Context) {
	if ctx == nil {
		ctx = context.Background()
	}
	var cfg groupConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	gctx, cancel := context.WithCancel(ctx)
	g := &Group{
		ctx:    gctx,
		cancel: cancel,
	}
	if cfg.limit > 0 {
		g.sem = make(chan struct{}, cfg.limit)
	}
	return g, gctx
}

// Go 在 Group 中启动一个任务。若 Group 的 context 已被取消，则记录取消错误并跳过该任务
// （若此前已有兄弟任务报错，首个错误不会被覆盖）；若设置了并发上限，会在获取槽位后才启动 goroutine。
func (g *Group) Go(fn func(ctx context.Context) error) {
	if err := g.ctx.Err(); err != nil {
		g.setErr(err)
		return
	}
	if g.sem != nil {
		select {
		case g.sem <- struct{}{}:
		case <-g.ctx.Done():
			g.setErr(g.ctx.Err())
			return
		}
	}

	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		if g.sem != nil {
			defer func() { <-g.sem }()
		}
		err := callSafe(g.ctx, fn)
		if err != nil {
			g.setErr(err)
		}
	}()
}

// Wait 阻塞等待所有已启动任务结束，释放派生 context，并返回首个错误（如有）。
func (g *Group) Wait() error {
	g.wg.Wait()
	g.cancel()
	return g.err
}

func (g *Group) setErr(err error) {
	g.errOnce.Do(func() {
		g.err = err
		g.cancel()
	})
}

func callSafe(ctx context.Context, fn func(ctx context.Context) error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = newPanicError(r)
		}
	}()
	return fn(ctx)
}

// Map 并发处理切片 items，结果严格按输入顺序返回。
// limit <= 0 表示不限制并发；任一元素返回错误或发生 panic 时会取消其它任务并返回该错误。
func Map[In, Out any](ctx context.Context, items []In, limit int, fn func(ctx context.Context, item In) (Out, error)) ([]Out, error) {
	if len(items) == 0 {
		return nil, nil
	}
	if ctx == nil {
		ctx = context.Background()
	}

	out := make([]Out, len(items))
	g, gctx := NewGroup(ctx, WithLimit(limit))
	for i, item := range items {
		if err := gctx.Err(); err != nil {
			break
		}
		idx, val := i, item
		g.Go(func(c context.Context) error {
			res, err := fn(c, val)
			if err != nil {
				return err
			}
			out[idx] = res
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// Future 表示一个异步计算的结果句柄。
// 必须通过 Run 创建，零值不可用。
type Future[T any] struct {
	done chan struct{}
	val  T
	err  error
}

// Run 异步执行 fn 并返回对应的 Future；fn 中的 panic 会被恢复为 *PanicError。
func Run[T any](ctx context.Context, fn func(ctx context.Context) (T, error)) *Future[T] {
	if ctx == nil {
		ctx = context.Background()
	}
	f := &Future[T]{
		done: make(chan struct{}),
	}
	go func() {
		defer close(f.done)
		defer func() {
			if r := recover(); r != nil {
				f.err = newPanicError(r)
			}
		}()
		f.val, f.err = fn(ctx)
	}()
	return f
}

// Await 阻塞等待 Future 完成或 ctx 被取消。
func (f *Future[T]) Await(ctx context.Context) (T, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	select {
	case <-f.done:
		return f.val, f.err
	case <-ctx.Done():
		var zero T
		return zero, ctx.Err()
	}
}

type goConfig struct {
	onPanic func(*PanicError)
}

// GoOption 配置 Go 函数的行为。
type GoOption func(*goConfig)

// OnPanic 注册后台 goroutine 发生 panic 时的回调。
func OnPanic(fn func(*PanicError)) GoOption {
	return func(c *goConfig) {
		c.onPanic = fn
	}
}

// Go 启动一个后台 goroutine，自动捕获 panic 防止打崩整个进程。
func Go(fn func(), opts ...GoOption) {
	var cfg goConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	go func() {
		defer func() {
			if r := recover(); r != nil && cfg.onPanic != nil {
				cfg.onPanic(newPanicError(r))
			}
		}()
		fn()
	}()
}
