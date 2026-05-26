package store

import (
	"shortvideo/services/gateway/internal/model"
)

// CreateDanmaku 创建弹幕
func (s *Store) CreateDanmaku(d *model.Danmaku) error {
	return s.DB.Create(d).Error
}

// ListDanmakusByTime 根据时间段拉取弹幕
func (s *Store) ListDanmakusByTime(episodeID uint, startMs, endMs int) ([]model.Danmaku, error) {
	var list []model.Danmaku
	err := s.DB.Where("episode_id = ? AND time_point_ms >= ? AND time_point_ms <= ? AND status = 0",
		episodeID, startMs, endMs).
		Order("time_point_ms asc").
		Find(&list).Error
	return list, err
}
