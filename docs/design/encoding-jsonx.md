# 设计：`encoding/jsonx`

- 日期：2026-12-26
- 状态：已实现

## 1. 目标与非目标

- 目标：提供泛型 JSON 编解码、严格反序列化（拒绝未知字段）、默认不转义 `<>&` 的序列化、调试美化输出与原子文件读写；底层用 `bytedance/sonic` 提速，但对外不泄露三方类型。
- 非目标：不提供 `MustXxx`（避免业务代码中隐式 panic）；不实现 JSONPath/流式查询 DSL。

## 2. 导出 API 草案

```go
type RawMessage = json.RawMessage
type Number = json.Number

func Unmarshal[T any](data []byte) (T, error)
func UnmarshalString[T any](s string) (T, error)
func UnmarshalStrict[T any](data []byte) (T, error)

func Marshal(v any) ([]byte, error)
func MarshalString(v any) (string, error)
func Pretty(v any) string

func ReadFile[T any](path string) (T, error)
func WriteFile(path string, v any, perm fs.FileMode) error
```

## 3. 关键取舍

- 底层实现 / 依赖：`github.com/bytedance/sonic`（见 [ADR 0002](../decisions/0002-jsonx-backend-sonic.md)）；`RawMessage` / `Number` alias 标准库 `encoding/json`，方便后续无痛替换后端。
- `Marshal` / `MarshalString` / `Pretty` 默认关闭 HTML 转义（`EscapeHTML: false`），适合日志、配置与接口调试。
- `UnmarshalStrict` 使用 `DisallowUnknownFields: true` 并校验末尾无多余垃圾字节（`encoding/json` 风格语义）。
- `WriteFile` 采用「同目录临时文件 → `Chmod` → `Sync` → `Close` → `Rename`」原子写入，失败时清理临时文件。
- 错误处理：所有函数返回原始或带上下文的 `error`，`Pretty` 出错时返回错误描述字符串而非 panic。
- 并发安全：包内无全局可变状态，所有函数均为并发安全。

## 4. 验收标准

- [x] 每个导出标识符有 godoc + `Example`
- [x] 覆盖率 ≥ 80%，`make verify` 通过
- [x] 覆盖未知字段报错、HTML 不转义、原子写文件与失败路径测试
