# 弹幕系统设计方案 (Danmaku System Design)

## 1. 业务需求分析
短视频/互动视频播放过程中，用户需要实时发送和观看弹幕。
核心特点：
- **高并发写**：热门视频同时会有大量用户发送弹幕。
- **高并发读**：大量用户同时拉取某一个时间段的弹幕。
- **时间轴匹配**：弹幕必须与视频播放的时间戳（TimePoint）严格对齐。
- **低延迟/实时性**：用户发出的弹幕应能较快展示在其他正在观看同一视频进度的用户屏幕上。

## 2. 核心架构设计

### 2.1 整体架构
弹幕系统采用 **“异步削峰 + 读写分离 + 本地缓存”** 的架构思想。
- **写链路（发弹幕）**：Client -> Gateway -> MQ (Kafka/Redis Stream) -> Consumer -> DB + Cache
- **读链路（拉取弹幕）**：Client -> Gateway -> Cache (Redis) -> DB

### 2.2 数据模型设计 (DB)

**表名：`danmakus` (弹幕表)**
| 字段名 | 类型 | 说明 | 索引 |
| :--- | :--- | :--- | :--- |
| id | bigint | 主键 ID (雪花算法/自增) | Primary Key |
| episode_id | bigint | 所属剧集/视频ID | Index |
| user_id | varchar | 发送弹幕的用户ID | |
| content | varchar(255)| 弹幕文本内容 | |
| time_point_ms | int | 视频中的时间戳(毫秒) | Index |
| color | varchar(10) | 弹幕颜色 (如 #FFFFFF) | |
| type | tinyint | 弹幕类型(0:滚动, 1:顶部, 2:底部)| |
| created_at | datetime | 发送时间 | |
| status | tinyint | 状态(0:正常, 1:删除/审核中)| |

*索引建议*：`idx_episode_time (episode_id, time_point_ms)` 联合索引，用于按视频段落拉取弹幕。

### 2.3 缓存设计 (Redis)
由于如果每次播放都查数据库会压垮 DB，采用 Redis ZSet 或 Sorted Set (ZSET) 做缓存。

**结构：`Sorted Set`**
- **Key**: `danmaku:ep:{episode_id}`
- **Score**: `time_point_ms` (视频播放时间戳)
- **Member**: `JSON String` (包含弹幕 ID, content, color, time_point_ms 等信息)

**优势**：
利用 `ZRANGEBYSCORE` 命令，可以非常快速地获取 `[start_time, end_time]` 区间内的所有弹幕。

### 2.4 通信协议设计

#### 2.4.1 WebSocket 实时推送 (适用直播/在线人数极多的放映室)
通过现有的 `Hub` (在 `gateway/internal/handler/hub_broadcast.go`) 进行房间内广播：
```json
{
  "type": "danmaku",
  "episode_id": 123,
  "time_point_ms": 15000,
  "content": "前方高能！",
  "color": "#FF0000"
}
```

#### 2.4.2 HTTP 分段拉取 (适用点播/普通短视频)
播放器预加载机制：每隔一定时间（如 30 秒或 1 分钟）请求一次下一个时间段的弹幕数据。
- **请求**：`GET /api/v1/episodes/:id/danmakus?start_ms=0&end_ms=30000`
- **响应**：
```json
{
  "code": 0,
  "data": [
    {"id": 101, "time_point_ms": 1200, "content": "第一!", "color": "#FFF", "type": 0},
    {"id": 105, "time_point_ms": 15500, "content": "火钳刘明", "color": "#FFF", "type": 0}
  ]
}
```

## 3. 关键业务流程

### 3.1 发送弹幕 (Write)
1. **客户端请求**：通过 HTTP/WS 发送弹幕数据 (含 `episode_id`, `time_point_ms`, `content`)。
2. **限流防刷**：网关层校验用户频率（IP / UserID 级别），避免恶意刷屏。
3. **敏感词过滤**：本地字典匹配 / 接入外部审核 API (如阿里盾) 进行异步或同步审核。
4. **消息队列**：将验证通过的弹幕放入 Redis Stream 或 Kafka 队列。
5. **消费者入库**：后端 Worker 异步消费 MQ，批量将弹幕写入 MySQL，同时使用 `ZADD` 将数据写入 Redis 缓存。
6. **实时分发 (可选)**：如果是在线放映厅模式，同时通过 WebSocket 将弹幕推送给正在看该进度的其他用户。

### 3.2 拉取弹幕 (Read)
1. **预加载**：客户端视频初始化时，拉取 `[0, 60000]` (前60秒) 的弹幕。
2. **读缓存**：Gateway 收到请求后，先用 `ZRANGEBYSCORE` 查 Redis。
3. **缓存击穿防护**：
   - 如果 Redis 有数据，直接返回。
   - 如果 Redis 无数据（或者 key 过期），加分布式锁，由一个请求去 MySQL 中按照 `episode_id` 查出数据，写入 Redis，再返回。
4. **动态加载**：播放到 45 秒时，客户端静默拉取 `[60000, 120000]` 的弹幕，拼接在本地播放器引擎的队列中。

## 4. 进阶优化策略 (针对海量数据)

1. **弹幕防重叠与轨道计算**：由前端播放器(如 DPlayer, DanmakuPlayer)处理，后端只负责提供时间戳。
2. **数据冷热分离**：
   - 热数据：近 7 天发布或高播放量视频，弹幕常驻 Redis。
   - 冷数据：Redis 设置 TTL，过期后自动淘汰，查询时从 MySQL 回源。
3. **弹幕聚合/抽样**：对于千万级播放的视频，某一秒可能存在 1000 条弹幕。服务端在拉取时可以根据客户端设备的密度配置进行抽样（例如每秒最多返回 50 条），防止前端渲染卡顿。
4. **Protobuf/WebSocket 二进制传输**：替代 JSON，缩小弹幕传输体积，节约带宽成本。

## 5. 后续开发计划建议
1. 在 `pkg/redis` 增加 ZSet 相关方法封装。
2. 在 `model` 中增加 `Danmaku` 实体定义。
3. 在 `handler` 新增 `AddDanmaku` 和 `ListDanmakus` 接口。
4. 结合当前的高光/互动点(`Hub`)进行 WS 广播联动。
