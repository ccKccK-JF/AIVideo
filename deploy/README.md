# Docker 部署说明

## 用户与视频管理

- **注册** `POST /api/v1/auth/register` — `{ username, password, nickname? }`
- **登录** `POST /api/v1/auth/login` — 返回 `token`，后续请求头带 `Token: <jwt>`
- **我的视频** `GET /api/v1/videos/mine`（需登录）
- **上传** `POST /api/v1/videos/upload`（需登录，multipart）
- **删除** `DELETE /api/v1/videos/:id`（仅本人）

前端：http://localhost:3000/register 注册 → `/manage` 管理视频 → `/upload` 上传。

## 开发环境（推荐）

一键启动 MySQL、Redis、全部微服务与 Vite 前端（热更新）：

```bash
# 在项目根目录执行
docker compose -f deploy/docker-compose.dev.yml up --build
```

后台运行：

```bash
docker compose -f deploy/docker-compose.dev.yml up --build -d
```

停止并清理容器（保留数据卷）：

```bash
docker compose -f deploy/docker-compose.dev.yml down
```

### 访问地址

| 服务 | 地址 |
|------|------|
| 前端 | http://localhost:3000 |
| API 网关 | http://localhost:8080 |
| 短剧服务 | http://localhost:8081/health |
| 高光服务 | http://localhost:8082/health |
| 互动服务 | http://localhost:8083/health |
| AIGC | http://localhost:8084/health |
| MySQL | `localhost:3306`（root / root123，库名 `shortvideo`） |
| Redis | `localhost:6379` |

上传的视频会持久化到项目根目录的 `uploads/`，日志在 `logs/`。

Windows PowerShell 也可使用：

```powershell
.\scripts\docker-dev.ps1
```

## 生产/联调环境

构建 Nginx 静态前端 + 全部后端：

```bash
docker compose -f deploy/docker-compose.yml up --build -d
```

| 服务 | 地址 |
|------|------|
| 前端 | http://localhost |
| API 网关 | http://localhost:8080 |

## 仅启动基础设施

若只想用 Docker 跑数据库，本地用 `go run` 调试：

```bash
docker compose -f deploy/docker-compose.dev.yml up mysql redis -d
```

## 常见问题

1. **端口被占用**：修改 `docker-compose.dev.yml` 中对应服务的 `ports` 映射。
2. **构建慢**：首次会拉取镜像并下载 Go/npm 依赖，后续有缓存会快很多。
3. **前端 API 代理**：容器内通过环境变量 `VITE_PROXY_TARGET=http://gateway:8080` 指向网关。
4. **热更新不生效**：Windows + Docker 需 `vite.config.js` 中 `watch.usePolling`（已配置）。改 `vite.config.js` 后需 `docker compose ... restart frontend`；仍不行则浏览器硬刷新 `Ctrl+Shift+R`。

## 豆包大模型（Doubao 2 Lite）配置

**API Key 不要写在代码里**，请配置环境变量。

### 步骤

1. 打开 [火山方舟控制台](https://console.volcengine.com/ark)
2. **API Key 管理** → 创建 API Key
3. **在线推理** → 创建推理接入点 → 选择 **Doubao 2 Lite**（或你账号下的 lite 模型）→ 复制 **接入点 ID**（`ep-` 开头）
4. 在项目根目录：

```powershell
copy .env.example .env
notepad .env
```

5. 在 `.env` 中填写：

```env
VOLC_ARK_API_KEY=你的API_Key
VOLC_ARK_MODEL=ep-你的接入点ID
```

6. 重启 gateway 使配置生效：

```powershell
docker compose -f deploy/docker-compose.dev.yml restart gateway
```

未配置或调用失败时，剧情生成会自动回退到本地模板文案。

### 上传视频自动分析（高光 + 分支）

上传短剧后 gateway 会：

1. 用 **ffmpeg** 抽帧 + **ffprobe** 读时长  
2. 调用豆包（多模态识图，失败则用纯文本）生成：剧情摘要、3–5 个高光时间点、结尾分支选项  
3. 写入数据库，播放页自动加载  

识图建议使用支持视觉的接入点，可在 `.env` 增加：

```env
VOLC_ARK_VISION_MODEL=ep-视觉模型接入点ID
```

不填则复用 `VOLC_ARK_MODEL`（须该接入点支持图片输入）。

### 本地直接跑 Go（不用 Docker）

```powershell
$env:VOLC_ARK_API_KEY="你的API_Key"
$env:VOLC_ARK_MODEL="ep-你的接入点ID"
go run ./gateway/cmd/server/main.go
```
