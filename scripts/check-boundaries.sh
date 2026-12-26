#!/usr/bin/env bash
set -euo pipefail

# 静态依赖边界校验（基于 go list，零外部依赖）：
# 1. 能力包（<group>/<pkg>）之间严禁互相 import；共享实现放 internal/
# 2. 生产代码只允许依赖：标准库、golang.org/x/*、本模块 internal/、docs/deps-allowlist.txt 登记的三方库
# 3. 库内禁止 package main

MODULE="$(go list -m)"
ALLOWLIST_FILE="docs/deps-allowlist.txt"
ERRORS=0

allowed_third_party=()
if [ -f "$ALLOWLIST_FILE" ]; then
  while IFS= read -r dep; do
    dep="${dep%%#*}"
    dep="$(echo "$dep" | tr -d '[:space:]')"
    [ -n "$dep" ] && allowed_third_party+=("$dep")
  done < "$ALLOWLIST_FILE"
fi

# 能力包的「根」：模块内去掉前缀后取前两段（<group>/<pkg>），internal 与根包不算能力包
capability_of() {
  local pkg="$1"
  [ "$pkg" = "$MODULE" ] && return 0
  local rel="${pkg#"${MODULE}/"}"
  case "$rel" in
    internal|internal/*) return 0 ;;
  esac
  echo "$rel" | cut -d/ -f1-2
}

is_std() {
  # 标准库导入路径的第一段不含点号
  local first="${1%%/*}"
  [[ "$first" != *.* ]]
}

is_allowed_third_party() {
  local imp="$1" dep
  [[ "$imp" == golang.org/x/* ]] && return 0
  for dep in "${allowed_third_party[@]+"${allowed_third_party[@]}"}"; do
    if [ "$imp" = "$dep" ] || [[ "$imp" == "$dep/"* ]]; then
      return 0
    fi
  done
  return 1
}

while IFS= read -r line; do
  [ -z "$line" ] && continue
  pkg="${line%%|*}"
  rest="${line#*|}"
  name="${rest%%|*}"
  imports="${rest#*|}"

  if [ "$name" = "main" ]; then
    echo "边界违规 [禁可执行程序]: ${pkg} 为 package main（示例请用 Example 测试）" >&2
    ERRORS=$((ERRORS + 1))
  fi

  src_cap="$(capability_of "$pkg")"

  for imp in $imports; do
    if [ "$imp" = "$MODULE" ] || [[ "$imp" == "${MODULE}/"* ]]; then
      imp_cap="$(capability_of "$imp")"
      if [ -n "$src_cap" ] && [ -n "$imp_cap" ] && [ "$src_cap" != "$imp_cap" ]; then
        echo "边界违规 [包隔离]: ${pkg} 禁止依赖能力包 ${imp}（共享实现请下沉到 internal/）" >&2
        ERRORS=$((ERRORS + 1))
      fi
      continue
    fi
    is_std "$imp" && continue
    if ! is_allowed_third_party "$imp"; then
      echo "边界违规 [依赖白名单]: ${pkg} 依赖未登记的三方库 ${imp}（先写 ADR 再登记到 ${ALLOWLIST_FILE}）" >&2
      ERRORS=$((ERRORS + 1))
    fi
  done
done < <(go list -e -f '{{.ImportPath}}|{{.Name}}|{{join .Imports " "}}' ./...)

if [ "$ERRORS" -gt 0 ]; then
  echo "boundary-check 失败：发现 ${ERRORS} 处越界。" >&2
  exit 1
fi

echo "boundary-check 通过：包隔离、依赖白名单与无 main 约束均满足。"
