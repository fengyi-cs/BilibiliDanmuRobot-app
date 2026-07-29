#!/bin/sh
set -e

DATA_DIR="${BDR_DATA_DIR:-/app/data}"
ETC_DIR="$DATA_DIR/etc"
IMAGE_ETC_DIR="${BDR_IMAGE_ETC_DIR:-/app/etc}"

export BDR_DATA_DIR="$DATA_DIR"

mkdir -p "$DATA_DIR" "$ETC_DIR" "$DATA_DIR/token" "$DATA_DIR/db" "$DATA_DIR/logs"

if [ ! -f "$ETC_DIR/default.yaml" ] && [ ! -f "$ETC_DIR/bilidanmaku-api.yaml" ]; then
  if [ -f "$IMAGE_ETC_DIR/default.yaml" ]; then
    cp "$IMAGE_ETC_DIR/default.yaml" "$ETC_DIR/default.yaml"
  fi
fi

if [ ! -f "$ETC_DIR/bilidanmaku-api.yaml" ] && [ -f "$IMAGE_ETC_DIR/bilidanmaku-api.yaml" ]; then
  cp "$IMAGE_ETC_DIR/bilidanmaku-api.yaml" "$ETC_DIR/bilidanmaku-api.yaml"
fi

if [ ! -f "$ETC_DIR/instances/index.json" ] && [ -f "$IMAGE_ETC_DIR/instances/index.json" ]; then
  mkdir -p "$ETC_DIR/instances"
  cp "$IMAGE_ETC_DIR/instances/index.json" "$ETC_DIR/instances/index.json"
fi

if [ -d "$IMAGE_ETC_DIR/instances" ]; then
  mkdir -p "$ETC_DIR/instances"
  for source in "$IMAGE_ETC_DIR"/instances/*.yaml; do
    [ -f "$source" ] || continue
    target="$ETC_DIR/instances/$(basename "$source")"
    if [ ! -f "$target" ]; then
      cp "$source" "$target"
    fi
  done
fi

cd "$DATA_DIR"

exec "$@"
