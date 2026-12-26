# 0002: `encoding/jsonx` 底层选用 `bytedance/sonic`

- 日期：2026-12-26
- 状态：已采纳

## 背景

`encoding/jsonx` 为通用 JSON 编解码封装包。用户希望优先考虑性能，同时提出「对成熟开源库是否可以直接用别名，方便以后切换」。

## 决定

1. 底层实现引入 `github.com/bytedance/sonic`（`v1.16.0`，Apache-2.0，支持 Go 1.27，非 amd64/arm64 平台自动回退标准库）。
2. 将 `github.com/bytedance/sonic` 登记到 `docs/deps-allowlist.txt`。
3. **关于别名策略**：
   - **函数**不做 `var Unmarshal = sonic.Unmarshal` 式的直接暴露，而做薄包装（泛型、严格模式、不转义 HTML、原子写文件等语义统一由 `jsonx` 定义），避免把三方实现细节渗给调用方。
   - **基础类型**（`RawMessage`、`Number`）直接 alias 标准库 `encoding/json` 的类型（`type RawMessage = json.RawMessage`），既零开销，又不会在调用方 API 签名中泄露 `sonic` 类型；以后替换后端（如切回标准库 `encoding/json/v2`）时，调用方零改动。

## 原因与取舍

- 优点：在 amd64/arm64 上编解码性能优于标准库 `encoding/json`；Apache-2.0 许可友好；调用方无需直接依赖 `sonic`。
- 代价/风险：引入 `sonic` 及其汇编/JIT 间接依赖（`sonic/loader`、`golang-asm`、`base64x`、`cpuid` 等）；跨平台或 Go 大版本升级时需关注 `sonic` 兼容性更新。
- 放弃的备选方案：纯标准库 `encoding/json`（首版优先性能，后续若遇兼容问题可无缝切回）；直接透传 `sonic` 类型别名（会泄露三方依赖）。
