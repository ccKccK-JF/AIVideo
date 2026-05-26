package store

import (
	"fmt"
	"os"

	"shortvideo/services/gateway/internal/model"
	"shortvideo/pkg/mysql"

	"gorm.io/gorm"
)

type Store struct {
	DB *gorm.DB
}

func NewFromEnv() (*Store, error) {
	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		dsn = "root:root123@tcp(mysql:3306)/shortvideo?charset=utf8mb4&parseTime=True&loc=Local"
	}
	if err := mysql.Init(&mysql.Config{
		MasterDSN: dsn,
		MaxIdle:   5,
		MaxOpen:   20,
	}); err != nil {
		return nil, err
	}
	db := mysql.Get()
	if err := autoMigrate(db); err != nil {
		return nil, err
	}
	s := &Store{DB: db}
	if err := s.seedIfEmpty(); err != nil {
		return nil, err
	}

	return s, nil
}

func autoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.User{},
		&model.Video{},
		&model.Episode{},
		&model.Highlight{},
		&model.BranchPoint{},
		&model.GeneratedContent{},
		&model.Comment{},
		&model.ContentLike{},
		&model.VideoComment{},
		&model.VideoLike{},
		&model.Danmaku{},
	)
}

func (s *Store) seedIfEmpty() error {
	var n int64
	s.DB.Model(&model.Video{}).Count(&n)
	if n > 0 {
		return nil
	}
	return nil
}

func (s *Store) CreateUser(u *model.User) error {
	return s.DB.Create(u).Error
}

func (s *Store) GetUser(id uint) (*model.User, error) {
	var u model.User
	if err := s.DB.First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Store) GetUserByUsername(username string) (*model.User, error) {
	var u model.User
	if err := s.DB.Where("username = ?", username).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Store) ListVideos() ([]model.Video, error) {
	var list []model.Video
	err := s.DB.Order("id desc").Find(&list).Error
	return list, err
}

func (s *Store) ListVideosByUser(userID uint) ([]model.Video, error) {
	var list []model.Video
	err := s.DB.Where("user_id = ?", userID).Order("id desc").Find(&list).Error
	return list, err
}

func (s *Store) GetVideo(id uint) (*model.Video, error) {
	var v model.Video
	if err := s.DB.First(&v, id).Error; err != nil {
		return nil, err
	}
	return &v, nil
}

func (s *Store) CreateVideo(v *model.Video) error {
	return s.DB.Create(v).Error
}

func (s *Store) DeleteVideo(id uint) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		var eps []model.Episode
		if err := tx.Where("video_id = ?", id).Find(&eps).Error; err != nil {
			return err
		}
		for _, ep := range eps {
			if err := tx.Where("episode_id = ?", ep.ID).Delete(&model.Highlight{}).Error; err != nil {
				return err
			}
			if err := tx.Where("episode_id = ?", ep.ID).Delete(&model.BranchPoint{}).Error; err != nil {
				return err
			}
			var genIDs []uint
			tx.Model(&model.GeneratedContent{}).Where("episode_id = ?", ep.ID).Pluck("id", &genIDs)
			if len(genIDs) > 0 {
				tx.Where("content_id IN ?", genIDs).Delete(&model.Comment{})
				tx.Where("content_id IN ?", genIDs).Delete(&model.ContentLike{})
			}
			tx.Where("episode_id = ?", ep.ID).Delete(&model.GeneratedContent{})
		}
		if err := tx.Where("video_id = ?", id).Delete(&model.Episode{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Video{}, id).Error
	})
}

func (s *Store) ListEpisodesByVideo(videoID uint) ([]model.Episode, error) {
	var list []model.Episode
	err := s.DB.Where("video_id = ?", videoID).Find(&list).Error
	return list, err
}

func (s *Store) FirstEpisodeByVideo(videoID uint) (*model.Episode, error) {
	var ep model.Episode
	err := s.DB.Where("video_id = ?", videoID).Order("number asc").First(&ep).Error
	if err != nil {
		return nil, err
	}
	return &ep, nil
}

func (s *Store) GetEpisode(id uint) (*model.Episode, error) {
	var e model.Episode
	if err := s.DB.First(&e, id).Error; err != nil {
		return nil, err
	}
	return &e, nil
}

func (s *Store) SetEpisodeAnalysis(episodeID uint, status, summary string, duration int) error {
	updates := map[string]interface{}{
		"analysis_status": status,
		"plot_summary":    summary,
	}
	if duration > 0 {
		updates["duration"] = duration
	}
	return s.DB.Model(&model.Episode{}).Where("id = ?", episodeID).Updates(updates).Error
}

func (s *Store) UpdateVideoDesc(videoID uint, desc string) error {
	return s.DB.Model(&model.Video{}).Where("id = ?", videoID).Update("desc", desc).Error
}

func (s *Store) UpdateVideoInfo(videoID uint, title, desc string) error {
	updates := map[string]interface{}{}
	if title != "" {
		updates["title"] = title
	}
	if desc != "" {
		updates["desc"] = desc
	}
	if len(updates) == 0 {
		return nil
	}
	return s.DB.Model(&model.Video{}).Where("id = ?", videoID).Updates(updates).Error
}

func (s *Store) DeleteHighlightsByEpisode(episodeID uint) error {
	return s.DB.Where("episode_id = ?", episodeID).Delete(&model.Highlight{}).Error
}

