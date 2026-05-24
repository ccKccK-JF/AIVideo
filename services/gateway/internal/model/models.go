package model

import "time"

type Video struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `gorm:"index;default:0" json:"user_id"`
	Title        string    `gorm:"size:128" json:"title"`
	Cover        string    `gorm:"size:512" json:"cover"`
	Desc         string    `gorm:"size:512" json:"desc"`
	Episodes     int       `json:"episodes"`
	VideoURL     string    `gorm:"size:512" json:"video_url"`
	LikeCount    int       `gorm:"default:0" json:"like_count"`
	CommentCount int       `gorm:"default:0" json:"comment_count"`
	CreatedAt    time.Time `json:"created_at"`
}

type Episode struct {
	ID              uint   `gorm:"primaryKey" json:"id"`
	VideoID         uint   `json:"video_id"`
	Number          int    `json:"number"`
	Duration        int    `json:"duration"`
	VideoURL        string `gorm:"size:512" json:"url"`
	Title           string `gorm:"size:128" json:"title"`
	LocalPath       string `gorm:"size:512" json:"-"`
	AnalysisStatus  string `gorm:"size:32;default:pending" json:"analysis_status"`
	PlotSummary     string `gorm:"type:text" json:"plot_summary"`
}

type Highlight struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	EpisodeID    uint   `json:"episode_id"`
	TimePointMs  int    `json:"time_point_ms"`
	TimePoint    int    `gorm:"-" json:"time_point"`
	Type         string `gorm:"size:32" json:"type"`
	Content      string `gorm:"size:512" json:"content"`
	ComponentJSON string `gorm:"type:text" json:"component_json"`
	SortOrder    int    `json:"sort_order"`
}

type BranchPoint struct {
	ID            uint   `gorm:"primaryKey" json:"id"`
	EpisodeID     uint   `json:"episode_id"`
	TriggerType   string `gorm:"size:32" json:"trigger_type"`
	TimePointMs   int    `json:"time_point_ms"`
	OptionsJSON   string `gorm:"type:text" json:"options_json"`
	MappingJSON   string `gorm:"type:text" json:"mapping_json"`
	PromptHint    string `gorm:"size:256" json:"prompt_hint"`
}

type GeneratedContent struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	UserID        string    `gorm:"size:64;index" json:"user_id"`
	EpisodeID     uint      `json:"episode_id"`
	BranchPointID uint      `json:"branch_point_id"`
	InputPrompt   string    `gorm:"type:text" json:"input_prompt"`
	InputChoice   string    `gorm:"size:64" json:"input_choice"`
	Title         string    `gorm:"size:128" json:"title"`
	ContentBody   string    `gorm:"type:text" json:"content_body"`
	VideoURL      string    `gorm:"size:512" json:"video_url"`
	LikeCount     int       `json:"like_count"`
	CommentCount  int       `json:"comment_count"`
	CreatedAt     time.Time `json:"created_at"`
}

type Comment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ContentID uint      `gorm:"index" json:"content_id"`
	UserID    string    `gorm:"size:64" json:"user_id"`
	Body      string    `gorm:"type:text" json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

type ContentLike struct {
	ID        uint      `gorm:"primaryKey"`
	ContentID uint      `gorm:"uniqueIndex:idx_like" json:"content_id"`
	UserID    string    `gorm:"size:64;uniqueIndex:idx_like" json:"user_id"`
	CreatedAt time.Time
}

type VideoLike struct {
	ID        uint      `gorm:"primaryKey"`
	VideoID   uint      `gorm:"uniqueIndex:idx_vlike" json:"video_id"`
	UserID    string    `gorm:"size:64;uniqueIndex:idx_vlike" json:"user_id"`
	CreatedAt time.Time
}

type VideoComment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	VideoID   uint      `gorm:"index" json:"video_id"`
	UserID    string    `gorm:"size:64" json:"user_id"`
	Body      string    `gorm:"type:text" json:"body"`
	CreatedAt time.Time `json:"created_at"`
}
