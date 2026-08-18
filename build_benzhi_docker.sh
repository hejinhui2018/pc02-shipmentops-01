#!/usr/bin/env bash
set -euo pipefail

IMAGE_NAME="${IMAGE_NAME:-pc02-shipmentops-01:benzhi}"
PLATFORM="${PLATFORM:-linux/amd64}"

docker build \
  --platform "${PLATFORM}" \
  -f benzhi.Dockerfile \
  -t "${IMAGE_NAME}" \
  .

