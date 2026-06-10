package service

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"shortvideo/pkg/logger"
	"shortvideo/services/gateway/internal/model"
	"shortvideo/services/gateway/internal/store"

	"go.uber.org/zap"
)

// VideoAnalyzer 视频分析服务：核心业务逻辑类，负责协调 FFmpeg 抽帧、调用大模型并持久化分析结果
type VideoAnalyzer struct {
	store    *store.Store
	llm      *VolcLLM
	visionLLM *VolcLLM
	aigc     *AIGCService
}

// NewVideoAnalyzer 创建视频分析服务实例
func NewVideoAnalyzer(st *store.Store, aigc *AIGCService) *VideoAnalyzer {
	return &VideoAnalyzer{
		store:     st, 
		llm:       NewVolcLLMFromEnv(), 
		visionLLM: NewVisionLLMFromEnv(),
		aigc:      aigc,
	}
}

// aiHighlightDraft 大模型生成的“高光时刻”中间结构
type aiHighlightDraft struct {
	TimePercent float64 `json:"time_percent"` // 触发时间百分比 (0-100)
	Type        string  `json:"type"`         // 特效类型 (如 surprise, fire)
	Content     string  `json:"content"`      // 互动描述
	Label       string  `json:"label"`        // 按钮显示的文字
	Emoji       string  `json:"emoji"`        // 按钮显示的图标
}

// aiBranchDraft 大模型生成的“剧情分支”中间结构
type aiBranchDraft struct {
	TimePercent float64  `json:"time_percent"` // 分支点时间百分比
	Options     []string `json:"options"`      // 选项列表
	PromptHint  string   `json:"prompt_hint"`  // AIGC 生成提示词引导
}

// aiAnalysisJSON 大模型输出的完整 JSON 协议结构
type aiAnalysisJSON struct {
	Summary     string             `json:"summary"`      // 剧情总结
	Highlights  []aiHighlightDraft `json:"highlights"`   // 高光互动点列表
	BranchPoint aiBranchDraft      `json:"branch_point"` // 剧情分支配置
}

// RunAsync 异步启动视频分析任务，避免阻塞上传接口
func (a *VideoAnalyzer) RunAsync(episodeID uint, title, desc, localPath string) {
	go func() {
		defer func() { recover() }() // 异常恢复，防止协程崩溃导致主进程退出
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		if err := a.Analyze(ctx, episodeID, title, desc, localPath); err != nil {
			logger.L().Error("video analyze failed", zap.Uint("episode_id", episodeID), zap.Error(err))
			_ = a.store.SetEpisodeAnalysis(episodeID, "failed", "", 0)
		}
	}()
}

// Analyze 执行完整的视频分析流程：状态更新 -> 抽帧 -> AI 分析 -> 结果入库
func (a *VideoAnalyzer) Analyze(ctx context.Context, episodeID uint, title, desc, localPath string) error {
	// 1. 更新状态为分析中
	_ = a.store.SetEpisodeAnalysis(episodeID, "processing", "", 0)

	// 2. 获取视频时长（通过 ffprobe）
	duration, err := probeDurationSec(localPath)
	if err != nil {
		logger.L().Warn("ffprobe failed, use default duration", zap.Error(err))
		duration = 90
	}

	// 3. 视频抽帧（提取 5 张关键帧作为大模型视觉输入）
	frames, err := extractFrameJPEGs(localPath, duration, nil, 5)
	var result *aiAnalysisJSON

	// 4. 调用 AI：优先使用多模态视觉理解，失败或未开启则降级为纯文本分析
	if a.visionLLM.Enabled() && err == nil && len(frames) > 0 {
		result, err = a.analyzeWithVision(ctx, title, desc, duration, frames)
	} else if a.llm.Enabled() && err == nil && len(frames) > 0 {
		// 如果没有独立配置视觉模型，尝试用主模型当作视觉模型调用
		result, err = a.analyzeWithVision(ctx, title, desc, duration, frames)
	}

	if result == nil {
		logger.L().Info("vision analysis skipped or failed, fallback to text analysis")
		result, err = a.analyzeWithText(ctx, title, desc, duration)
	}
	if err != nil || result == nil {
		return fmt.Errorf("AI analysis failed and fallback disabled: %v", err)
	}

	// 5. 将分析出的剧情摘要、高光点和分支点持久化到数据库
	if err := a.persistAnalysis(episodeID, duration, result); err != nil {
		_ = a.store.SetEpisodeAnalysis(episodeID, "failed", "", duration)
		return err
	}
	return nil
}

