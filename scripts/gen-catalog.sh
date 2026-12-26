#!/usr/bin/env bash
set -euo pipefail

# 从 go list + go doc 自动生成可检索的能力清单 docs/catalog.md（零外部依赖）。
# 供人或 AI 在编写通用逻辑前快速检索「sharp-lib 已有何能力、签名是什么」。

MODULE="$(go list -m)"
OUT="${1:-docs/catalog.md}"
mkdir -p "$(dirname "$OUT")"

{
  echo "# sharp-lib 能力索引（自动生成）"
  echo
  echo "> 本文件由 \`make catalog\` 从源码 godoc 自动生成，**请勿手改**。"
  echo "> 写任何通用辅助逻辑前，先检索本页：已有就直接复用，缺口且通用就补到对应包并重新运行 \`make catalog\`。"
  echo

  echo "## 包总览"
  echo
  echo "| 包路径 | 简介 |"
  echo "| :--- | :--- |"

  pkgs=()
  while IFS= read -r line; do
    [ -z "$line" ] && continue
    pkg="${line%%|*}"
    doc="${line#*|}"
    [ "$pkg" = "$MODULE" ] && continue
    rel="${pkg#"${MODULE}/"}"
    case "$rel" in
      internal|internal/*) continue ;;
    esac
    pkgs+=("$pkg")
    echo "| \`${rel}\` | ${doc} |"
  done < <(go list -f '{{.ImportPath}}|{{.Doc}}' ./... | sort)

  echo
  echo "## 导出能力清单"
  echo

  for pkg in "${pkgs[@]+"${pkgs[@]}"}"; do
    rel="${pkg#"${MODULE}/"}"
    echo "### \`${rel}\`"
    echo
    echo "导入：\`import \"${pkg}\"\`"
    echo
    echo '```go'
    go doc -short "$pkg"
    echo '```'
    echo
  done
} > "$OUT"

echo "已生成: ${OUT}（共 ${#pkgs[@]} 个能力包）"
