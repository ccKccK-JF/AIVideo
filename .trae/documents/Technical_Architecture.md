# 技术架构文档 (Technical Architecture)

## 1. 总体架构拓扑

本项目采用前后端分离微服务架构，前端基于 React 生态，后端基于 Go 微服务设计，通过 Docker Compose 统一编排部署。整体链路涉及静态资源代理、业务网关、AIGC 生成引擎和底层存储基建。

```mermaid
graph TD
    subgraph Frontend [前端客户端]
        UI["React 18 UI"]
        Store["Zustand (状态)"]
        API["Axios / Fetch"]
        Player["HTML5 Video + Framer Motion"]
        WSClient["WebSocket Client"]
    end

    subgraph Access [接入层]
        Nginx["Nginx (反向代理 / 静态资源 / 解决跨域)"]
        Gateway["Gin API Gateway (主网关)"]
    end

    subgraph Services [后端微服务]
        AIGC["AIGC Service (DeepSeek 接入 + FFmpeg Fallback)"]
        Highlight["Highlight Service (高光识别)"]
        Interaction["Interaction Service (弹幕/点赞)"]
        ShortVideo["Short Video Service (元数据/OSS)"]
    end

    subgraph Infra [基础设施]
        MySQL["MySQL 8 (持久化存储)"]
        Redis["Redis 7 (缓存 / ZSet 排序 / PubSub)"]
        OSS["阿里云 OSS (视频流媒体分发)"]
    end

    UI --> Store
    Store --> API
    Player --> API
    Player --> WSClient
    API --> Nginx
    WSClient -->|Upgrade: websocket| Nginx
    Nginx --> Gateway
    Gateway --> AIGC
    Gateway --> Highlight
    Gateway --> Interaction
    Gateway --> ShortVideo
    Gateway --> MySQL
    Gateway --> Redis
    Gateway --> OSS
```

---

## 2. 前端架构细节

- **核心栈**：React 18 + TypeScript + Vite 构建。
- **样式方案**：Tailwind CSS（原子类） + Framer Motion（复杂物理动效）。
- **状态管理**：Zustand 维护用户鉴权信息、当前播放视频数据、弹幕轨道状态等。
- **播放器接管 (`Player.tsx`)**：
  - 接管 HTML5 `<video>` 的 `onTimeUpdate` 事件。
  - **异常容错机制**：在解析接口数据时，强制增加 `Array.isArray()` 类型校验和 JSON `try-catch` 保护，彻底解决因后端返回 HTML 错误页或空数据导致的 `TypeError: D is not iterable` 渲染崩溃。
- **互动弹幕层 (`DanmakuOverlay.tsx`)**：
  - 维护弹幕防碰撞轨道，按 30 秒分片预加载。
  - 建立 WebSocket 监听（参数统一为 `?episode_id=`），接收广播后增量渲染。

---

## 3. 后端架构细节

### 3.1 Gin 网关层 (Gateway)
主业务入口，负责统一路由分发、权限校验和流量管控：
- **认证拦截**：JWT 令牌解析。
- **协议升级**：处理来自客户端的 `/ws` 握手请求，维护连接池。
- **路由暴露**：视频上传、获取列表、高光点获取、分支请求。

### 3.2 AIGC 与媒体处理层
为解决原生模型能力缺失的问题，系统实现了两套双轨并行机制：
1. **大语言模型层 (LLM Integration)**：
   - **模型替换**：放弃失效的火山引擎，将 BaseURL 切换至 `https://api.deepseek.com`。
   - **Prompt Engineering**：系统预埋结构化提示词，强制 DeepSeek 返回包含 `highlights` 和 `branch_point` 的 JSON 数据。
   - **正则提取**：为了防止大模型输出带有 Markdown 代码块包裹（如 ```json ... ```），使用正则表达式安全提取纯 JSON 内容再反序列化。
2. **视频生成降级层 (FFmpeg Fallback)**：
   - 目的：在阿里百炼 Wan2.7 等文生视频模型不可用时，保证业务流转。
   - 实现：调用本地 `ffmpeg` 的 `filter_complex` 滤镜，对原视频进行**变速 (setpts)、变色 (colorchannelmixer)、模糊 (boxblur)** 等极速处理。这不仅极大地节约了算力，还能实时模拟出剧情的分支变幻效果。

### 3.3 存储与基础设施封装 (pkg)
- **OSS 封装**：引入 `minio-go` SDK 实现标准的 S3 协议对接。支持上传文件至阿里云 OSS 并获取公网访问链接，支持本地文件回退 (`uploads/` 目录)。
- **Redis 封装**：主要用于存放短剧的弹幕列表（利用 ZSet 按时间戳打分排序，方便分段 `range` 拉取）。

---

## 4. Docker 部署架构与运维调优

系统基于 `docker-compose.yml` 实现了包含前后端、数据库的无感一键部署。

### 4.1 镜像与构建优化
- **前端镜像**：修正了 `node:20-alpine` 缓存丢失问题，改用基础版 `node:20` 进行多阶段构建。
- **Go 镜像**：升级到 `golang:1.25-alpine` 以满足 `go.mod` 的编译要求。

### 4.2 Nginx 网关配置调优 (`deploy/nginx.conf`)
- **跨域与路由**：配置 `/api/` 转发至 Gateway，`/` 代理前端静态资源。
- **大文件上传支持**：新增 `client_max_body_size 1024m;` 彻底解决 413 Request Entity Too Large 拦截问题。
- **WebSocket 支持**：
  ```nginx
  proxy_set_header Upgrade $http_upgrade;
  proxy_set_header Connection "upgrade";
  ```

---

## 5. 核心接口清单

| 接口 | 方法 | 功能说明 | 备注 |
|------|------|----------|------|
| `/api/v1/videos` | GET | 获取视频列表 | - |
| `/api/v1/videos/upload` | POST | 视频上传 | 会触发 OSS 上传与 AI 初步解析 |
| `/api/v1/episodes/:id/highlights` | GET | 获取高光点数据 | 数据由 DeepSeek 分析生成 |
| `/api/v1/branches/generate` | POST | 提交分支选项生成内容 | 触发 DeepSeek 剧本生成 + FFmpeg 视频降级 |
| `/api/v1/episodes/:id/danmakus` | GET/POST | 弹幕拉取与发送 | GET 支持 `start_ms` 与 `end_ms` 分段 |
| `/ws?episode_id=:id` | WS | 实时互动 WebSocket | 必须带 `episode_id` 参数以加入特定房间 |
