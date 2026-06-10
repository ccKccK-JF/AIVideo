# Cinema AI 互动短剧平台

一个围绕“短剧播放 + 高光互动 + AI 剧情分支 + 弹幕互动”构建的全栈项目。前端使用 React + Vite，后端采用 Go 微服务与 Gin，支持 Docker 一键部署。

## 核心能力

- **短剧列表浏览与沉浸式播放**：支持多部短剧展示、选择与全屏沉浸播放，提供完整的播放控制（播放/暂停/进度条）。
- **对象存储 OSS 集成**：通过 `minio-go` 实现兼容 S3 协议的阿里云 OSS 上传与分发，支持公网可访问视频地址，解决大文件存储瓶颈。
- **AI 驱动高光时刻识别与互动**：利用大模型（DeepSeek）分析剧情，智能提取高光时刻并下发互动组件。
- **AI 剧情分支与多线内容**：
  - **文本生成**：调用 DeepSeek API（兼容 OpenAI 协议）根据当前剧情与用户选择，生成个性化的短剧后续剧情脚本。
  - **视频生成降级机制 (FFmpeg Fallback)**：在缺乏专门视频生成模型（如百炼 Wan2.7）时，后端使用 `ffmpeg filter_complex` 进行视频滤镜处理（如变速、变色、模糊等），自动合成并下发分支视频，保证交互闭环。
- **弹幕与实时互动系统**：
  - 基于 MySQL 持久化、Redis ZSet 缓存和 WebSocket 广播机制。
  - 前端基于 HTML5 `<video>` 时间轴 (`onTimeUpdate`) 和 Framer Motion 实现弹幕分段拉取、懒加载与防碰撞轨道渲染。

## 技术栈

### 前端
- React 18 + TypeScript + Vite
- Tailwind CSS (响应式布局与原子类)
- Framer Motion (高光弹窗、分支选项卡、弹幕动效)
- Zustand (全局状态管理)
- Axios + Fetch API

### 后端
- Go 1.25 + Gin Web Framework
- GORM + MySQL 8 (数据持久化)
- Redis 7 (缓存与弹幕 ZSet 排序)
- FFmpeg / ffprobe (视频信息提取与模拟生成)
- WebSocket (双向实时通信)
- JWT (用户认证)

### AI 与云能力
- **DeepSeek (推荐)**：通过兼容 OpenAI 的接口调用 `https://api.deepseek.com`，提供强大的剧情分析、高光提取与分支构建能力。
- **阿里云 OSS**：公网对象存储与视频加速。
- *火山引擎方舟 Doubao* / *阿里百炼 Wan2.7* (预留/备选模型支持)。

## 目录结构

```text
shortVideo/
├── apps/
│   └── web/                      # React Web 客户端
├── services/
│   ├── gateway/                  # 主 API 网关、上传、互动、弹幕、生成入口
│   ├── aigc/                     # AIGC 服务 (集成 DeepSeek 与 FFmpeg 视频降级)
│   ├── highlight/                # 高光服务
│   ├── interaction/              # 互动服务
│   └── short-video/              # 短剧元数据服务
├── pkg/
│   ├── oss/                      # 对象存储封装 (minio-go)
│   ├── redis/                    # Redis 封装
│   ├── mysql/                    # MySQL 封装
│   └── auth/                     # JWT / 密码能力
├── deploy/                       # Dockerfile、docker-compose、Nginx 配置
├── uploads/                      # 本地上传文件回退目录
└── .trae/documents/              # 产品与技术架构详细文档
```

## 环境变量

在项目根目录创建 `.env`，建议配置 DeepSeek 模型进行完整体验：

```env
JWT_SECRET=replace-with-your-secret

# --- 推荐：使用 DeepSeek 替换失效的火山引擎 ---
VOLC_ARK_API_KEY=sk-38bd5debc5814a108bef901a85666e45
VOLC_ARK_BASE_URL=https://api.deepseek.com
VOLC_ARK_MODEL=deepseek-chat
VOLC_ARK_VISION_MODEL=deepseek-chat

# --- 阿里百炼（如有视频生成能力可配置） ---
ALIYUN_BAILIAN_API_KEY=your-bailian-api-key

# --- 阿里云 OSS ---
OSS_ENDPOINT=oss-cn-hangzhou.aliyuncs.com
OSS_ACCESS_KEY=your-access-key
OSS_SECRET_KEY=your-secret-key
OSS_BUCKET=your-bucket
OSS_PUBLIC_ENDPOINT=https://your-public-domain
```

说明：
- 不配置 OSS 时，系统会回退到本地 `uploads/`
- 不配置 AI 平台密钥时，相关 AI 剧情与高光能力将无法生成数据。

## Docker 一键部署

系统通过 Docker Compose 编排前端、后端服务、MySQL、Redis 与 Nginx：

```bash
docker compose -f deploy/docker-compose.yml up -d --build
```

访问：
- **主站**：`http://localhost`
- **网关健康检查**：`http://localhost:8080/health`

*注：Nginx 已配置 `client_max_body_size 1024m` 允许大视频文件上传，并支持 WebSocket 协议升级。*

## 关键接口说明

- `GET /api/v1/videos`：获取短剧列表
- `POST /api/v1/videos/upload`：上传视频（直传 OSS 或本地）
- `GET /api/v1/episodes/:id/highlights`：获取 AI 生成的高光点
- `GET /api/v1/episodes/:id/branch-points`：获取 AI 提取的分支点
- `POST /api/v1/branches/generate`：触发剧情分支选择，并执行 AI 文本生成及 FFmpeg 视频降级生成
- `GET /api/v1/episodes/:id/danmakus`：分段拉取弹幕
- `POST /api/v1/episodes/:id/danmakus`：发送弹幕并触发广播
- `GET /ws?episode_id=:id`：WebSocket 连接建立，接收实时互动消息

## 故障排查与修复记录 (Troubleshooting)

- **前端构建失败**：修正 `Dockerfile.frontend` 缓存丢失问题，从 `node:20-alpine` 切换至稳定的 `node:20`。
- **Tailwind CSS 编译报错**：调整了 `index.css` 中 `@import` 与 `@tailwind` 指令的先后顺序。
- **Go 编译报错**：统一了 `go.mod` (1.25) 与 `Dockerfile.golang` (1.25-alpine) 的版本。
- **视频上传 413 错误与前端 JSON 解析报错**：上传大视频被 Nginx 拦截返回 HTML `413 Request Entity Too Large`，导致前端报 `Unexpected token '<'`。已通过配置 Nginx 的 `client_max_body_size 1024m` 彻底解决。
- **WebSocket 400 握手失败**：修正了前端连接参数，将 `?room=x` 改为了与后端 Hub 匹配的 `?episode_id=x`。
- **React 渲染崩溃 (黑屏)**：当后端返回空或非标准格式时，前端解构抛出 `TypeError: D is not iterable`。已在 `Player.tsx` 和 `DanmakuOverlay.tsx` 中增加 `Array.isArray()` 类型校验和 JSON.parse `try-catch` 保护。
- **模型失效问题**：旧版火山引擎/阿里百炼 API 密钥失效，现已切换并兼容 DeepSeek 协议。
