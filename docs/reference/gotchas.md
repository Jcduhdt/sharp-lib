# 已踩坑速查（Gotchas）

只记录**可复现、以后排障或换机还会遇到**的坑与结论。

## 1. `govulncheck` 需要联网

- **现象**：离线或受限网络下 `make security` 报 `fetching vulnerabilities ... no such host`。
- **解决**：联网后重跑；CI 环境不受影响。
