# Docker 部署说明

本文档说明当前项目的开发环境与生产环境 Docker 启动方式。

## 1. 环境变量

在项目根目录准备 `.env`：

```env
JWT_SECRET=replace-with-your-secret

VOLC_ARK_API_KEY=your-volc-api-key
VOLC_ARK_MODEL=ep-xxxx
VOLC_ARK_VISION_MODEL=ep-xxxx

ALIYUN_BAILIAN_API_KEY=your-bailian-api-key

OSS_ENDPOINT=oss-cn-hangzhou.aliyuncs.com
OSS_ACCESS_KEY=your-access-key
OSS_SECRET_KEY=your-secret-key
OSS_BUCKET=your-bucket
OSS_PUBLIC_ENDPOINT=https://your-public-domain
```

## 2. 开发环境

开发环境使用 `deploy/docker-compose.dev.yml`，适合前后端联调。

### 启动

```bash
docker compose -f deploy/docker-compose.dev.yml up --build
```

后台运行：

```bash
docker compose -f deploy/docker-compose.dev.yml up -d --build
```

停止：

```bash
docker compose -f deploy/docker-compose.dev.yml down
```

### 地址

| 服务 | 地址 |
|------|------|
| 前端（Vite） | http://localhost:5173 |
| API 网关 | http://localhost:8080 |
| MySQL | localhost:3307 |
| Redis | localhost:6379 |

## 3. 生产/联调环境

生产环境使用 `deploy/docker-compose.yml`，采用 `Nginx + React build + Go services`。

### 启动

```bash
docker compose -f deploy/docker-compose.yml up -d --build
```

### 停止

```bash
docker compose -f deploy/docker-compose.yml down
```

### 地址

| 服务 | 地址 |
|------|------|
| 主站 | http://localhost |
| 网关健康检查 | http://localhost:8080/health |
| MySQL | localhost:3308 |
| Redis | localhost:6379 |

## 4. 当前编排服务

`docker-compose.yml` 当前包含：

- `frontend`
- `gateway`
- `mysql`
- `redis`
- `aigc`
- `highlight`
- `interaction`
- `short-video`

说明：

- 当前主站核心链路是 `frontend -> gateway -> mysql/redis`
- `short-video` 服务保留在编排中，主要用于拆分式架构演进

## 5. 常见命令

查看运行状态：

```bash
docker compose -f deploy/docker-compose.yml ps
```

查看日志：

```bash
docker compose -f deploy/docker-compose.yml logs -f
```

只重建前端：

```bash
docker compose -f deploy/docker-compose.yml up -d --build frontend
```

只重建网关：

```bash
docker compose -f deploy/docker-compose.yml up -d --build gateway
```

## 6. 常见问题

### 6.1 Docker 构建慢

首次构建需要下载：

- Go 1.25 镜像
- Node 20 镜像
- MySQL / Redis 基础镜像
- Alpine 中的 ffmpeg 依赖

首次耗时较长属于正常现象。

### 6.2 前端显示 502 / 页面空白

优先检查：

```bash
docker compose -f deploy/docker-compose.yml ps
docker logs shortvideo-frontend
docker logs shortvideo-gateway
```

### 6.3 JSON 解析报错

如果前端出现：

```text
Unexpected token '<', "<html> ..."
```

通常表示接口返回了 HTML 而不是 JSON。当前项目已经修复两类常见原因：

- 错误接口路径：`/api/v1/branch/generate`
- Nginx 代理配置异常

正确的剧情分支生成接口是：

```text
POST /api/v1/branches/generate
```

### 6.4 PowerShell 快速启动

```powershell
.\scripts\docker-dev.ps1
```
