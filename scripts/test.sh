#!/bin/sh
# Run every test and write coverage to c.out. The game package holds most of
# the tests and they share globals, so split it across processes.
set -eu
jobs=$(getconf _NPROCESSORS_ONLN)
[ "$jobs" -le 8 ] || jobs=8
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT

root=$(go list .)
go test -c -cover -o "$dir/game" .
"$dir/game" -test.list . >"$dir/tests"

# shellcheck disable=SC2046
go test -v -cover -coverprofile="$dir/packages.cov" $(go list ./... | grep -vx "$root") >"$dir/packages.log" 2>&1 &
pids=$!
i=0
while [ "$i" -lt "$jobs" ]; do
	names=$(awk -v n="$jobs" -v i="$i" 'NR % n == i' "$dir/tests" | paste -sd '|' -)
	"$dir/game" -test.v -test.timeout 10m -test.run "^($names)\$" -test.coverprofile="$dir/game$i.cov" >"$dir/game$i.log" 2>&1 &
	pids="$pids $!"
	i=$((i + 1))
done

status=0
for pid in $pids; do
	wait "$pid" || status=1
done
cat "$dir"/*.log
if [ "$status" -ne 0 ]; then
	echo "FAILED:"
	grep -hE '^ *--- FAIL|^panic:|^FAIL' "$dir"/*.log || true
	exit 1
fi
{
	echo "mode: set"
	grep -hv '^mode:' "$dir"/*.cov
} >c.out
