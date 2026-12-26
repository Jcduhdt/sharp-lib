#!/usr/bin/env bash
set -euo pipefail

# 生成轻量设计文档：docs/design/<group>-<pkg>.md

PKG="${1:-}"
if [ -z "$PKG" ] || [[ "$PKG" != */* ]] || [[ "$PKG" =~ [^a-z0-9/] ]]; then
  echo "用法: make new-design PKG=<group>/<pkg>（仅小写字母、数字与 /，如 encoding/jsonx）" >&2
  exit 1
fi

FILE="docs/design/${PKG//\//-}.md"
if [ -e "$FILE" ]; then
  echo "已存在: $FILE" >&2
  exit 1
fi

mkdir -p docs/design
sed -e "s#{{PKG}}#${PKG}#g" -e "s#{{DATE}}#$(date +%Y-%m-%d)#g" docs/design/template.md > "$FILE"
echo "已创建: $FILE"
