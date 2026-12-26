# Changelog

格式参考 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)，版本遵循 [SemVer](https://semver.org/lang/zh-CN/)。

## [Unreleased]

## [0.1.0] - 2026-12-26

### Changed

- 仓库重置为跨仓通用基础库：module 改为 `github.com/Jcduhdt/sharp-lib`，`go 1.27.0`；旧学习代码归档至 tag `archive/legacy-2024`。

### Added

- 工程体系：`AGENTS.md`、`make verify`（fmt / boundary / vet / race / 覆盖率 / gosec / govulncheck）、GitHub Actions CI、ADR 0001、轻量设计文档模板。
- `encoding/jsonx`：泛型编解码、严格模式（拒绝未知字段）、默认不转义 HTML、`Pretty` 调试输出与原子文件读写（底层采用 `bytedance/sonic`，见 ADR 0002）。
- `concurrency/async`：零依赖并发原语 `Group`（并发上限 + 首个错误取消 + panic 转 `*PanicError`）、`Map`（保序并发映射）、`Future`（`Run`/`Await`）与安全 `Go`。
