package service

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"shortvideo/services/gateway/internal/model"
	"shortvideo/services/gateway/internal/store"
	"shortvideo/pkg/logger"
	"go.uber.org/zap"
)

type VideoAnalyzer struct {
	store *store.Store
	llm   *VolcLLM
	aigc  *AIGCService
}

func NewVideoAnalyzer(st *store.Store, aigc *AIGCService) *VideoAnalyzer {
	return &VideoAnalyzer{store: st, llm: NewVolcLLMFromEnv(), aigc: aigc}
}

type aiHighlightDraft struct {
	TimePercent float64 `json:"time_percent"`
	Type        string  `json:"type"`
	Content     string  `json:"content"`
	Label       string  `json:"label"`
	Emoji       string  `json:"emoji"`
}

type aiBranchDraft struct {
	TimePercent float64  `json:"time_percent"`
	Options     []string `json:"options"`
	PromptHint  string   `json:"prompt_hint"`
}

type aiAnalysisJSON struct {
	Summary     string             `json:"summary"`
	Highlights  []aiHighlightDraft `json:"highlights"`
	BranchPoint aiBranchDraft      `json:"branch_point"`
}

func (a *VideoAnalyzer) RunAsync(episodeID uint, title, localPath string) {
	go func() {
		defer func() { recover() }()
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		if err := a.Analyze(ctx, episodeID, title, localPath); err != nil {
			logger.L().Error("video analyze failed", zap.Uint("episode_id", episodeID), zap.Error(err))
			_ = a.store.SetEpisodeAnalysis(episodeID, "failed", "", 0)
		}
	}()
}

func (a *VideoAnalyzer) Analyze(ctx context.Context, episodeID uint, title, localPath string) error {
	_ = a.store.SetEpisodeAnalysis(episodeID, "processing", "", 0)

	duration, err := probeDurationSec(localPath)
	if err != nil {
		logger.L().Warn("ffprobe failed, use default duration", zap.Error(err))
		duration = 90
	}

	frames, err := extractFrameJPEGs(localPath, duration, nil, 5)
	var result *aiAnalysisJSON

	if a.llm.Enabled() && err == nil && len(frames) > 0 {
		result, err = a.analyzeWithVision(ctx, title, duration, frames)
	}
	if result == nil {
		result, err = a.analyzeWithText(ctx, title, duration)
	}
	if err != nil || result == nil {
		result = defaultAnalysis(title, duration)
	}

	if err := a.persistAnalysis(episodeID, duration, result); err != nil {
		_ = a.store.SetEpisodeAnalysis(episodeID, "failed", "", duration)
		return err
	}
	return nil
}

