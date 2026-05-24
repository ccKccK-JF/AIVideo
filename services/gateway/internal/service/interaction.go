package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"shortvideo/pkg/redis"

	red "github.com/redis/go-redis/v9"
)

const (
	keyHighlightCount = "hl:%d:count"
	keyHighlightDedup = "hl:%d:dedup:%s"
	keyEpisodeRecent  = "ep:%d:recent"
	dedupTTL          = 24 * time.Hour
	recentMax         = 30
)

type InteractionService struct{}

func NewInteractionService() *InteractionService {
	return &InteractionService{}
}

type RecentItem struct {
	UserMask    string `json:"user_mask"`
	Action      string `json:"action"`
	HighlightID int    `json:"highlight_id"`
	Ts          int64  `json:"ts"`
}

func (s *InteractionService) Record(ctx context.Context, episodeID, highlightID uint, userID, action string) (int64, bool, error) {
	rdb := redis.Get()
	dedupKey := fmt.Sprintf(keyHighlightDedup, highlightID, userID)
	ok, err := rdb.SetNX(ctx, dedupKey, "1", dedupTTL).Result()
	if err != nil {
		return 0, false, err
	}
	if !ok {
		return 0, false, nil
	}
	countKey := fmt.Sprintf(keyHighlightCount, highlightID)
	total, err := rdb.Incr(ctx, countKey).Result()
	if err != nil {
		return 0, true, err
	}
	item := RecentItem{
		UserMask:    maskUser(userID),
		Action:      action,
		HighlightID: int(highlightID),
		Ts:          time.Now().Unix(),
	}
	raw, _ := json.Marshal(item)
	recentKey := fmt.Sprintf(keyEpisodeRecent, episodeID)
	pipe := rdb.Pipeline()
	pipe.LPush(ctx, recentKey, string(raw))
	pipe.LTrim(ctx, recentKey, 0, recentMax-1)
	pipe.Expire(ctx, recentKey, 48*time.Hour)
	_, _ = pipe.Exec(ctx)
	return total, true, nil
}

func (s *InteractionService) GetCount(ctx context.Context, highlightID uint) (int64, error) {
	n, err := redis.Get().Get(ctx, fmt.Sprintf(keyHighlightCount, highlightID)).Int64()
	if err == red.Nil {
		return 0, nil
	}
	return n, err
}

func (s *InteractionService) GetRecent(ctx context.Context, episodeID uint, limit int) ([]RecentItem, error) {
	if limit <= 0 {
		limit = 15
	}
	raw, err := redis.Get().LRange(ctx, fmt.Sprintf(keyEpisodeRecent, episodeID), 0, int64(limit-1)).Result()
	if err != nil {
		return nil, err
	}
	items := make([]RecentItem, 0, len(raw))
	for _, r := range raw {
		var it RecentItem
		if json.Unmarshal([]byte(r), &it) == nil {
			items = append(items, it)
		}
	}
	return items, nil
}

func maskUser(userID string) string {
	if len(userID) <= 4 {
		return "鐢ㄦ埛" + userID
	}
	return "鐢ㄦ埛" + userID[len(userID)-4:]
}
