# 跨仓开发与发版标准流程

本文件是 `sharp-lib` 与所有使用方仓库（如 `astrolabe`）协作的**单一信息源**。

## 0. 先检索，再决定写哪里

任何业务仓需要通用工具能力时，**先查 [docs/catalog.md](catalog.md)**（或在本地运行 `go doc` / 搜索关键字）：

- **已有且够用**：直接复用。
- **已有但缺小功能 / 有 bug**：在 `sharp-lib` 对应包补充或优化，不另起炉灶。
- **没有**：按第 1 节判断是否放进 `sharp-lib`。

## 1. 准入时机（3 类场景）

1. **直接写进 `sharp-lib`**：需求本身就是边界清晰的纯基础能力（如 `retry`、`errx`、`timex`），无业务上下文。
2. **先在业务仓写，稳定后再抽**：写业务途中顺手写的辅助函数，API 还在摸索期时先放业务仓 `internal/`；稳定确认为通用能力后再迁进 `sharp-lib`，避免为了改参数反复发版。
3. **不进 `sharp-lib`**：带业务结构体、固定目录约定（如 XDG 路径）、或只服务单个 CLI 的胶水代码。

## 2. 轻量基础仓流程（不套用重型 SDD）

- **新增能力包 / 破坏性 API**：短分支 `feat/<pkg>` → 写轻量 `docs/design/<group>-<pkg>.md` → TDD → `make verify` + `make catalog` → 独立只读 CR → PR。
- **小改动 / 补函数 / patch 修复**：跳过设计文档，直接 TDD（含回归测试）→ `make verify` + `make catalog` → 独立只读 CR → PR。

## 3. 标准 6 步跨仓闭环

1. **`sharp-lib` 开分支开发**：`feat/<slug>` 完成实现、测试、`make verify` 与 `make catalog`，推送分支。
2. **本地快速联调（可选）**：在上层目录用**不提交**的 `go.work`（`go work init ./astrolabe ./sharp-lib`）直接跑业务仓测试，确认 API 顺手。
3. **业务仓功能分支引伪版本验证**：
   ```bash
   go get github.com/Jcduhdt/sharp-lib@feat/<slug>
   ```
   不用手打临时 tag；Go 会自动解析为精确 commit 的伪版本，CI 也能拉到。
4. **发现问题回 `sharp-lib` 分支改**：推新 commit，业务仓再执行一次 `go get ...@feat/<slug>` 刷新，直到真实场景跑通。
5. **`sharp-lib` 合入并发正式 tag**：PR 合入 `master`（CI 全绿）→ 更新 `CHANGELOG.md`（与必要时的 `README.md`）→ 在 `master` 执行：
   ```bash
   make release TAG=vX.Y.Z PUSH=1
   ```
6. **业务仓切正式 tag 再合入 `master`**：
   ```bash
   go get github.com/Jcduhdt/sharp-lib@vX.Y.Z && go mod tidy
   ```
   CI 全绿后才允许合并回业务仓 `master`。

> **硬红线**：业务仓 `master` 严禁依赖 `sharp-lib` 的伪版本或 `-rc` 预发布 tag（功能分支上允许）。

## 4. 正式 tag 门槛（4 条同时满足）

1. `sharp-lib` 已通过 `make verify`（覆盖率 ≥ 80%、`boundary-check`、`vet`、`-race`、`gosec`、`govulncheck`）。
2. 已通过独立只读 CR（并发 / 安全 / API 设计改动用 `Gemini Carbon (High)`）。
3. **至少 1 个真实业务仓已用分支伪版本跑通**。
4. PR 已合入 `master`，`CHANGELOG.md` 已包含对应版本章节（`v0.x` 阶段破坏性变更须标明 `Breaking`）。

## 5. 版本号规范（SemVer）

- **patch（`v0.1.1`）**：向后兼容的修复、内部优化、文档修正。
- **minor（`v0.2.0`）**：新增包或导出 API；`v0.x` 阶段允许破坏性变更但须写进 `CHANGELOG.md`。
- **major（`v1.0.0`）**：在至少 2 个项目稳定使用且 API 不再频繁变动后再升。
- **避坑**：Go proxy 会永久缓存已拉取的 tag，**永远不要删除或强推覆盖已有 tag**。
