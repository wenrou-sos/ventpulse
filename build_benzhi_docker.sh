#!/usr/bin/env bash
set -e

image_name="${1:-ventpulse-benzhi}"
platform="${2:-linux/amd64}"

docker build --platform "${platform}" -f benzhi.Dockerfile -t "${image_name}" .
