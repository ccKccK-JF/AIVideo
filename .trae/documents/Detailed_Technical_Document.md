# Cinema AI 详细技术方案与开发文档

## 1. 模块分析与架构说明

### 1.1 核心模块拆解
本项目是一个高度互动的 AIGC 短剧平台，整体拆分为以下四个核心模块：
1. **内容流媒体与存储模块**：负责短剧大文件的接收、本地缓存、阿里云 OSS 上传以及视频链接的分发。
2. **AI 分析与生成模块 (AIGC Engine)**：对接大语言模型，负责短剧剧情的文本理解、高光时刻打点、剧情分支剧本生成，以及调用底层 FFmpeg 实现视频分支的物理降级合成。
3. **互动与实时通信模块**：基于 WebSocket、Redis ZSet 和 MySQL，实现弹幕的高并发收发、时间轴对齐拉取，以及高光点赞的全服广播。
4. **端上沉浸式渲染模块**：前端 React 播放器深度接管视频时间轴，融合 Framer Motion 动效，实现弹幕防碰撞轨道和互动 UI 的无缝叠加。

### 1.2 整体流程图
```mermaid
graph TD
    A[用户观看短剧] -->|onTimeUpdate| B{到达关键时间点?}
    B -- 是高光点 --> C[弹出高光互动UI]
    C -->|用户点击| D[触发动效 & 发送WS广播]
    D --> E[其他用户屏幕同步特效]
    
    B -- 是分支点 --> F[视频暂停 弹出分支选项]
    F -->|提交选择| G[网关请求 AIGC 服务]
    G --> H[DeepSeek 生成分支剧本]
    H --> I[FFmpeg 降级合成视频分支]
    I --> J[前端无缝切换播放新视频]
```

### 1.3 整体架构图
```mermaid
graph TD
    subgraph Client [React 客户端]
        Player[定制播放器]
        Danmaku[防碰撞弹幕轨道]
        Store[Zustand 状态]
    end

    subgraph Gateway [接入与网关层]
        Nginx[Nginx 反向代理]
        Gin[Go Gin API Gateway]
    end

    subgraph Services [后端微服务逻辑]
        AIGC[AIGC 剧本与高光引擎]
        Media[FFmpeg 视频处理引擎]
        WS[WebSocket 广播中心]
    end

    subgraph Infra [底层基建]
        MySQL[(MySQL 持久化)]
        Redis[(Redis 缓存/排序)]
        OSS[(阿里云 OSS)]
    end

    Player <-->|HTTP/WS| Nginx
    Nginx <--> Gin
    Gin --> AIGC & Media & WS
    Gin <--> MySQL & Redis & OSS
```

---

## 2. 核心模块技术选型与理由

| 领域 | 技术栈 | 选型理由考量 |
|------|--------|--------------|
| **前端UI/逻辑** | React 18 + Zustand | React 的声明式 UI 完美契合视频时间轴驱动的组件渲染；Zustand 极简且没有 Redux 的样板代码，适合维护弹幕和播放器状态。 |
| **前端动效** | Framer Motion | 高光互动需要物理级顺滑的弹出、震动和粒子散开特效，CSS 难以维护复杂序列，Framer 提供了最优雅的 API。 |
| **后端网关** | Go (Gin) | 弹幕和高光广播属于典型的高并发、IO 密集型场景，Go 的 Goroutine 天生适合处理海量 WebSocket 长连接。 |
| **视频存储** | 阿里云 OSS (minio-go) | 视频文件动辄百兆，自建存储带宽成本极高。集成 OSS 能利用 CDN 极速分发，`minio-go` 提供了兼容 S3 的优秀接口。 |
| **弹幕缓存** | Redis (ZSet) | 弹幕需要根据视频的 `time_point_ms` 进行排序和区间范围查询，Redis 的有序集合（ZSet）是解决时间轴拉取的完美数据结构。 |
| **视频降级** | FFmpeg (`filter_complex`)| 在缺乏昂贵的文生视频模型时，利用底层 FFmpeg 极速对视频进行调色、模糊、变速等滤镜叠加，低成本实现分支效果闭环。 |

---

## 3. 大模型 / AI 能力使用说明

### 3.1 模型选择与调用方式
- **主力模型**：采用双轨大模型方案：`qwen-plus` 处理文本、`qwen-vl-max` 处理视觉，配合 `wan2.1-video-edit-720p` 生成视频分支。
- **降级策略**：`ffmpeg filter_complex` 在无视频生成模型时作为保底策略兜底。
- **调用方式**：采用 **OpenAI 兼容模式**。系统通过配置 `VOLC_ARK_BASE_URL=https://dashscope.aliyuncs.com/compatible-mode/v1`，使用标准 OpenAI SDK 接口格式发起 HTTP 请求，实现了底层模型的灵活切换。

