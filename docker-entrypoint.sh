#!/bin/sh
set -e

DATA_DIR="${BDR_DATA_DIR:-/app/data}"
ETC_DIR="$DATA_DIR/etc"

export BDR_DATA_DIR="$DATA_DIR"

mkdir -p "$DATA_DIR" "$ETC_DIR" "$DATA_DIR/token" "$DATA_DIR/db" "$DATA_DIR/logs"

if [ ! -f "$ETC_DIR/bilidanmaku-api.yaml" ] && [ -f /app/etc/bilidanmaku-api.yaml ]; then
  cp /app/etc/bilidanmaku-api.yaml "$ETC_DIR/bilidanmaku-api.yaml"
fi

if [ ! -f "$ETC_DIR/instances/index.json" ] && [ -f /app/etc/instances/index.json ]; then
  mkdir -p "$ETC_DIR/instances"
  cp /app/etc/instances/index.json "$ETC_DIR/instances/index.json"
fi

cd "$DATA_DIR"

exec "$@"