func (a *VideoAnalyzer) analyzeWithVision(ctx context.Context, title, desc string, duration int, frames []string) (*aiAnalysisJSON, error) {
	system := `你是短剧内容分析专家。根据视频抽帧画面和剧情简介，输出严格 JSON（不要 markdown），格式如：{"summary":"剧情简介50字内","highlights":[{"time_percent":25,"type":"like|love|surprise|fire|burst|shock","content":"高光时刻的具体剧情描述","label":"按钮文案","emoji":"😡"}],"branch_point":{"time_percent":90,"options":["选项1","选项2","选项3"],"prompt_hint":"引导用户输入的提示"}}
highlights 必须包含至少 8 到 15 个高光点，密集分布在剧情高潮、反转或打斗处。注意 type 字段会触发不同的播放特效，请务必根据剧情节奏准确选择：
- surprise: 触发 0.5x 慢动作（适合极度震惊、身份揭开、重磅反转）
- love: 触发 0.8x 柔和慢动作（适合深情对视、告白、温情瞬间）
- fire: 触发 1.25x 快进（适合打斗、追逐、情绪爆发、高燃对峙）
- burst: 触发震动特效（适合爆发瞬间）
- shock: 触发恐吓特效（适合恐怖、惊吓）
- like: 普通点赞，无倍速特效。
请根据剧情跌宕起伏选择合适的 type 和 emoji（如 😱、❤️、😡、🔥、🎉、👍、💥）。time_percent 为 0-100 的整数或小数；branch_point 放在集末。`
	user := fmt.Sprintf("短剧标题：%s\n剧情简介：%s\n视频时长：%d 秒。请仔细分析画面节奏、冲突与情绪高点，准确标记高光时间点，并生成贴合剧情的互动按钮文案和 emoji。", title, desc, duration)
	
	llmToUse := a.visionLLM
	if !llmToUse.Enabled() {
		llmToUse = a.llm
	}
	
	text, err := llmToUse.ChatWithImages(ctx, system, user, frames)
	if err != nil {
		return nil, err
	}
	return parseAnalysisJSON(text)
}

func (a *VideoAnalyzer) analyzeWithText(ctx context.Context, title, desc string, duration int) (*aiAnalysisJSON, error) {
	if !a.llm.Enabled() {
		return nil, fmt.Errorf("llm disabled")
	}
	system := `你是短剧编剧。仅输出 JSON，格式：
{"summary":"...","highlights":[{"time_percent":20,"type":"like|love|surprise|fire|burst|shock","content":"...","label":"点赞","emoji":"👍"}],"branch_point":{"time_percent":92,"options":["复仇","和解","反转"],"prompt_hint":"..."}}
要求生成至少 8 到 15 个高光时刻，密集分布在剧情高潮、反转或打斗处。type 对应特效，请根据剧情张力选择：
- surprise: 0.5x 慢动作（震惊、反转）
- love: 0.8x 慢动作（情感瞬间）
- fire: 1.25x 快进（高燃时刻）
- burst: 爆发
- shock: 恐吓
- like: 无特效`
	user := fmt.Sprintf("标题：%s\n剧情简介：%s\n时长：%d 秒。请设计竖屏短剧高光互动点与结尾分支。", title, desc, duration)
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

	// 触发分支视频预生成
	if a.aigc != nil {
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
