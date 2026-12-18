#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
: "${TEST_GAME_DB:?}" "${TEST_PLAYER_DB:?}" "${TEST_LEVEL_DB:?}" "${TEST_REDIS:?}" "${TEST_KAFKA:?}"
dir=$(mktemp -d "$PWD/.integration.XXXXXXXX")
pids=""
cleanup() {
  for pid in $pids; do kill "$pid" 2>/dev/null || true; done
  wait || true
  for role in player level game; do
    if test -f "$dir/$role"; then rm "$dir/$role"; fi
  done
  rmdir "$dir"
}
trap cleanup EXIT
trap 'exit 1' INT TERM
for role in player level game; do
  go build -o "$dir/$role" "./${role}_service/cmd/app"
done
export REDIS_ADDR="$TEST_REDIS" KAFKA_ADDR="$TEST_KAFKA"
export LEVEL_ADDR=127.0.0.1:38091 PLAYER_ADDR=127.0.0.1:38092
CONFIG_PATH=level_service/config.yaml DATABASE_URL="$TEST_LEVEL_DB" HTTP_ADDR=127.0.0.1:38081 RPC_ADDR="$LEVEL_ADDR" "$dir/level" &
pids="$!"
CONFIG_PATH=player_service/config.yaml DATABASE_URL="$TEST_PLAYER_DB" HTTP_ADDR=127.0.0.1:38082 RPC_ADDR="$PLAYER_ADDR" "$dir/player" &
pids="$pids $!"
CONFIG_PATH=game_service/config.yaml DATABASE_URL="$TEST_GAME_DB" HTTP_ADDR=127.0.0.1:38080 "$dir/game" &
pids="$pids $!"
RUN_STACK_TEST=1 go test -count=1 -v -run TestStack ./game_service/integration