func (a *VideoAnalyzer) analyzeWithVision(ctx context.Context, title string, duration int, frames []string) (*aiAnalysisJSON, error) {
	system := `你是短剧内容分析专家。根据视频抽帧画面，输出严格 JSON（不�?markdown），格式�?{"summary":"剧情简�?0字内","highlights":[{"time_percent":25,"type":"like|love|surprise|fire","content":"高光时刻的具体剧情描�?,"label":"按钮文案","emoji":"😡"}],"branch_point":{"time_percent":90,"options":["选项1","选项2","选项3"],"prompt_hint":"引导用户输入的提�?}}
highlights 3-5 个。注�?type 字段会触发不同的播放特效�?- surprise: 触发 0.5x 慢动作（适合震惊、反转）
- love: 触发 0.8x 柔和慢动作（适合情感、浪漫）
- fire: 触发 1.25x 快进（适合打斗、紧张、高燃）
- like: 普通点赞，无倍速特效�?请根据剧情跌宕起伏选择合适的 type �?emoji（如 😱、❤️、😡、🔥、🎉、👍）。time_percent �?0-100 的整数或小数；branch_point 放在集末。`
	user := fmt.Sprintf("短剧标题�?s\n视频时长�?%d 秒。请仔细分析画面节奏、冲突与情绪高点，准确标记高光时间点，并生成贴合剧情的互动按钮文案和 emoji�?, title, duration)
	text, err := a.llm.ChatWithImages(ctx, system, user, frames)
	if err != nil {
		return nil, err
	}
	return parseAnalysisJSON(text)
}

func (a *VideoAnalyzer) analyzeWithText(ctx context.Context, title string, duration int) (*aiAnalysisJSON, error) {
	if !a.llm.Enabled() {
		return nil, fmt.Errorf("llm disabled")
	}
	system := `你是短剧编剧。仅输出 JSON，格式：
{"summary":"...","highlights":[{"time_percent":20,"type":"like|love|surprise|fire","content":"...","label":"点赞","emoji":"👍"}],"branch_point":{"time_percent":92,"options":["复仇","和解","反转"],"prompt_hint":"..."}}
要求生成 3-5 个高光时刻。type 对应特效：surprise(0.5x慢放), love(0.8x慢放), fire(1.25x快进), like(无特�?。`
	user := fmt.Sprintf("标题�?s，时�?%d 秒。请设计竖屏短剧高光互动点与结尾分支�?, title, duration)
	text, err := a.llm.Chat(ctx, system, user)
	if err != nil {
		return nil, err
	}
	return parseAnalysisJSON(text)
}

func parseAnalysisJSON(raw string) (*aiAnalysisJSON, error) {
	raw = strings.TrimSpace(raw)
	re := regexp.MustCompile("(?s)```(?:json)?\\s*(.*?)```")
	if m := re.FindStringSubmatch(raw); len(m) > 1 {
		raw = strings.TrimSpace(m[1])
	}
	var out aiAnalysisJSON
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func defaultAnalysis(title string, duration int) *aiAnalysisJSON {
	return &aiAnalysisJSON{
		Summary: fmt.Sprintf("�?s》讲述一段充满反转的竖屏短剧，时长约 %d 秒�?, title, duration),
		Highlights: []aiHighlightDraft{
			{TimePercent: 20, Type: "fire", Content: "冲突爆发，主角面临抉�?, Label: "高燃", Emoji: "🔥"},
			{TimePercent: 50, Type: "love", Content: "情感升温，关系出现转�?, Label: "爱心", Emoji: "❤️"},
			{TimePercent: 75, Type: "surprise", Content: "身份反转，全场震�?, Label: "震惊", Emoji: "😱"},
		},
		BranchPoint: aiBranchDraft{
			TimePercent: 92,
			Options:     []string{"复仇路线", "和解路线", "开放式结局"},
			PromptHint:  "描述你希望下一集如何发展�?,
		},
	}
}

func (a *VideoAnalyzer) persistAnalysis(episodeID uint, duration int, r *aiAnalysisJSON) error {
	ep, err := a.store.GetEpisode(episodeID)
	if err != nil {
		return err
	}
	_ = a.store.DeleteHighlightsByEpisode(episodeID)
	_ = a.store.DeleteBranchPointsByEpisode(episodeID)

	for i, h := range r.Highlights {
		ms := percentToMs(h.TimePercent, duration)
		tp := h.Type
		if tp == "" {
			tp = "like"
		}
		emoji := h.Emoji
		if emoji == "" {
			emoji = "👍"
		}
		comp, _ := json.Marshal(map[string]string{"label": h.Label, "effect": effectForType(tp), "emoji": emoji})
		_ = a.store.CreateHighlight(&model.Highlight{
			EpisodeID:     episodeID,
			TimePointMs:   ms,
			Type:          tp,
			Content:       h.Content,
			ComponentJSON: string(comp),
			SortOrder:     i,
		})
	}
	opts, _ := json.Marshal(r.BranchPoint.Options)
	bpMs := percentToMs(r.BranchPoint.TimePercent, duration)
	if bpMs < duration*1000-5000 {
		bpMs = duration*1000 - 3000
	}
	if bpMs < 0 {
		bpMs = duration * 500
	}
	bp := &model.BranchPoint{
		EpisodeID:   episodeID,
		TriggerType: "end_of_episode",
		TimePointMs: bpMs,
		OptionsJSON: string(opts),
		PromptHint:  r.BranchPoint.PromptHint,
	}
	_ = a.store.CreateBranchPoint(bp)

	// 触发分支视频预生�?	if a.aigc != nil {
		a.aigc.PreGenerateForBranch(episodeID, bp)
		_ = a.store.UpdateVideoDesc(ep.VideoID, r.Summary)
		// 如果有分支，进入 aigc_processing 状态，等待生成完成
		return a.store.SetEpisodeAnalysis(episodeID, "aigc_processing", r.Summary, duration)
	}

	_ = a.store.UpdateVideoDesc(ep.VideoID, r.Summary)
	return a.store.SetEpisodeAnalysis(episodeID, "ready", r.Summary, duration)
}

func percentToMs(p float64, durationSec int) int {
	if p <= 1 && p > 0 {
		p = p * 100
	}
	if p > 100 {
		p = 100
	}
	ms := int(float64(durationSec) * 1000 * (p / 100.0))
	if ms < 1000 {
		ms = 1000
	}
	return ms
}

func effectForType(t string) string {
	switch t {
	case "love":
		return "hearts"
	case "surprise":
		return "shake"
	default:
		return "burst"
	}
}