### 3.2 Prompt 设计与组织
为了让大模型充当“智能短剧导演”，我们采用了**强结构化约束**的 Prompt 设计：
1. **双轨架构设计**：优先利用 `qwen-vl-max` 结合视频抽帧来理解角色微表情与场景。
2. **强制结构化输出**：系统明确规定输出格式为 `{"summary":"...","highlights":[...],"branch_point":{...}}`。
3. **角色设定**：你是一个专业的短剧分析引擎。
4. **任务拆解**：你需要分析剧情，找出情绪最高涨的时刻（高光点），并在剧情面临抉择的时刻（分支点）提供 2-3 个选项。
5. **输出强制约束 (JSON)**：
```text
请务必只返回合法的 JSON，不要包裹 Markdown 代码块。格式如下：
{
  "highlights": [
    { "time_point_ms": 12000, "content": "男主反击", "type": "burst", "component_json": "{\"emoji\":\"🔥\",\"label\":\"燃爆了\"}" }
  ],
  "branch_point": {
    "time_point_ms": 30000, "prompt_hint": "女主该如何回应？", "options": ["原谅他", "转身离开"]
  }
}
```
**工程兜底**：通过正则表达式 `(?s)\{.*\}` 提取纯 JSON 字符串，防止大模型“幻觉”携带 `<think>` 标签或 Markdown 格式导致后端解析崩溃。

---

## 4. 工程难点与解决方案

### 难点 1：海量弹幕的内存溢出与端上渲染卡顿
**问题**：当一部热门短剧有上万条弹幕时，前端如果一次性渲染所有 DOM 节点，会导致 React 渲染树严重卡顿，甚至浏览器内存溢出。
**解决方案**：
- **后端支持**：利用 Redis ZSet 的 `ZRANGEBYSCORE`，提供按毫秒区间的弹幕拉取接口。
- **前端分片懒加载**：在 `DanmakuOverlay.tsx` 中，监听视频 `currentTime`，将视频划分为 30 秒一个的 Segment。只有当播放器进入新的 Segment 时，才发起 HTTP 请求拉取下一段弹幕，并在内存中及时清理已经飘出屏幕的废弃弹幕节点。

### 难点 2：视频分支生成的极高延迟与成本
**问题**：真正调用视频生成模型（如 Sora、Wan2.7）生成 10 秒视频往往需要等待几分钟，且 API 成本高昂，完全破坏了用户看短剧的连贯体验。
**解决方案（双轨降级机制）**：
- 在代码中预埋了 **FFmpeg Fallback** 逻辑。当用户选择分支时，系统仅调用 DeepSeek 极速生成文本剧本（约 1-2 秒）。
- 随后，Go 后端调用本地 `ffmpeg -filter_complex`，根据选项的“情绪色彩”，对原视频的一小段施加物理滤镜（如：选择“原谅”则调暖色调，选择“离开”则施加灰度滤镜+慢动作）。整个降级生成过程只需 2-3 秒，极大降低了成本并保住了体验闭环。

### 难点 3：复杂网络环境下的前后端联调与崩溃
**问题**：在联调过程中，由于 Nginx 对上传文件的体积限制，大文件上传会触发 413 错误并返回 HTML 页面，导致前端 `JSON.parse` 报错；同时，后端偶尔返回空数组时，前端解构赋值会引发 `TypeError: D is not iterable` 导致整个 React 页面黑屏。
**解决方案**：
- **基建层**：修改 Nginx 代理配置，增加 `client_max_body_size 1024m;`。
- **容错层**：在 React 组件的接口回包处理处，全面增加 `Array.isArray(res)` 类型守卫，并在 WebSocket 的 `onmessage` 中加入严密的 `try-catch` 包裹，实现了极致的健壮性。

---

## 5. 工作项拆分与排期

假设团队由 4 人组成，开发周期为 2 周（10 个工作日）。

### 角色分工
- **同学 A (前端/客户端)**：负责 React 播放器、弹幕轨道算法、Framer Motion 动效交互。
- **同学 B (后端开发)**：负责 Go 网关、视频上传、WebSocket 弹幕广播、数据库与 Redis 读写。
- **同学 C (AI 与多媒体)**：负责 DeepSeek Prompt 调优、JSON 提纯解析、FFmpeg 滤镜脚本编写。
- **同学 D (运维与部署)**：负责 Docker Compose 编排、Nginx 调优、OSS 联调与排错测试。

### 迭代排期表

| 阶段 | 时间 | 核心目标 | 关键产出物 |
|------|------|----------|------------|
| **Phase 1: 基础设施** | Day 1-2 | 完成数据库设计、Docker 骨架搭建与 OSS 直传联调。 | `docker-compose.yml`, 上传 API 跑通 |
| **Phase 2: 核心播放** | Day 3-4 | 前端接管 HTML5 播放器，完成视频列表与沉浸式播放页。 | React 播放器组件，接口对齐 |
| **Phase 3: AI引擎** | Day 5-6 | 对接 DeepSeek 跑通高光/分支 JSON 提取；完成 FFmpeg 降级脚本。 | AIGC Service, 滤镜处理函数 |
| **Phase 4: 实时通信** | Day 7-8 | 完成基于 WebSocket 的高光广播与防碰撞弹幕渲染算法。 | `DanmakuOverlay.tsx`, WS Hub |
| **Phase 5: 联调与修复**| Day 9-10| 解决 413/400 网络错误，增加端上容错，合并代码并提交 Gitee。 | 全链路跑通，输出最终文档 |
