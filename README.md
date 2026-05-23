# ShortVideo 互动短剧平台

基于短剧剧情的即时互动与 AI 剧情生成平台。

## 项目简介
本项目是一个全栈式的互动短剧平台，结合了 Android 原生开发与 Go 微服务架构，核心亮点在于通过 AI 技术实现剧情的即时分析、互动增强以及多分支剧情生成。

## 核心功能
- **互动播放器**：基于 ExoPlayer 实现，支持高能时刻的即时互动（点赞、特效、音效）。
- **AI 剧情分析**：自动识别视频高光点，生成贴合剧情的互动组件。
- **AIGC 剧情分支**：根据用户选择，AI 实时生成后续剧情视频并无缝切换播放。
- **社交闭环**：完整的用户登录注册、视频点赞、沉浸式评论系统及观看历史管理。
- **高性能后端**：Go 微服务架构，引入 Redis 缓存加速，支持 Docker 一键部署。

## 技术栈
### 客户端 (Android)
- **语言**：Kotlin
- **UI 框架**：Jetpack Compose
- **网络**：Retrofit + OkHttp (带 Token 自动拦截)
- **播放器**：Media3 ExoPlayer
- **动画**：Compose Animation + 粒子爆炸特效

### 服务端 (Go)
- **框架**：Gin Web Framework
- **数据库**：MySQL (GORM)
- **缓存**：Redis
- **实时通信**：WebSocket
- **AI 集成**：火山方舟 (Volcengine) LLM
- **部署**：Docker + Docker Compose

## 快速开始

### 后端部署
1. 复制 `.env.example` 为 `.env` 并配置你的 `VOLC_ARK_API_KEY`。
2. 在项目根目录运行：
   ```bash
   docker-compose -f deploy/docker-compose.yml up -d
   ```

### 客户端运行
1. 使用 Android Studio 打开 `mobile/android` 目录。
2. 同步 Gradle 并运行在模拟器或真机上（确保网络可连接到后端服务地址）。

## 免责声明
本项目仅供学习和研究使用，请勿用于商业用途。
