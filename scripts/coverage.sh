#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
set -- ./game_service/... ./level_service/... ./player_service/...
targets=$(IFS=,; echo "$*")
go test -count=1 -coverpkg="$targets" -coverprofile=coverage.out "$@"
part=$(mktemp "$PWD/.profile.XXXXXXXX")
trap 'rm "$part"' EXIT
failed=0
for mod in game_service player_service level_service; do
  awk -v mod="$mod" 'NR == 1 || index($1, "vzorvi/" mod "/") == 1' coverage.out > "$part"
  go tool cover -func="$part" > coverage.txt
  pct=$(awk '$1 == "total:" {print $NF}' coverage.txt)
  echo "$mod $pct"
  awk -v pct="$pct" 'BEGIN {exit !(pct+0 >= 50)}' || failed=1
done
go tool cover -func=coverage.out >coverage.txt
tail -1 coverage.txt
exit "$failed"