func (s *Store) DeleteBranchPointsByEpisode(episodeID uint) error {
	return s.DB.Where("episode_id = ?", episodeID).Delete(&model.BranchPoint{}).Error
}

func (s *Store) CreateHighlight(h *model.Highlight) error {
	return s.DB.Create(h).Error
}

func (s *Store) CreateBranchPoint(b *model.BranchPoint) error {
	return s.DB.Create(b).Error
}

func (s *Store) ListHighlights(episodeID uint) ([]model.Highlight, error) {
	var list []model.Highlight
	err := s.DB.Where("episode_id = ?", episodeID).Order("time_point_ms asc").Find(&list).Error
	for i := range list {
		list[i].TimePoint = list[i].TimePointMs / 1000
	}
	return list, err
}

func (s *Store) GetHighlight(id uint) (*model.Highlight, error) {
	var h model.Highlight
	if err := s.DB.First(&h, id).Error; err != nil {
		return nil, err
	}
	h.TimePoint = h.TimePointMs / 1000
	return &h, nil
}

func (s *Store) ListBranchPoints(episodeID uint) ([]model.BranchPoint, error) {
	var list []model.BranchPoint
	err := s.DB.Where("episode_id = ?", episodeID).Find(&list).Error
	return list, err
}

func (s *Store) GetBranchPoint(id uint) (*model.BranchPoint, error) {
	var b model.BranchPoint
	if err := s.DB.First(&b, id).Error; err != nil {
		return nil, err
	}
	return &b, nil
}

func (s *Store) CreateGenerated(g *model.GeneratedContent) error {
	return s.DB.Create(g).Error
}

func (s *Store) GetGenerated(id uint) (*model.GeneratedContent, error) {
	var g model.GeneratedContent
	if err := s.DB.First(&g, id).Error; err != nil {
		return nil, err
	}
	return &g, nil
}

func (s *Store) ListGenerated(episodeID uint, limit int) ([]model.GeneratedContent, error) {
	var list []model.GeneratedContent
	q := s.DB.Order("created_at desc")
	if episodeID > 0 {
		q = q.Where("episode_id = ?", episodeID)
	}
	if limit <= 0 {
		limit = 20
	}
	err := q.Limit(limit).Find(&list).Error
	return list, err
}

func (s *Store) IncrGeneratedLike(id uint, delta int) error {
	return s.DB.Model(&model.GeneratedContent{}).Where("id = ?", id).
		UpdateColumn("like_count", gorm.Expr("like_count + ?", delta)).Error
}

func (s *Store) IncrVideoLike(id uint, delta int) error {
	return s.DB.Model(&model.Video{}).Where("id = ?", id).
		UpdateColumn("like_count", gorm.Expr("like_count + ?", delta)).Error
}

func (s *Store) IncrVideoComment(id uint) error {
	return s.DB.Model(&model.Video{}).Where("id = ?", id).
		UpdateColumn("comment_count", gorm.Expr("comment_count + 1")).Error
}

func (s *Store) IncrGeneratedComment(id uint) error {
	return s.DB.Model(&model.GeneratedContent{}).Where("id = ?", id).
		UpdateColumn("comment_count", gorm.Expr("comment_count + 1")).Error
}

func (s *Store) AddVideoLike(videoID uint, userID string) error {
	return s.DB.Create(&model.VideoLike{VideoID: videoID, UserID: userID}).Error
}

func (s *Store) AddVideoComment(videoID uint, userID, body string) error {
	return s.DB.Create(&model.VideoComment{VideoID: videoID, UserID: userID, Body: body}).Error
}

func (s *Store) HasVideoLike(videoID uint, userID string) (bool, error) {
	var n int64
	err := s.DB.Model(&model.VideoLike{}).
		Where("video_id = ? AND user_id = ?", videoID, userID).Count(&n).Error
	return n > 0, err
}

func (s *Store) RemoveVideoLike(videoID uint, userID string) error {
	return s.DB.Where("video_id = ? AND user_id = ?", videoID, userID).
		Delete(&model.VideoLike{}).Error
}

func (s *Store) ListVideoComments(videoID uint) ([]model.VideoComment, error) {
	var list []model.VideoComment
	err := s.DB.Where("video_id = ?", videoID).Order("created_at desc").Limit(50).Find(&list).Error
	return list, err
}

func (s *Store) HasLike(contentID uint, userID string) (bool, error) {
	var n int64
	err := s.DB.Model(&model.ContentLike{}).
		Where("content_id = ? AND user_id = ?", contentID, userID).Count(&n).Error
	return n > 0, err
}

func (s *Store) AddLike(contentID uint, userID string) error {
	return s.DB.Create(&model.ContentLike{ContentID: contentID, UserID: userID}).Error
}

func (s *Store) RemoveLike(contentID uint, userID string) error {
	return s.DB.Where("content_id = ? AND user_id = ?", contentID, userID).
		Delete(&model.ContentLike{}).Error
}

func (s *Store) ListComments(contentID uint) ([]model.Comment, error) {
	var list []model.Comment
	err := s.DB.Where("content_id = ?", contentID).Order("created_at desc").Limit(50).Find(&list).Error
	return list, err
}

func (s *Store) AddComment(c *model.Comment) error {
	return s.DB.Create(c).Error
}

func ParseUintID(s string) (uint, error) {
	var id uint
	_, err := fmt.Sscanf(s, "%d", &id)
	if err != nil || id == 0 {
		return 0, fmt.Errorf("invalid id")
	}
	return id, nil
}
