# 设计：`concurrency/async`

- 日期：2026-12-26
- 状态：已实现

## 1. 目标与非目标

- 目标：提供零依赖的常用并发原语——`Group`（并发上限 + `context` 取消 + panic 自动转 error）、`Map`（保序并发映射）、`Future`（异步执行 + 可取消等待）、`Go`（安全替代裸 `go` 关键字）。
- 非目标：不实现通用 Actor/调度器或分布式任务队列；不引入第三方并发库。

## 2. 导出 API 草案

```go
type PanicError struct {
    Value any
    Stack []byte
}
func (e *PanicError) Error() string

type GroupOption func(*groupConfig)
func WithLimit(n int) GroupOption
func NewGroup(ctx context.Context, opts ...GroupOption) (*Group, context.Context)
func (g *Group) Go(fn func(ctx context.Context) error)
func (g *Group) Wait() error

func Map[In, Out any](ctx context.Context, items []In, limit int, fn func(ctx context.Context, item In) (Out, error)) ([]Out, error)

type Future[T any] struct { ... }
func Run[T any](ctx context.Context, fn func(ctx context.Context) (T, error)) *Future[T]
func (f *Future[T]) Await(ctx context.Context) (T, error)

type GoOption func(*goConfig)
func OnPanic(fn func(*PanicError)) GoOption
func Go(fn func(), opts ...GoOption)
```

## 3. 关键取舍

- 底层实现 / 依赖：纯 Go 标准库（零三方依赖），panic 恢复与取消语义完全可控。
- 并发上限控制：`WithLimit(n)` 使用带缓冲 channel 作为信号量；在 `g.Go` 投递前获取槽位并响应 `g.ctx.Done()`，避免海量任务提交时堆积大量等待 goroutine。
- 错误处理：任务内发生 panic 自动恢复为 `*PanicError`（含 `debug.Stack()`），通过 `errors.As` 可识别；`Group` 保留第一个错误并立刻取消派生 `ctx`。
- 并发安全：所有原语通过 `go test -race` 校验，尊重 `context` 取消并及时释放派生 `ctx`。

## 4. 验收标准

- [x] 每个导出标识符有 godoc + `Example`
- [x] 覆盖率 ≥ 80%，`make verify` 通过
- [x] 覆盖并发上限、保序、首个错误取消、panic 恢复、`Future` 取消等待、`Go` 捕获 panic
