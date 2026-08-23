#!/usr/bin/env bash
# 配布用にビルドする。
#
#   ./scripts/build.sh                 現在の環境向けに ./claude-status-line を作る
#   ./scripts/build.sh darwin/arm64 …  指定した GOOS/GOARCH 向けに dist/ へ書き出す
#
# -trimpath        バイナリに絶対パスを埋めない（再現性のため）
# -ldflags="-s -w" シンボルテーブルと DWARF を落とす（4.0MB → 2.6MB）
# CGO_ENABLED=0    純 Go の静的リンクにする（依存は標準ライブラリのみ）
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
flags=(-trimpath -ldflags=-s\ -w)

if [ $# -eq 0 ]; then
  CGO_ENABLED=0 go build "${flags[@]}" -o "$root/claude-status-line" "$root"
  ls -lh "$root/claude-status-line"
  exit 0
fi

mkdir -p "$root/dist"
for target in "$@"; do
  goos=${target%/*}
  goarch=${target#*/}
  out=$root/dist/claude-status-line-$goos-$goarch
  GOOS=$goos GOARCH=$goarch CGO_ENABLED=0 go build "${flags[@]}" -o "$out" "$root"
  printf '%s\n' "$out"
done
