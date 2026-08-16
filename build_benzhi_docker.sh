#!/usr/bin/env sh
set -eu

IMAGE_NAME="${1:-benzhi-audiowindow:local}"
docker buildx build --load --platform "${TARGET_PLATFORM:-linux/amd64}" -f benzhi.Dockerfile -t "$IMAGE_NAME" .
