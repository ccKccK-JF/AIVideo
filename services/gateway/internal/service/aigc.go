package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"shortvideo/services/gateway/internal/model"
	"shortvideo/services/gateway/internal/store"
	"shortvideo/pkg/logger"
	"go.uber.org/zap"
)

type AIGCService struct {
	store *store.Store
	llm   *VolcLLM
}

func NewAIGCService(st *store.Store) *AIGCService {
	return &AIGCService{
		store: st,
		llm:   NewVolcLLMFromEnv(),
	}
}

func (s *AIGCService) Generate(userID string, episodeID, branchPointID uint, choice, prompt string) (*model.GeneratedContent, error) {
	ep, err := s.store.GetEpisode(episodeID)
	if err != nil {
		return nil, err
	}
	bp, err := s.store.GetBranchPoint(branchPointID)
	if err != nil {
		return nil, err
	}
	highlights, _ := s.store.ListHighlights(episodeID)
	var hlSummary []string
	for _, h := range highlights {
		hlSummary = append(hlSummary, fmt.Sprintf("[%ds]%s", h.TimePoint, h.Content))
	}
	if choice == "" {
		var opts []string
		_ = json.Unmarshal([]byte(bp.OptionsJSON), &opts)
		if len(opts) > 0 {
			choice = opts[0]
		}
	}

	// 1. 检查是否有预设的分支映射（用户提供�?AI 修改视频�?	var mapping map[string]uint
	if bp.MappingJSON != "" {
		_ = json.Unmarshal([]byte(bp.MappingJSON), &mapping)
	}

	videoURL := "https://commondatastorage.googleapis.com/gtv-videos-bucket/sample/ForBiggerBlazes.mp4"
	if targetEpID, ok := mapping[choice]; ok {
		targetEp, err := s.store.GetEpisode(targetEpID)
		if err == nil {
			videoURL = targetEp.VideoURL
		}
	} else {
		// 2. 如果没有映射，走原来的模拟逻辑�?AIGC 逻辑
		if strings.Contains(choice, "和解") {
			videoURL = "https://commondatastorage.googleapis.com/gtv-videos-bucket/sample/Sintel.mp4"
		} else if strings.Contains(choice, "开�?) {
			videoURL = "https://commondatastorage.googleapis.com/gtv-videos-bucket/sample/TearsOfSteel.mp4"
		}
	}

	body, source := s.buildStory(context.Background(), ep.Title, choice, prompt, hlSummary)
	title := fmt.Sprintf("�?s」�?%s续写", ep.Title, choice)
	if source == "doubao" {
		title = fmt.Sprintf("�?s」�?%s · AI续写", ep.Title, choice)
	}

	g := &model.GeneratedContent{
		UserID:        userID,
		EpisodeID:     episodeID,
		BranchPointID: branchPointID,
		InputPrompt:   prompt,
		InputChoice:   choice,
		Title:         title,
		ContentBody:   body,
		VideoURL:      videoURL,
	}
	if err := s.store.CreateGenerated(g); err != nil {
		return nil, err
	}
	return g, nil
}

