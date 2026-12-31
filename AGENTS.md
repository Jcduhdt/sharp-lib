---
description: sharp-lib 仓库定位、边界红线、固定命令与 AI 协作入口（Harness v2）
---

# sharp-lib · AGENTS 入口

`sharp-lib` 是个人跨仓库共享的 Go 通用基础库（无业务、无状态）。回复、注释与 Commit 描述使用简体中文（Conventional Commits 前缀用英文）。
跨项目开发流程（双模式 × 3 阶段、四象限测试、CR 三级分诊与强模型路由）以本地知识库 `personal-assistant/开发/通用开发流程.md` 为唯一信息源。

## 1. 先查索引，少扫无关文件
- **已有能力速查（自动生成）**：`docs/catalog.md`（写新通用能力前先检索）
- 跨仓开发与发版标准流程：`docs/workflow.md`
- 决策 / 包设计 / 踩坑：`docs/decisions/` · `docs/design/` · `docs/reference/gotchas.md`
- 独立只读 CR 规范：`.agents/skills/cr-gate/SKILL.md`

## 2. 边界红线（硬约束，由 `boundary-check` 与 `.githooks` 自动拦截）
- **准入**：只放无业务、无状态、跨项目可复用能力；禁全局可变状态、业务结构体或路径约定。
- **布局与隔离**：`<group>/<pkg>` 分组（禁 `utils/`、`common/`）；能力包间**严禁互相 import**；禁 `package main`。
- **依赖克制**：生产代码仅允许标准库、`golang.org/x/*` 与 `docs/deps-allowlist.txt` 白名单；导出 API 禁暴露三方类型；严禁在 `go.mod` 提交本地 `replace`（本地联调用不提交的 `go.work`）。

## 3. 固定命令入口（0 Token 硬门禁）
- `make check` — 快速自检（`fmt-check` + `boundary-check` + `vet` + `test -race` + 覆盖率 ≥ 80%）
- `make verify` — 全量门禁（`check` + `gosec` + `govulncheck`，进 `.githooks/pre-push` 与 CI）
- `make hooks` — 启用仓内 `.githooks/`；`make catalog` — 从 godoc 刷新 `docs/catalog.md`
- `make new-design PKG=<group>/<pkg>` — 新增轻量包设计；`make release TAG=vX.Y.Z [PUSH=1]` — 校验并打正式 tag

## 4. 质量与分支
- 导出标识符必有 godoc + 至少一个 `Example` 测试；并发代码必须尊重 `context`、无 goroutine 泄漏、带 `-race`。
- 短分支 PR 合入 `master`（禁直推 `master`）；新增包/破坏性 API 须过独立只读 `cr-gate`（`Gemini Carbon (High)`）。
