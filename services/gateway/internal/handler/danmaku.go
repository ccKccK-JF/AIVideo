package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"shortvideo/pkg/errcode"
	"shortvideo/pkg/redis"
	"shortvideo/services/gateway/internal/model"
	"shortvideo/services/gateway/internal/store"

	"github.com/gin-gonic/gin"
	redisV9 "github.com/redis/go-redis/v9"
)

// AddDanmaku 发送弹幕
func (a *API) AddDanmaku(c *gin.Context) {
	episodeID, err := store.ParseUintID(c.Param("id"))
	if err != nil {
		a.Fail(c, errcode.ParamError, "invalid episode id")
		return
	}

	var req struct {
		UserID      string `json:"user_id"`
		Content     string `json:"content" binding:"required"`
		TimePointMs int    `json:"time_point_ms" binding:"required"`
		Color       string `json:"color"`
		Type        int8   `json:"type"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		a.Fail(c, errcode.ParamError, err.Error())
		return
	}

	uid := resolveInteractUserID(c, req.UserID)
	if req.Color == "" {
		req.Color = "#FFFFFF"
	}

	d := &model.Danmaku{
		EpisodeID:   episodeID,
		UserID:      uid,
		Content:     req.Content,
		TimePointMs: req.TimePointMs,
		Color:       req.Color,
		Type:        req.Type,
		CreatedAt:   time.Now(),
	}

	// 1. 落库
	if err := a.Store.CreateDanmaku(d); err != nil {
		a.Fail(c, errcode.DBError, "Failed to create danmaku")
		return
	}

	// 2. 写入 Redis 缓存 (ZSet)
	rdb := redis.Get()
	cacheKey := fmt.Sprintf("danmaku:ep:%d", episodeID)
	data, _ := json.Marshal(d)
	rdb.ZAdd(context.Background(), cacheKey, redisV9.Z{
		Score:  float64(d.TimePointMs),
		Member: string(data),
	})
	// 可选：设置过期时间，冷热分离
	rdb.Expire(context.Background(), cacheKey, 7*24*time.Hour)

	// 3. (可选) WebSocket 实时广播给正在观看同一集的用户
	room := strconv.FormatUint(uint64(episodeID), 10)
	a.Hub.BroadcastJSON(room, gin.H{
		"type":          "danmaku_new",
		"id":            d.ID,
		"episode_id":    d.EpisodeID,
		"time_point_ms": d.TimePointMs,
		"content":       d.Content,
		"color":         d.Color,
		"danmaku_type":  d.Type,
	})

	a.OK(c, d)
}

// ListDanmakus 分段拉取弹幕
func (a *API) ListDanmakus(c *gin.Context) {
	episodeID, err := store.ParseUintID(c.Param("id"))
	if err != nil {
		a.Fail(c, errcode.ParamError, "invalid episode id")
		return
	}

	startMs, _ := strconv.Atoi(c.DefaultQuery("start_ms", "0"))
	endMs, _ := strconv.Atoi(c.DefaultQuery("end_ms", "60000")) // 默认拉取60秒

	ctx := context.Background()
	rdb := redis.Get()
	cacheKey := fmt.Sprintf("danmaku:ep:%d", episodeID)

	// 1. 尝试从 Redis ZSet 获取
	// 注意：实际生产中需要处理“缓存击穿”与“缓存穿透”逻辑（如果 Redis 没有该 key 的记录，需去 DB 取并重建缓存）
	// 为简单起见，这里假设缓存存在。若缓存中获取的数量为0，且 key 存在，说明该段确实没有。
	// 若 key 不存在，则去 DB 拉取全量并缓存。
	exists, _ := rdb.Exists(ctx, cacheKey).Result()
	if exists == 0 {
		// 缓存不存在，触发回源
		all, err := a.Store.ListDanmakusByTime(episodeID, 0, 99999999) // 简单全量拉取，生产环境可分片
		if err == nil && len(all) > 0 {
			var zs []redisV9.Z
			for _, d := range all {
				b, _ := json.Marshal(d)
				zs = append(zs, redisV9.Z{Score: float64(d.TimePointMs), Member: string(b)})
			}
			rdb.ZAdd(ctx, cacheKey, zs...)
			rdb.Expire(ctx, cacheKey, 7*24*time.Hour)
		}
	}

	// 2. 使用 ZRangeByScore 拉取特定时间段弹幕
	opt := &redisV9.ZRangeBy{
		Min: strconv.Itoa(startMs),
		Max: strconv.Itoa(endMs),
	}
	res, err := rdb.ZRangeByScore(ctx, cacheKey, opt).Result()
	if err != nil {
		a.Fail(c, errcode.RedisError, "Failed to get danmakus")
		return
	}

	var out []model.Danmaku
	for _, v := range res {
		var d model.Danmaku
		if err := json.Unmarshal([]byte(v), &d); err == nil {
			out = append(out, d)
		}
	}

	a.OK(c, out)
}
