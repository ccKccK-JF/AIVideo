#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
echo ">>> 启动 shortVideo 开发环境 (docker compose)..."
exec docker compose -f deploy/docker-compose.dev.yml up --build "$@"
