# 已踩坑速查（Gotchas）

只记录**可复现、以后排障或换机还会遇到**的坑与结论。

## 1. `govulncheck` 需要联网

- **现象**：离线或受限网络下 `make security` 报 `fetching vulnerabilities ... no such host`。
- **解决**：联网后重跑；CI 环境不受影响。

## 2. `bytedance/sonic` 的 Go 版本上限

- **现象**：`sonic v1.16.0` 构建标签含 `!go1.28`，升级 Go 1.28+ 时若未同步升级 `sonic`，会静默退回 `encoding/json`（无编译报错）。
- **解决**：每次升级 Go 大版本时顺手检查并升级 `github.com/bytedance/sonic`。
