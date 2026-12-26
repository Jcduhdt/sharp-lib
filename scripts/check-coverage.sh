#!/usr/bin/env bash
set -euo pipefail

# 覆盖率门槛：每个含代码的包覆盖率 >= COVER_MIN（默认 80）。
# 仅含 doc.go 的包（无语句）自动跳过；有代码却无测试的包直接判失败。

COVER_MIN="${COVER_MIN:-80}"
MODULE="$(go list -m)"
ERRORS=0

output="$(go test -cover ./... 2>&1)" || {
  echo "$output" >&2
  echo "覆盖率检查失败：测试未通过。" >&2
  exit 1
}

while IFS= read -r line; do
  if [[ "$line" == *"coverage:"* ]]; then
    # 形如 "ok  <pkg> 0.1s coverage: 85.0% of statements" 或（无测试文件时）"    <pkg>  coverage: 0.0% of statements"
    pkg="$(echo "$line" | awk '{ if ($1 == "ok") print $2; else print $1 }')"
    [[ "$line" == *"[no statements]"* ]] && continue
    pct="$(echo "$line" | sed -nE 's/.*coverage: ([0-9.]+)% of statements.*/\1/p')"
    [ -z "$pct" ] && continue
    if awk -v p="$pct" -v m="$COVER_MIN" 'BEGIN { exit !(p < m) }'; then
      echo "覆盖率不足: ${pkg} ${pct}% < ${COVER_MIN}%" >&2
      ERRORS=$((ERRORS + 1))
    else
      echo "覆盖率达标: ${pkg} ${pct}%"
    fi
  elif [[ "$line" == \?* ]]; then
    pkg="$(echo "$line" | awk '{print $2}')"
    # 无测试文件且未报覆盖率：若包内只有 doc.go 则放行
    files="$(go list -f '{{join .GoFiles " "}}' "$pkg")"
    if [ "$files" != "doc.go" ]; then
      echo "缺少测试: ${pkg}（含代码文件：${files}）" >&2
      ERRORS=$((ERRORS + 1))
    fi
  fi
done <<< "$output"

if [ "$ERRORS" -gt 0 ]; then
  echo "覆盖率门槛失败：${ERRORS} 个包未达标（门槛 ${COVER_MIN}%，模块 ${MODULE}）。" >&2
  exit 1
fi

echo "覆盖率门槛通过（>= ${COVER_MIN}%）。"
