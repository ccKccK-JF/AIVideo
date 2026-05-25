# Cinema AI 互动短剧平台

基于 AI 大模型的互动短剧全栈平台。彻底告别传统的单向观看，通过 AI 技术实现视频剧情的即时分析、动态特效反馈以及 AIGC 多分支剧情生成。

## 项目简介
本项目是一个现代化的全栈互动短剧平台，采用了最新的企业级 Monorepo 架构。结合了轻奢毛玻璃风（Glassmorphism）的 Web 前端与 Go 微服务架构，核心亮点在于通过火山引擎大模型实现剧情的深度理解与视频再创作。

## 核心功能
- **全自动 AI 剧情管线**：视频上传后，后端自动调用 FFmpeg 抽帧，并接入火山引擎大模型进行多模态视觉理解。
- **高光时刻与动态倍速特效**：AI 会在剧情高潮、反转或打斗处密集标记 8~15 个互动点。用户点击互动时，触发震撼的 3D 粒子特效、屏幕滤镜爆发，以及子弹时间（0.5x 慢动作）或高燃狂暴（1.5x 快进）的动态倍速体验。
- **AIGC 剧情分支**：在视频末尾或关键转折点，系统会弹出“命运十字路口（Crossroads）”。根据用户的选择，系统接入 **阿里百炼 Wan2.1 视频编辑模型**，实时生成后续剧情摘要和分支视频，并无缝切换播放。
- **现代轻奢风 Web 前端**：基于 React 18 + TailwindCSS + Framer Motion 打造。拥有纯粹的沉浸式播放器、毛玻璃抽屉评论区以及流畅的过渡动画。
- **社交闭环**：完整的 JWT 用户认证系统、视频点赞持久化、实时评论拉取。
- **高性能微服务架构**：Go 语言打造的五大微服务（Gateway, AIGC, Highlight, Interaction, Short-Video），引入 Redis 缓存防击穿，支持 Docker Compose 一键部署。

## 技术栈
### 前端 (Web)
- **核心框架**：React 18 + TypeScript + Vite
- **UI & 动画**：TailwindCSS + Framer Motion + Lucide Icons
- **状态管理**：Zustand
- **网络请求**：原生 Fetch (含自定义 JWT 拦截器)

### 服务端 (Go)
- **框架**：Gin Web Framework
- **数据库**：MySQL 8.0 (GORM)
- **缓存**：Redis 7
- **视频处理**：FFmpeg
- **AI 集成**：火山引擎大模型 (Doubao)
- **鉴权**：JWT (golang-jwt)

## 目录结构
```text
shortVideo/
├── apps/                 # 前端应用空间
│   └── web/              # React Web 客户端
├── services/             # 后端微服务空间
│   ├── gateway/          # API 网关与核心业务逻辑
│   ├── aigc/             # AIGC 视频生成服务
│   ├── highlight/        # 高光点打点服务
│   ├── interaction/      # 互动统计服务
│   └── short-video/      # 视频元数据服务
├── pkg/                  # 公共组件 (Auth, Redis, MySQL, Logger)
├── deploy/               # Docker 编排配置
└── uploads/              # 视频与抽帧临时文件
```

## 快速开始

### 1. 环境准备
确保你的电脑上安装了 **Docker Desktop** 和 **Node.js (v18+)**。

### 2. 配置环境变量
在项目根目录创建 `.env` 文件，填入火山引擎的配置和自定义 JWT 密钥：
```env
VOLC_ARK_API_KEY=你的火山引擎API_KEY
VOLC_ARK_MODEL=你的火山引擎推理接入点ID
OPENAI_BASE_URL=https://ark.cn-beijing.volces.com/api/v3
JWT_SECRET=your-custom-secret-key
BAILIAN_API_KEY=你的阿里百炼API_KEY
BAILIAN_VIDEO_MODEL=wan2.1-video-edit-720p
```

### 3. 启动后端微服务集群
```bash
docker compose -f deploy/docker-compose.dev.yml up -d --build
```
等待服务启动后，可通过 `http://localhost:8080/health` 验证网关是否就绪。

### 4. 启动 Web 前端
```bash
cd apps/web
npm install
npm run dev
```
打开浏览器访问 `http://localhost:5173/` 即可体验。

## 演示与交互
1. 点击右上角 **Sign In** 注册/登录。
2. 点击 **Upload Drama** 上传一个 MP4 视频。
3. 等待首页视频卡片上的 `AI Processing` 呼吸灯结束。
4. 点进视频，拖动进度条，体验 AI 识别的高光互动与震撼特效！

## 免责声明
本项目仅供学习和研究大模型多模态能力与微服务架构使用。
