#!/bin/sh
# Run every test. The game package holds most of the tests and they share
# globals, so split it across processes. COVER=1 also writes coverage to c.out.
# That makes the battle simulations several times slower, because every thread
# counts in the same memory. SKIP_BATTLE=1 leaves out the battle package, which
# CI runs in a job of its own with make test-battle.
set -eu
cover=${COVER:-}
jobs=$(getconf _NPROCESSORS_ONLN)
[ "$jobs" -le 8 ] || jobs=8
skip='^$'
[ -z "${SKIP_BATTLE:-}" ] || skip='/internal/battle$'
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT

game=$(go list ./internal/game)
go test -c ${cover:+-cover} -o "$dir/game" ./internal/game
"$dir/game" -test.list . >"$dir/tests"

# The battle simulations can pass Go's 10-minute limit on a starved machine.
# shellcheck disable=SC2046
go test -v -timeout 30m ${cover:+-coverprofile="$dir/packages.cov"} $(go list ./... | grep -Fvx "$game" | grep -v "$skip") >"$dir/packages.log" 2>&1 &
pids=$!
i=0
while [ "$i" -lt "$jobs" ]; do
	names=$(awk -v n="$jobs" -v i="$i" 'NR % n == i' "$dir/tests" | paste -sd '|' -)
	(cd internal/game && exec "$dir/game" -test.v -test.timeout 10m -test.run "^($names)\$" ${cover:+-test.coverprofile="$dir/game$i.cov"} >"$dir/game$i.log" 2>&1) &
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
[ -n "$cover" ] || exit 0
{
	echo "mode: set"
	grep -hv '^mode:' "$dir"/*.cov
} >c.out
