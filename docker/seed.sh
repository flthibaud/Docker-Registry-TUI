#!/usr/bin/env bash
set -euo pipefail
REGISTRY="localhost:5000"

images=(
  "alpine:3.18"
  "alpine:3.19"
  "alpine:latest"
  "busybox:latest"
  "hello-world:latest"
  "nginx:alpine"
  "redis:alpine"
)

for img in "${images[@]}"; do
  echo "→ $img"
  docker pull "$img"
  docker tag "$img" "$REGISTRY/$img"
  docker push "$REGISTRY/$img"
done