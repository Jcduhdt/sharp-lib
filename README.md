# sharp-lib

个人跨仓库共享的 Go 通用基础库：无业务、无状态、可在任意项目复用。

## 安装

```bash
go get github.com/Jcduhdt/sharp-lib@latest
```

## 能力目录

| 包 | 说明 | 状态 |
| :--- | :--- | :--- |
| `encoding/jsonx` | JSON 编解码便捷封装（底层 `bytedance/sonic`）与原子文件读写 | `v0.1.0` |
| `concurrency/async` | 并发原语（Group / Map / Future / Go），panic 自动恢复 | `v0.1.0` |

## 本地联调

在上层目录建立工作区（`go.work` 不提交）：

```bash
go work init ./astrolabe ./sharp-lib
```

## 开发

```bash
make help     # 查看全部命令
make verify   # 全量门禁（与 CI 一致）
```

开发约定见 [AGENTS.md](AGENTS.md)，变更记录见 [CHANGELOG.md](CHANGELOG.md)。
