#!/bin/bash
set -euo pipefail

IMAGE_NAME=${1:-reconcileflow-benzhi}
DOCKER_PLATFORM=${2:-linux/amd64}

docker build \
  --platform "$DOCKER_PLATFORM" \
  --file benzhi.Dockerfile \
  --tag "$IMAGE_NAME:latest" \
  .

echo "Built $IMAGE_NAME:latest for $DOCKER_PLATFORM"
echo "Run: docker run --rm -it --platform $DOCKER_PLATFORM $IMAGE_NAME:latest"
