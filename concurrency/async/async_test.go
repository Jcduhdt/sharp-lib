package async_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Jcduhdt/sharp-lib/concurrency/async"
)

func TestGroupLimitAndSuccess(t *testing.T) {
	const limit = 3
	var cur, peak atomic.Int32
	var total atomic.Int32

	g, _ := async.NewGroup(context.Background(), async.WithLimit(limit))
	for range 20 {
		g.Go(func(ctx context.Context) error {
			n := cur.Add(1)
			for {
				p := peak.Load()
				if n <= p || peak.CompareAndSwap(p, n) {
					break
				}
			}
			time.Sleep(5 * time.Millisecond)
			cur.Add(-1)
			total.Add(1)
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total.Load() != 20 {
		t.Fatalf("total got %d, want 20", total.Load())
	}
	if peak.Load() > limit {
		t.Fatalf("peak concurrency %d exceeded limit %d", peak.Load(), limit)
	}
}

func TestGroupFirstErrorCancels(t *testing.T) {
	sentinel := errors.New("boom")
	g, gctx := async.NewGroup(context.Background(), async.WithLimit(2))
	cancelled := make(chan struct{})

	g.Go(func(ctx context.Context) error {
		<-ctx.Done()
		close(cancelled)
		return ctx.Err()
	})
	g.Go(func(ctx context.Context) error {
		time.Sleep(10 * time.Millisecond)
		return sentinel
	})

	err := g.Wait()
	if !errors.Is(err, sentinel) {
		t.Fatalf("got err %v, want %v", err, sentinel)
	}
	select {
	case <-cancelled:
	default:
		t.Fatal("expected sibling task to observe cancellation")
	}
	if gctx.Err() == nil {
		t.Fatal("expected group context to be cancelled")
	}
}

func TestGroupPanicRecovered(t *testing.T) {
	g, _ := async.NewGroup(context.Background())
	g.Go(func(ctx context.Context) error {
		panic("kaboom")
	})

	err := g.Wait()
	var pe *async.PanicError
	if !errors.As(err, &pe) {
		t.Fatalf("expected *PanicError, got %T: %v", err, err)
	}
	if pe.Value != "kaboom" || !strings.Contains(pe.Error(), "kaboom") {
		t.Fatalf("unexpected PanicError: %v", pe)
	}
}

func TestGroupSkipsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var ran atomic.Bool
	g, _ := async.NewGroup(ctx, async.WithLimit(1))
	g.Go(func(ctx context.Context) error {
		ran.Store(true)
		return nil
	})
	if err := g.Wait(); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if ran.Load() {
		t.Fatal("expected task to be skipped when context already cancelled")
	}
}

func TestPanicErrorUnwrap(t *testing.T) {
	sentinel := errors.New("inner err")
	g, _ := async.NewGroup(context.Background())
	g.Go(func(ctx context.Context) error {
		panic(sentinel)
	})
	err := g.Wait()
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected errors.Is to match sentinel, got %v", err)
	}
}

func TestMapOrderAndErrors(t *testing.T) {
	in := []int{1, 2, 3, 4, 5}
	out, err := async.Map(context.Background(), in, 2, func(ctx context.Context, v int) (int, error) {
		time.Sleep(time.Duration(6-v) * time.Millisecond)
		return v * 10, nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []int{10, 20, 30, 40, 50}
	for i := range want {
		if out[i] != want[i] {
			t.Fatalf("out[%d] = %d, want %d", i, out[i], want[i])
		}
	}

	// 空输入
	empty, err := async.Map(context.Background(), []int(nil), 2, func(ctx context.Context, v int) (int, error) {
		return v, nil
	})
	if err != nil || empty != nil {
		t.Fatalf("expected nil, nil for empty input, got %v, %v", empty, err)
	}

	// 返回错误
	sentinel := errors.New("bad item")
	if _, err := async.Map(context.Background(), in, 2, func(ctx context.Context, v int) (int, error) {
		if v == 3 {
			return 0, sentinel
		}
		return v, nil
	}); !errors.Is(err, sentinel) {
		t.Fatalf("got err %v, want %v", err, sentinel)
	}

	// 已取消 context
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := async.Map(ctx, in, 1, func(ctx context.Context, v int) (int, error) {
		return v, nil
	}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestFuture(t *testing.T) {
	f := async.Run(context.Background(), func(ctx context.Context) (string, error) {
		return "ok", nil
	})
	got, err := f.Await(context.Background())
	if err != nil || got != "ok" {
		t.Fatalf("got %q, %v; want ok, nil", got, err)
	}

	// panic 恢复
	fp := async.Run(context.Background(), func(ctx context.Context) (int, error) {
		panic("future panic")
	})
	_, err = fp.Await(context.Background())
	var pe *async.PanicError
	if !errors.As(err, &pe) {
		t.Fatalf("expected *PanicError, got %T: %v", err, err)
	}

	// Await 取消
	slow := async.Run(context.Background(), func(ctx context.Context) (int, error) {
		time.Sleep(100 * time.Millisecond)
		return 1, nil
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if _, err := slow.Await(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded, got %v", err)
	}
	// 等待后台任务结束，避免测试退出后仍运行
	_, _ = slow.Await(context.Background())
}

func TestGoRecover(t *testing.T) {
	got := make(chan *async.PanicError, 1)
	async.Go(func() {
		panic("bg boom")
	}, async.OnPanic(func(pe *async.PanicError) {
		got <- pe
	}))

	select {
	case pe := <-got:
		if pe.Value != "bg boom" {
			t.Fatalf("got panic value %v, want bg boom", pe.Value)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for panic callback")
	}
}

func ExampleNewGroup() {
	g, _ := async.NewGroup(context.Background(), async.WithLimit(2))
	var sum atomic.Int32
	for i := 1; i <= 3; i++ {
		n := int32(i)
		g.Go(func(ctx context.Context) error {
			sum.Add(n)
			return nil
		})
	}
	fmt.Println(g.Wait(), sum.Load())
	// Output: <nil> 6
}

func ExampleMap() {
	out, err := async.Map(context.Background(), []int{1, 2, 3}, 2, func(ctx context.Context, n int) (int, error) {
		return n * n, nil
	})
	fmt.Println(err, out)
	// Output: <nil> [1 4 9]
}

func ExampleRun() {
	f := async.Run(context.Background(), func(ctx context.Context) (int, error) {
		return 42, nil
	})
	v, err := f.Await(context.Background())
	fmt.Println(err, v)
	// Output: <nil> 42
}

func ExampleGo() {
	done := make(chan struct{})
	async.Go(func() {
		panic("ignored")
	}, async.OnPanic(func(pe *async.PanicError) {
		defer close(done)
		fmt.Println("recovered:", pe.Value)
	}))
	<-done
	// Output: recovered: ignored
}
