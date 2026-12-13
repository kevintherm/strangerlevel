#!/bin/sh
# Every source file stays at or under 200 lines (AGENTS.md §6).
max=200
cd "$(dirname "$0")/.." || exit 1

over=$(find server web e2e deploy scripts \
  \( -name node_modules -o -name public -o -name storage \) -prune -o \
  -type f \( -name '*.go' -o -name '*.ts' -o -name '*.svelte' -o -name '*.css' -o -name '*.js' -o -name '*.sh' \) \
  -print | while read -r f; do
    n=$(wc -l < "$f")
    [ "$n" -gt "$max" ] && echo "$n $f"
  done)

if [ -n "$over" ]; then
  echo "Files over $max lines (split them):"
  echo "$over"
  exit 1
fi
echo "All files are within $max lines."
