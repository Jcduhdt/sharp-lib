---
name: cr-gate
description: >-
  在 sharp-lib 仓库提交 PR 或合并代码前使用。先跑确定性门禁 make verify，
  再按清单审查 API 设计、并发正确性、安全、依赖与文档回流。
---

# CR 固定门禁与审查 Runbook

**原则**：先跑通确定性脚本门禁，再做语义审查。

## 第 1 步：确定性门禁

```bash
make verify
```

依次执行 `fmt-check` → `boundary-check`（包隔离 / 依赖白名单 / 禁 main）→ `vet` → `test -race` → `cover`（每包 ≥ 80%）→ `gosec` → `govulncheck`。任一步失败或工具缺失须明确报告，不得宣称通过。

## 第 2 步：语义 CR 清单（对照 `git diff master` 与 `docs/design/`）

- [ ] **预期对齐**：实现与设计文档 API 一致，无偷渡无关改动。
- [ ] **API 质量**：命名符合 Go 惯例；零值可用或有明确构造函数；不暴露三方类型；错误可用 `errors.Is/As` 判断；导出项均有 godoc + `Example`。
- [ ] **并发正确性**：尊重 `context` 取消；无 goroutine 泄漏；panic 不外溢；无数据竞争；channel 关闭归属清晰。
- [ ] **安全**：文件写入原子且权限合理；无路径穿越；无硬编码敏感信息；错误信息不泄露敏感路径。
- [ ] **依赖与供应链**：新增三方库已写 ADR 并登记白名单；来源、维护状态、许可证可接受。
- [ ] **回流**：`CHANGELOG.md`、`README.md` 能力表、`docs/decisions/`、`docs/reference/gotchas.md` 按需更新。

## 第 3 步：输出结论

按「结论（通过 / 阻塞）/ 阻塞问题（文件:行号）/ 建议改进 / 待人工确认项」四栏汇报。
