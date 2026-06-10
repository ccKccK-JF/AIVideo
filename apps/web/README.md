# Web 前端说明

`apps/web` 是互动短剧平台的 React Web 客户端。

## 功能范围

- 首页短剧列表展示
- 登录 / 注册弹窗
- 视频上传入口
- 沉浸式播放页
- 高光互动卡片
- 剧情分支弹层
- 评论抽屉
- 弹幕浮层与实时同步

## 技术栈

- React 18
- TypeScript
- Vite
- Tailwind CSS
- Framer Motion
- Zustand
- Axios

## 本地开发

```bash
cd apps/web
npm install
npm run dev
```

默认访问地址：

```text
http://localhost:5173
```

## 生产构建

```bash
cd apps/web
npm run build
```

## 环境变量

前端支持以下变量：

```env
VITE_API_BASE_URL=/api/v1
VITE_API_HOST=
VITE_WS_HOST=
```

说明：

- 在 Docker 生产环境中，推荐使用相对路径 `/api/v1`
- `VITE_API_HOST` 用于拼接视频文件地址
- `VITE_WS_HOST` 用于 WebSocket 连接

## 关键文件

- `src/pages/Home.tsx`：首页短剧列表
- `src/pages/Player.tsx`：播放器页、高光互动、剧情分支
- `src/components/DanmakuOverlay.tsx`：弹幕浮层
- `src/components/CommentsDrawer.tsx`：评论抽屉
- `src/utils/api.ts`：统一接口层
- `src/store/useStore.ts`：用户与视频状态

## 已修复问题

### 1. Tailwind 构建顺序

`src/index.css` 已按正确顺序声明：

```css
@import ...;
@tailwind base;
@tailwind components;
@tailwind utilities;
```

### 2. 剧情分支接口路径

前端现已统一使用：

```text
POST /api/v1/branches/generate
```

### 3. 非 JSON 响应保护

上传接口已增加 `content-type` 判断，避免把 HTML 错误页直接当成 JSON 解析。
