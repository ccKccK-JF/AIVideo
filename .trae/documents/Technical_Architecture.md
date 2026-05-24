## 1. 架构设计
```mermaid
graph TD
    subgraph "Frontend (Web)"
        UI["React 18 UI Components"]
        State["Zustand State Management"]
        API_Client["Axios / Fetch Client"]
        Player["Video.js / HTML5 Player"]
    end
    subgraph "Backend Services (Existing)"
        Gateway["Go Gateway API"]
        AIGC["AIGC Service"]
    end
    UI --> State
    State --> API_Client
    API_Client --> Gateway
    Gateway --> AIGC
```

## 2. 技术栈说明
- **前端框架**: React 18 + Vite
- **UI 样式**: Tailwind CSS + Framer Motion (用于丝滑复杂的轻奢动画和视差交互) + Lucide Icons
- **路由**: React Router v6
- **状态管理**: Zustand
- **项目初始化工具**: Vite (`npm create vite@latest web -- --template react-ts`)
- **播放器**: 原生 HTML5 视频结合自定义控制栏与浮层。

## 3. 路由定义
| 路由路径 | 页面目的 |
|-------|---------|
| `/` | 首页：视频发现流，极简瀑布流卡片 |
| `/video/:id` | 沉浸式播放页：全屏播放与交互特效，分支选择 |

## 4. API 交互定义 (对接现有 Go Gateway)
- `GET /api/v1/videos` : 获取视频列表
- `GET /api/v1/episodes/:id/analysis` : 获取剧集高光点与分支点
- `POST /api/v1/branch/generate` : 提交剧情分支选择，触发 AIGC 视频生成
- `POST /api/v1/interact` : 提交用户在高光时刻的互动（点赞等）

## 5. 项目结构规划
```text
web/
├── src/
│   ├── assets/       # 静态资源
│   ├── components/   # 可复用组件 (Button, GlassCard)
│   ├── pages/        # 页面 (Home, Player)
│   ├── store/        # Zustand 状态
│   ├── utils/        # 工具函数
│   ├── App.tsx       # 根组件
│   └── main.tsx      # 入口
├── index.html
├── tailwind.config.js
└── package.json
```
