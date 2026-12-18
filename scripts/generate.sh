#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
for role in level player; do
  dir="${role}_service"
  file="${role}s_api/${role}s.proto"
  for dest in "$dir" game_service; do
    protoc -I "$dir/api" --go_out="$dest/internal/pb" --go_opt=paths=source_relative \
      --go-grpc_out="$dest/internal/pb" --go-grpc_opt=paths=source_relative "$file"
  done
done
