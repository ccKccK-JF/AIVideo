# 开发环境 Docker 启动脚本
$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
Set-Location $Root

Write-Host ">>> 启动 shortVideo 开发环境 (docker compose)..." -ForegroundColor Cyan
docker compose -f deploy/docker-compose.dev.yml up --build @args
