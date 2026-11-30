#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(dirname "$SCRIPT_DIR")"
BENCH_DIR="$ROOT_DIR/benchmarks"
README="$ROOT_DIR/README.md"
CHART="$ROOT_DIR/docs/benchmarks.svg"

START_MARKER="<!-- BENCHMARK_START -->"
END_MARKER="<!-- BENCHMARK_END -->"

WORK_DIR="$(mktemp -d)"
trap 'rm -rf "$WORK_DIR"' EXIT

cd "$BENCH_DIR"

echo "Running benchmarks..."
go test -run='^$' -bench=. -benchmem -count="${BENCH_COUNT:-6}" -benchtime=1s . | tee "$WORK_DIR/results.txt"

echo "Formatting results..."
mkdir -p "$(dirname "$CHART")"
{
  echo "Measured with $(go version | awk '{print $3}') on $(grep -m1 '^cpu:' "$WORK_DIR/results.txt" | sed 's/^cpu: //'), median of ${BENCH_COUNT:-6} runs."
  echo
  cat <<'HTML'
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/benchmarks-dark.svg">
    <img src="docs/benchmarks-light.svg" alt="Time per operation for criterio, go-playground/validator and manual validation">
  </picture>
</p>
HTML
  echo
  go run ./cmd/benchfmt -svg "$CHART" < "$WORK_DIR/results.txt"
} > "$WORK_DIR/section.md"

echo "Updating README..."
awk -v start="$START_MARKER" -v end="$END_MARKER" -v sectionfile="$WORK_DIR/section.md" '
BEGIN { skip = 0 }
index($0, start) {
  print
  print ""
  while ((getline line < sectionfile) > 0) print line
  print ""
  skip = 1
  next
}
index($0, end) {
  skip = 0
}
!skip { print }
' "$README" > "$README.tmp" && mv "$README.tmp" "$README"

echo "Done!"
