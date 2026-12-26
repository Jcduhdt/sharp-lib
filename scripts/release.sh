#!/usr/bin/env bash
set -euo pipefail

# 轻量发版校验脚本：make release TAG=vX.Y.Z [PUSH=1]
# 校验项：
#   1. TAG 符合严格 SemVer（vX.Y.Z，正式版不含预发布后缀）
#   2. 当前分支为 master，工作区干净，且与 origin/master 同步
#   3. TAG 尚未存在
#   4. CHANGELOG.md 包含 [X.Y.Z] 章节
#   5. 通过 make verify 全量门禁
# 通过后创建 annotated tag；仅在显式传 PUSH=1 时推送到 origin。

TAG="${1:-}"
PUSH="${PUSH:-0}"

if [[ ! "$TAG" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "用法: make release TAG=vX.Y.Z [PUSH=1]（正式 SemVer 格式）" >&2
  exit 1
fi

ver="${TAG#v}"

branch="$(git branch --show-current)"
if [ "$branch" != "master" ]; then
  echo "发版失败：当前分支为 '${branch}'，必须在 master 上打正式 tag。" >&2
  exit 1
fi

if [ -n "$(git status --porcelain)" ]; then
  echo "发版失败：工作区存在未提交改动。" >&2
  exit 1
fi

if git rev-parse -q --verify "refs/tags/${TAG}" >/dev/null; then
  echo "发版失败：tag ${TAG} 已存在（Go proxy 会永久缓存 tag，禁止删改复用）。" >&2
  exit 1
fi

if [ ! -f CHANGELOG.md ] || ! grep -qF "## [${ver}]" CHANGELOG.md; then
  echo "发版失败：CHANGELOG.md 缺少 '## [${ver}]' 章节。" >&2
  exit 1
fi

echo "==> 校验通过，运行 make verify..."
make verify

if git rev-parse -q --verify origin/master >/dev/null; then
  local_rev="$(git rev-parse HEAD)"
  remote_rev="$(git rev-parse origin/master)"
  if [ "$local_rev" != "$remote_rev" ]; then
    echo "警告：本地 HEAD (${local_rev:0:7}) 与本地记录的 origin/master (${remote_rev:0:7}) 不一致，请先 git fetch && git pull --ff-only。" >&2
    exit 1
  fi
fi

git tag -a "$TAG" -m "${TAG}：详见 CHANGELOG.md"
echo "已创建 tag: ${TAG}"

if [ "$PUSH" = "1" ]; then
  git push origin "$TAG"
  echo "已推送 tag: ${TAG}"
else
  echo "确认无误后执行：git push origin ${TAG}"
fi
