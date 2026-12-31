COVER_MIN ?= 80

.PHONY: help fmt fmt-check boundary-check vet test cover security check verify hooks new-design catalog release

help: ## 显示可用命令
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

fmt: ## 使用 gofmt 格式化代码
	@gofmt -w .

fmt-check: ## 检查代码格式
	@unformatted="$$(gofmt -l .)"; \
	if [ -n "$$unformatted" ]; then \
		echo "以下文件未格式化，请运行 make fmt:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

boundary-check: ## 静态依赖边界检查（能力包禁互 import / 依赖白名单 / 禁 package main）
	@./scripts/check-boundaries.sh

vet: ## 运行静态检查
	go vet ./...

test: ## 运行单元测试（含竞态检测）
	go test -race ./...

cover: ## 覆盖率门槛校验（每个能力包 >= COVER_MIN%）
	@COVER_MIN=$(COVER_MIN) ./scripts/check-coverage.sh

security: ## 静态安全与依赖漏洞扫描（gosec + govulncheck）
	@GOBIN_DIR="$$(go env GOPATH)/bin"; \
	GOSEC="$$(command -v gosec || ([ -x "$$GOBIN_DIR/gosec" ] && echo "$$GOBIN_DIR/gosec") || true)"; \
	GOVULN="$$(command -v govulncheck || ([ -x "$$GOBIN_DIR/govulncheck" ] && echo "$$GOBIN_DIR/govulncheck") || true)"; \
	missing=0; \
	if [ -z "$$GOSEC" ]; then \
		echo "缺少 gosec，请安装: go install github.com/securego/gosec/v2/cmd/gosec@latest" >&2; \
		missing=1; \
	fi; \
	if [ -z "$$GOVULN" ]; then \
		echo "缺少 govulncheck，请安装: go install golang.org/x/vuln/cmd/govulncheck@latest" >&2; \
		missing=1; \
	fi; \
	if [ "$$missing" -ne 0 ]; then exit 1; fi; \
	"$$GOSEC" -quiet ./... && \
	"$$GOVULN" ./...

check: fmt-check boundary-check vet test cover ## 本地快速自检

verify: check security ## 全量门禁（与 GitHub Actions CI 一致）

hooks: ## 启用仓内 Git Hooks（.githooks/）
	@git config core.hooksPath .githooks && chmod +x .githooks/* && echo "已启用仓内 .githooks/"

new-design: ## 创建轻量设计文档：make new-design PKG=<group>/<pkg>
	@./scripts/new-design.sh "$(PKG)"

catalog: ## 从源码 godoc 生成可检索能力索引 docs/catalog.md
	@./scripts/gen-catalog.sh

release: ## 发版校验并创建正式 SemVer tag：make release TAG=vX.Y.Z [PUSH=1]
	@PUSH=$(PUSH) ./scripts/release.sh "$(TAG)"
