# sharp-lib 能力索引（自动生成）

> 本文件由 `make catalog` 从源码 godoc 自动生成，**请勿手改**。
> 写任何通用辅助逻辑前，先检索本页：已有就直接复用，缺口且通用就补到对应包并重新运行 `make catalog`。

## 包总览

| 包路径 | 简介 |
| :--- | :--- |
| `concurrency/async` | Package async 提供零依赖的常用并发原语，统一保证： 尊重 context 取消、支持并发上限控制、panic 自动恢复不外溢。 |
| `encoding/jsonx` | Package jsonx 提供便捷、高性能的 JSON 编解码与原子文件读写封装。 |

## 导出能力清单

### `concurrency/async`

导入：`import "github.com/Jcduhdt/sharp-lib/concurrency/async"`

```go
func Go(fn func(), opts ...GoOption)
func Map[In, Out any](ctx context.Context, items []In, limit int, ...) ([]Out, error)
type Future[T any] struct{ ... }
    func Run[T any](ctx context.Context, fn func(ctx context.Context) (T, error)) *Future[T]
type GoOption func(*goConfig)
    func OnPanic(fn func(*PanicError)) GoOption
type Group struct{ ... }
    func NewGroup(ctx context.Context, opts ...GroupOption) (*Group, context.Context)
type GroupOption func(*groupConfig)
    func WithLimit(n int) GroupOption
type PanicError struct{ ... }
```

### `encoding/jsonx`

导入：`import "github.com/Jcduhdt/sharp-lib/encoding/jsonx"`

```go
func Marshal(v any) ([]byte, error)
func MarshalString(v any) (string, error)
func Pretty(v any) string
func ReadFile[T any](path string) (T, error)
func Unmarshal[T any](data []byte) (T, error)
func UnmarshalStrict[T any](data []byte) (T, error)
func UnmarshalString[T any](s string) (T, error)
func WriteFile(path string, v any, perm fs.FileMode) (retErr error)
type Number = json.Number
type RawMessage = json.RawMessage
```