// PreGenerateForBranch 为分支点预生成所有可能的视频
func (s *AIGCService) PreGenerateForBranch(episodeID uint, bp *model.BranchPoint) {
	var options []string
	_ = json.Unmarshal([]byte(bp.OptionsJSON), &options)

	go func() {
		var wg sync.WaitGroup
		for _, opt := range options {
			wg.Add(1)
			go func(choice string) {
				defer wg.Done()
				// 1. 调用 AI 生成剧本
				body, _ := s.buildStory(context.Background(), "预生成剧�?, choice, "让剧情充满张�?, nil)
				
				// 2. 模拟长时间视频渲�?(实际可能需要几分钟)
				time.Sleep(15 * time.Second) 
				
				// 3. 模拟生成的视�?URL
				mockVideoURL := fmt.Sprintf("/uploads/ai_gen_%d_%d.mp4", bp.ID, time.Now().Unix())
				
				// 4. 创建分支目标 Episode
				newEp := &model.Episode{
					VideoID:        0,
					Title:          fmt.Sprintf("分支: %s", choice),
					VideoURL:       mockVideoURL,
					PlotSummary:    body,
					AnalysisStatus: "ready",
				}
				s.store.DB.Create(newEp)

				// 5. 更新 BranchPoint �?Mapping
				s.store.DB.Transaction(func(tx *store.Store) error {
					var currentBP model.BranchPoint
					tx.DB.First(&currentBP, bp.ID)
					var mapping map[string]uint
					if currentBP.MappingJSON != "" {
						_ = json.Unmarshal([]byte(currentBP.MappingJSON), &mapping)
					} else {
						mapping = make(map[string]uint)
					}
					mapping[choice] = newEp.ID
					raw, _ := json.Marshal(mapping)
					return tx.DB.Model(&model.BranchPoint{}).Where("id = ?", bp.ID).Update("mapping_json", string(raw)).Error
				})
				
				logger.L().Info("AI branch video pre-generated", zap.Uint("bp_id", bp.ID), zap.String("choice", choice))
			}(opt)
		}
		
		// 等待所有分支生成完�?		wg.Wait()
		
		// 所有分支生成完毕，正式发布到广�?		s.store.SetEpisodeAnalysis(episodeID, "ready", "", 0)
		logger.L().Info("All AI branches ready, video published to square", zap.Uint("episode_id", episodeID))
	}()
}

func (s *AIGCService) buildStory(ctx context.Context, epTitle, choice, prompt string, highlights []string) (body string, source string) {
	hlText := strings.Join(highlights, "�?)
	if hlText == "" {
		hlText = "上一集高潮迭�?
	}
	userLine := strings.TrimSpace(prompt)
	if userLine == "" {
		userLine = "让剧情更反转、更�?
	}

	if s.llm.Enabled() {
		systemPrompt := `你是一位竖屏短剧编剧。根据剧集高光、用户选择的分支和用户 Prompt，写一�?00-400字的续写正文�?要求：节奏快、有反转、适合弹幕互动；不要写分镜编号；直接输出正文，不要 JSON。`
		userPrompt := fmt.Sprintf(`剧名�?s
分支选择�?s
用户要求�?s
本集高光�?s

请写出个性化续写剧情。`, epTitle, choice, userLine, hlText)

		text, err := s.llm.Chat(ctx, systemPrompt, userPrompt)
		if err != nil {
			logger.L().Warn("doubao generate failed, fallback to template", zap.Error(err))
		} else {
			return text + "\n\n（由豆包大模型生成）", "doubao"
		}
	}

	return s.buildStoryTemplate(epTitle, choice, userLine, hlText), "template"
}

func (s *AIGCService) buildStoryTemplate(epTitle, choice, userLine, hlText string) string {
	return fmt.Sprintf(`【个性化续写 · %s�?
你选择了�?s」，并希望：%s

—�?续写正文 —�?
%s之后，主角没有退缩�?s在关键时刻做出决定，全场鸦雀无声�?%s
新的伏笔已经埋下：真正的幕后黑手正在靠近，而主角手中握着的，正是观众在互动高潮时埋下的那张「底牌」�?
（模板续写；配置 VOLC_ARK_API_KEY �?VOLC_ARK_MODEL 后将使用豆包大模型）`,
		epTitle, choice, userLine, hlText, choice, s.extraBeat(choice))
}

func (s *AIGCService) extraBeat(choice string) string {
	switch {
	case strings.Contains(choice, "复仇"):
		return "这一夜，她要以牙还牙�?
	case strings.Contains(choice, "和解"):
		return "误会解开的一刻，弹幕都在刷「磕到了」�?
	default:
		return "开放式结局留给下一集最大的悬念�?
	}
}
