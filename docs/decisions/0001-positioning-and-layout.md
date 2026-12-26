# 0001: 定位、布局与工程约定

- 日期：2026-12-26
- 状态：已采纳

## 背景

原 `sharp-lib` 仓库为 Go plugin / Lua 插件学习代码（`module sharp-lib`，无法被其它仓引用）。现需要一个被个人所有 Go 仓库共享的通用基础库。旧内容已归档为 tag `archive/legacy-2024`。

## 决定

1. **定位**：无业务、无状态、跨项目可复用的能力。准入从宽——觉得通用就写，长期无人使用再删。
2. **旧仓处置**：原仓重置，旧代码仅保留在归档 tag。
3. **模块**：单模块 `github.com/Jcduhdt/sharp-lib`，`go 1.27.0`；仅当某包需要重型三方依赖时才拆子模块。
4. **可见性**：公开仓库，使用方 `go get` 零配置（无需 `GOPRIVATE` 与 CI 密钥）。
5. **布局**：按大类分组 `<group>/<pkg>`（`encoding/jsonx`、`concurrency/async`…）；与标准库同名的包加 `x` 后缀；能力包之间禁止互相 import，共享实现放 `internal/`。
6. **依赖**：生产代码只用标准库与 `golang.org/x/*`；其它三方库须写 ADR 并登记到 `docs/deps-allowlist.txt`。导出 API 不暴露三方类型。
7. **版本**：SemVer tag + `CHANGELOG.md`；`v0.x` 阶段允许 minor 破坏性变更；本地联调用不提交的 `go.work`。
8. **质量**：`make verify` = fmt + boundary + vet + race + 覆盖率 ≥ 80% + gosec + govulncheck，与 CI 一致；导出 API 必须有 godoc + `Example`。
9. **流程**：每个包一份轻量 `docs/design/<group>-<pkg>.md` → TDD → verify → 独立只读 CR → PR。
10. **与 astrolabe 关系**：单向依赖 `astrolabe → sharp-lib`；先发 `v0.1.0`（jsonx + async），再在 astrolabe 首个工具中实际使用。

## 原因与取舍

- 优点：使用方零配置；边界与依赖由脚本强制，不靠自觉；包内藏三方实现，后续可无痛替换。
- 代价/风险：公开仓库需注意不提交任何个人敏感信息；分组布局比扁平多一层导入路径。
- 放弃的备选方案：扁平顶层包布局；私有仓 + `GOPRIVATE`；每包独立子模块。
