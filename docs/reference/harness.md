# 多 Agent 分工（精简版）

沿用 astrolabe 的全 Google Gemini 分层映射（详见 astrolabe `docs/reference/harness.md`），按「库」的特点精简：

| 阶段 | 角色 | 默认模型 | 权限 | 输入 |
| :--- | :--- | :--- | :--- | :--- |
| 设计 | 主控 | `Gemini Neon (High)`（主会话） | 写 `docs/design/`、`docs/decisions/` | 用户需求 |
| 编码 / TDD | `coder` | `Gemini Helium (Medium)`；并发/性能难点升 `Gemini Neon (High)` | 写代码与测试，跑 `make check` | 设计文档 + 目标包 |
| 门禁 | 脚本 | `make verify`（0 Token） | 只执行 | — |
| CR | `reviewer` | `Gemini Carbon (High)`，全新独立上下文 | **严格只读** | `git diff master` + 设计文档 + `make verify` 输出 |
| 回流 | `scribe` | `Gemini Helium (Low)` | 写 `docs/`、`CHANGELOG.md`、`README.md` | diff 摘要 |

- **Fast**（文档/小修）：直做 → `make verify`。
- **Standard**（新包/新 API）：设计 → coder → verify → reviewer → 回流。
- `git commit / push / tag` 由主控在用户确认后执行。
