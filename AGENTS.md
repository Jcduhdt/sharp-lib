---
description: sharp-lib 仓库定位、边界红线、固定命令与 AI 协作索引
---

# sharp-lib · AGENTS 入口

`sharp-lib` 是个人跨仓库共享的 Go 通用基础库（被 astrolabe 等仓库依赖）。所有回复、注释与 Commit 描述使用简体中文（Conventional Commits 前缀用英文）。

## 1. 先查索引，少扫无关文件

1. **已有能力速查（自动生成）**：`docs/catalog.md`（写新通用能力前先检索是否已有）
2. 跨仓开发与发版标准流程：`docs/workflow.md`
3. 定位与选型决策：`docs/decisions/`（先读 `0001`）
4. 各包设计（API 草案与取舍）：`docs/design/<group>-<pkg>.md`
5. 已踩坑速查：`docs/reference/gotchas.md`
6. 多 Agent 分工与 CR 流程：`docs/reference/harness.md`、`.agents/skills/cr-gate/SKILL.md`

## 2. 边界红线（硬约束，`make boundary-check` 自动校验）

- **准入**：只放无业务、无状态、跨项目可复用的能力；禁止业务结构体、配置/数据路径约定、全局可变状态。
- **布局**：按大类分组 `<group>/<pkg>`（如 `encoding/jsonx`、`concurrency/async`）；严禁 `utils/`、`common/` 杂物袋；与标准库同名的包加 `x` 后缀。
- **包隔离**：能力包之间**严禁互相 import**；共享实现放 `internal/`。
- **无可执行程序**：库内禁止 `package main`（示例用 `Example` 测试）。
- **依赖克制**：生产代码只允许标准库、`golang.org/x/*` 与 `docs/deps-allowlist.txt` 中登记的三方库；新增三方库须先写 ADR 再登记。测试专用依赖不受限，但须在 ADR 或 PR 中说明。
- **不泄露三方类型**：导出 API 禁止直接暴露三方库的类型；三方实现藏在包内，便于以后替换。

## 3. 固定命令入口

- `make new-design PKG=<group>/<pkg>` — 生成 `docs/design/<group>-<pkg>.md` 轻量设计文档
- `make catalog` — 从 godoc 重新生成 `docs/catalog.md`（新增/修改导出 API 后必跑）
- `make release TAG=vX.Y.Z [PUSH=1]` — 校验干净度、`CHANGELOG.md`、`make verify` 后创建正式 tag
- `make check` — 快速自检（`fmt-check` + `boundary-check` + `vet` + `test -race` + 覆盖率门槛）
- `make security` — 安全扫描（`gosec` + `govulncheck`）
- `make verify` — 全量门禁（与 GitHub Actions CI 一致）

## 4. 质量要求

- 每个导出标识符必须有 godoc 注释；每个导出函数/类型至少一个 `Example` 测试（兼作文档）。
- 每个能力包测试覆盖率 **≥ 80%**（`scripts/check-coverage.sh` 校验）。
- 并发代码必须：尊重 `context` 取消、不泄漏 goroutine、panic 不外溢；测试须带 `-race`。

## 5. 开发流程（轻量）

新增包或破坏性 API：`docs/design/<group>-<pkg>.md` → TDD → `make verify` + `make catalog` → 独立只读 CR → PR。
小改动 / 补函数：跳过设计文档，直接 TDD → `make verify` + `make catalog` → CR → PR。
完整跨仓联调与发版步骤见 `docs/workflow.md`。

## 6. 分支与发版

- **短分支 + PR 合并回 `master`**（`feat/<slug>` / `fix/<slug>` / `chore/<slug>` / `docs/<slug>`）。
- SemVer tag 发版（`v0.x` 阶段允许 minor 破坏性变更），每次发版更新 `CHANGELOG.md`。
- 严禁在 `go.mod` 提交指向本地路径的 `replace`；本地联调用不提交的 `go.work`。
