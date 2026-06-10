# 弹幕系统设计方案 (Danmaku System Design)

## 1. 业务目标

弹幕系统用于支撑短剧播放过程中的实时文字互动，需要同时满足高并发读写、低延迟同步以及与视频播放轴的完美契合：

- **按时间轴精确展示**：与视频播放进度（currentTime）强绑定。
- **低延迟实时发送**：发送后，毫秒级广播给同一视频的其他观看者。
- **分段拉取 (Lazy Loading)**：避免打开视频时一次性加载数万条弹幕导致内存溢出。
- **播放器状态联动**：与播放器的暂停、播放、拖拽、剧情分支切换保持状态一致。

## 2. 系统架构设计

### 2.1 整体数据流向

**写链路（发送弹幕）**：
`Web Client (Axios) -> Nginx -> Gin Gateway -> MySQL (持久化) -> Redis (加入 ZSet) -> WebSocket Hub (广播) -> 其他 Web Clients`

**读链路（按需拉取）**：
`Web Client -> Nginx -> Gin Gateway -> Redis ZSet (按 time_point_ms 范围查) -> (若缓存穿透) MySQL -> Client Buffer`

### 2.2 核心数据模型

表名：`danmakus`

| 字段 | 类型 | 描述 |
|------|------|------|
| `id` | bigint | 主键自增 |
| `episode_id` | bigint | 关联的短剧/剧集 ID |
| `user_id` | varchar | 发送者标识 |
| `content` | varchar(255)| 弹幕纯文本内容 |
| `time_point_ms` | int | 视频播放时间戳 (毫秒) |
| `color` | varchar(10) | 弹幕颜色 (如 #FFFFFF) |
| `type` | tinyint | 弹幕类型 (0: 滚动, 1: 顶部, 2: 底部) |
| `created_at` | datetime | 记录入库时间 |

**数据库索引建议**：
`idx_episode_time (episode_id, time_point_ms)` —— 加速分段拉取查询。

## 3. Redis 缓存设计

由于弹幕是典型的时间序列数据，使用 Redis 的 **ZSet (有序集合)** 是最佳实践。

- **Key**: `danmaku:ep:{episode_id}`
- **Score**: `time_point_ms` (利用时间戳打分)
- **Member**: 序列化后的弹幕 JSON 字符串，例如 `{"id":1,"content":"前方高能","time_point_ms":12000}`。

*查询操作*：使用 `ZRANGEBYSCORE` 极速获取某个时间窗口（如 0~30000 毫秒）内的所有弹幕。

## 4. 前端分片加载与渲染策略

前端基于 React 组件 `DanmakuOverlay.tsx` 实现，采取以下策略保证性能：

1. **30 秒分片策略**：
   - 根据视频当前的 `currentTimeMs / 30000` 计算当前所处的 Segment。
   - 如果该 Segment 未加载，则发起 HTTP 请求 `GET /api/v1/episodes/:id/danmakus?start_ms=X&end_ms=Y` 获取数据。
2. **防碰撞与轨道维护**：
   - 维护多条水平轨道 (Tracks)，当一条弹幕进入时，检查当前轨道最后一条弹幕是否已完全移出屏幕边缘。
   - 若冲突，则向下寻找空闲轨道。
3. **播放器联动**：
   - 当 `video.paused` 时，冻结所有 CSS / Framer Motion 动画。
   - 当用户拖拽进度条时，清空当前屏幕弹幕并重置 Segment 索引。

## 5. WebSocket 实时广播与容错处理

系统通过 WebSocket 进行新弹幕、高光点触发的实时广播。

### 5.1 握手与连接
前端连接 URL：`ws://<host>/ws?episode_id={id}`
*(注：此前前端错误传递 `?room=x` 导致后端 400 握手失败，现已修复强制对齐 `episode_id`)*。

### 5.2 容错与防抖设计 (已应用)
在 `Player.tsx` 接收消息时，网络波动或服务端返回异常可能导致脏数据。前端已加入严格的异常捕获：
```typescript
ws.onmessage = (event) => {
  try {
    const data = JSON.parse(event.data);
    // 处理逻辑...
  } catch (e) {
    console.error('Failed to parse websocket message:', e);
  }
};
```
在拉取弹幕列表赋值给状态时，加入了 `Array.isArray()` 拦截，防止抛出 `TypeError: D is not iterable` 导致 React 渲染树崩溃。

## 6. 后续演进路线

1. **大流量削峰**：引入 RabbitMQ 或 Kafka，将弹幕的数据库入库操作异步化，提升写吞吐量。
2. **弹幕审核**：在消息进入 WebSocket Hub 和 MySQL 前，调用外部 AI 内容审核接口过滤敏感词汇。
3. **智能弹幕防挡**：利用 AI 视觉识别视频中的人物面部，前端渲染时自动避开面部区域（蒙版处理）。
