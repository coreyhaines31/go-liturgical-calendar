#!/bin/sh
# Builds the churchyear command and checks its output and exit statuses.
# Usage: tools/smoke.sh  (from the repository root; needs only Go, no network)
set -eu

dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
bin="$dir/churchyear"
go build -o "$bin" ./cmd/churchyear

"$bin" --help > /dev/null
"$bin" --version | grep -q '^churchyear 0.1.0$'
"$bin" 2026 | grep -q "2026-04-05  Sun  Easter Sunday"
"$bin" --date 2026-12-25 | grep -q "Name:     Christmas Day"
"$bin" 2026-12-13 | grep -q "Color:    violet (or rose)"
"$bin" --json 2027 > "$dir/year.json"
grep -q '"easter": "2027-03-28"' "$dir/year.json"
"$bin" --json --date 2026-11-29 > "$dir/day.json"
grep -q '"name": "First Sunday of Advent"' "$dir/day.json"
"$bin" --json 2026-04-04 | grep -q '"color": null'

# expect <status> <args...>: the command must exit with exactly that status.
expect() {
  want=$1
  shift
  status=0
  "$bin" "$@" > /dev/null 2>&1 || status=$?
  if [ "$status" -ne "$want" ]; then
    echo "churchyear $*: exit status $status, want $want" >&2
    exit 1
  fi
}

expect 1 2026-02-29
expect 1 1582
expect 1 10000
expect 1 nonsense
expect 1 --date 2026-13-01
expect 2 --bogus
expect 2
expect 2 2026 2027
expect 2 --date

echo "smoke test passed"
