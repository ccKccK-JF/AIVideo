package model

import "time"

// Video 视频主表：记录剧集的基本信息（如标题、封面、总点赞数等）
type Video struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `gorm:"index;default:0" json:"user_id"` // 上传者的用户ID
	Title        string    `gorm:"size:128" json:"title"`          // 视频标题
	Cover        string    `gorm:"size:512" json:"cover"`          // 封面图地址
	Desc         string    `gorm:"size:512" json:"desc"`           // 视频描述
	Episodes     int       `json:"episodes"`                       // 总集数（当前主要为单集模式）
	VideoURL     string    `gorm:"size:512" json:"video_url"`      // 视频播放地址
	LikeCount    int       `gorm:"default:0" json:"like_count"`    // 累计点赞数
	CommentCount int       `gorm:"default:0" json:"comment_count"` // 累计评论数
	CreatedAt    time.Time `json:"created_at"`                     // 创建时间
}

// Episode 剧集明细表：记录视频的具体分段及 AI 分析后的剧情摘要
type Episode struct {
	ID              uint   `gorm:"primaryKey" json:"id"`
	VideoID         uint   `json:"video_id"`                    // 关联的 Video ID
	Number          int    `json:"number"`                      // 第几集
	Duration        int    `json:"duration"`                    // 视频时长（秒）
	VideoURL        string `gorm:"size:512" json:"url"`         // 视频地址
	Title           string `gorm:"size:128" json:"title"`       // 单集标题
	LocalPath       string `gorm:"size:512" json:"-"`           // 服务器本地存储路径（用于 FFmpeg 处理）
	AnalysisStatus  string `gorm:"size:32;default:pending" json:"analysis_status"` // AI分析状态: pending, processing, ready, failed
	PlotSummary     string `gorm:"type:text" json:"plot_summary"` // AI 生成的剧情梗概
}

// Highlight 高光互动点：视频中自动弹出的特效、变速或交互组件
type Highlight struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	EpisodeID    uint   `json:"episode_id"`            // 关联的 Episode ID
	TimePointMs  int    `json:"time_point_ms"`         // 触发时间点（毫秒）
	TimePoint    int    `gorm:"-" json:"time_point"`   // 触发时间点（秒，前端展示用）
	Type         string `gorm:"size:32" json:"type"`   // 特效类型: surprise, love, fire, shock, burst
	Content      string `gorm:"size:512" json:"content"` // 互动文案
	ComponentJSON string `gorm:"type:text" json:"component_json"` // 复杂的 UI 组件配置 JSON
	SortOrder    int    `json:"sort_order"`            // 排序顺序
}

// BranchPoint 剧情分支点：视频播放到特定位置弹出的“命运十字路口”选项
type BranchPoint struct {
	ID            uint   `gorm:"primaryKey" json:"id"`
	EpisodeID     uint   `json:"episode_id"`           // 关联的 Episode ID
	TriggerType   string `gorm:"size:32" json:"trigger_type"` // 触发类型: auto, user_click
	TimePointMs   int    `json:"time_point_ms"`        // 触发时间点（毫秒）
	OptionsJSON   string `gorm:"type:text" json:"options_json"` // 分支选项 JSON (如：["选择A", "选择B"])
	MappingJSON   string `gorm:"type:text" json:"mapping_json"` // 选项与后续剧情的映射关系 JSON
	PromptHint    string `gorm:"size:256" json:"prompt_hint"` // 给 AI 生成后续剧情的提示词引导
}

// GeneratedContent AIGC 生成的二创视频/剧情内容记录
type GeneratedContent struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	UserID        string    `gorm:"size:64;index" json:"user_id"` // 用户唯一标识（字符串格式，用于 AIGC 溯源）
	EpisodeID     uint      `json:"episode_id"`
	BranchPointID uint      `json:"branch_point_id"`      // 触发该生成的节点 ID
	InputPrompt   string    `gorm:"type:text" json:"input_prompt"` // 用户输入的提示词
	InputChoice   string    `gorm:"size:64" json:"input_choice"`   // 用户选择的分支选项名
	Title         string    `gorm:"size:128" json:"title"`
	ContentBody   string    `gorm:"type:text" json:"content_body"` // AI 生成的剧本正文
	VideoURL      string    `gorm:"size:512" json:"video_url"`     // 生成后的视频 URL
	LikeCount     int       `json:"like_count"`
	CommentCount  int       `json:"comment_count"`
	CreatedAt     time.Time `json:"created_at"`
}

// Comment AIGC 生成内容的评论表
type Comment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ContentID uint      `gorm:"index" json:"content_id"`
	UserID    string    `gorm:"size:64" json:"user_id"`
	Body      string    `gorm:"type:text" json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

// Danmaku 弹幕表
type Danmaku struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	EpisodeID   uint      `gorm:"index:idx_episode_time" json:"episode_id"`
	UserID      string    `gorm:"size:64" json:"user_id"`
	Content     string    `gorm:"size:255" json:"content"`
	TimePointMs int       `gorm:"index:idx_episode_time" json:"time_point_ms"`
	Color       string    `gorm:"size:10;default:'#FFFFFF'" json:"color"`
	Type        int8      `gorm:"default:0" json:"type"` // 0:滚动, 1:顶部, 2:底部
	CreatedAt   time.Time `json:"created_at"`
	Status      int8      `gorm:"default:0" json:"status"` // 0:正常, 1:删除/审核中
}

// ContentLike AIGC 生成内容的点赞记录（防止重复点赞）
type ContentLike struct {
	ID        uint      `gorm:"primaryKey"`
	ContentID uint      `gorm:"uniqueIndex:idx_like" json:"content_id"`
	UserID    string    `gorm:"size:64;uniqueIndex:idx_like" json:"user_id"`
	CreatedAt time.Time
}

// VideoLike 原始视频的点赞记录
type VideoLike struct {
	ID        uint      `gorm:"primaryKey"`
	VideoID   uint      `gorm:"uniqueIndex:idx_vlike" json:"video_id"`
	UserID    string    `gorm:"size:64;uniqueIndex:idx_vlike" json:"user_id"`
	CreatedAt time.Time
}

// VideoComment 原始视频的评论表
type VideoComment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	VideoID   uint      `gorm:"index" json:"video_id"`
	UserID    string    `gorm:"size:64" json:"user_id"`
	Body      string    `gorm:"type:text" json:"body"`
	CreatedAt time.Time `json:"created_at"`
}
