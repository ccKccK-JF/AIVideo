package service

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"

	"shortvideo/pkg/logger"
	"shortvideo/services/gateway/internal/model"
	"shortvideo/services/gateway/internal/store"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type AIGCService struct {
	store   *store.Store
	llm     *VolcLLM
	bailian *BailianVideoService
}

func NewAIGCService(st *store.Store) *AIGCService {
	return &AIGCService{
		store:   st,
		llm:     NewVolcLLMFromEnv(),
		bailian: NewBailianVideoService(),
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
		hlSummary = append(hlSummary, fmt.Sprintf("[%ds]%s", h.TimePointMs/1000, h.Content))
	}
	if choice == "" {
		var opts []string
		_ = json.Unmarshal([]byte(bp.OptionsJSON), &opts)
		if len(opts) > 0 {
			choice = opts[0]
		}
	}

	// 1. 检查是否有预设的分支映射
	var mapping map[string]uint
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
		// 2. 如果没有映射，走模拟逻辑
		if strings.Contains(choice, "和解") {
			videoURL = "https://commondatastorage.googleapis.com/gtv-videos-bucket/sample/Sintel.mp4"
		} else if strings.Contains(choice, "开放") {
			videoURL = "https://commondatastorage.googleapis.com/gtv-videos-bucket/sample/TearsOfSteel.mp4"
		}
	}

	body, source := s.buildStory(context.Background(), ep.Title, choice, prompt, hlSummary)
	title := fmt.Sprintf("《%s》· %s续写", ep.Title, choice)
	if source == "deepseek" {
		title = fmt.Sprintf("《%s》· %s · AI续写", ep.Title, choice)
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
		CreatedAt:     time.Now(),
	}
	if err := s.store.CreateGenerated(g); err != nil {
		return nil, err
	}
	return g, nil
}

func (s *AIGCService) PreGenerateForBranch(episodeID uint, bp *model.BranchPoint) {
	var options []string
	_ = json.Unmarshal([]byte(bp.OptionsJSON), &options)

	go func() {
		var wg sync.WaitGroup
		for _, opt := range options {
			wg.Add(1)
			go func(choice string) {
				defer wg.Done()
				body, _ := s.buildStory(context.Background(), "预生成剧情", choice, "让剧情充满张力", nil)

				// 优先使用阿里百炼 Wan2.1 进行视频编辑
				videoURL := ""
				if s.bailian.Enabled() {
					ep, err := s.store.GetEpisode(episodeID)
					if err == nil && ep.VideoURL != "" {
						// 构造编辑提示词：根据剧情摘要和用户选择进行视频重塑
						prompt := fmt.Sprintf("根据以下剧情进行视频编辑：用户选择了「%s」，剧情概要为：%s。请保持角色一致性，增强视觉冲击力。", choice, body)

						// 注意：由于百炼 API 是异步且耗时的，这里会阻塞该协程直到完成
						ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
						defer cancel()

						genURL, err := s.bailian.EditVideo(ctx, ep.VideoURL, prompt)
						if err == nil {
							videoURL = genURL
							logger.L().Info("Alibaba Bailian video generated successfully", zap.String("url", videoURL))
						} else {
							logger.L().Error("Bailian video generation failed", zap.Error(err))
						}
					}
				}

				// 如果 AI 生成失败或未配置，则回退到模拟逻辑 (通过 ffmpeg 本地处理视频)
				if videoURL == "" {
					ep, err := s.store.GetEpisode(episodeID)
					if err == nil && ep.LocalPath != "" {
						// 使用 FFmpeg 模拟视频修改：加速、灰度等
						outFile := fmt.Sprintf("uploads/ai_gen_%d_%d.mp4", bp.ID, time.Now().UnixNano())

						// 根据选项内容或 AI 意图决定滤镜效果，让效果更夸张显眼
						filter := ""
						c := choice
						if strings.Contains(c, "冲") || strings.Contains(c, "打") || strings.Contains(c, "公道") || strings.Contains(c, "反击") {
							// 激烈/热血：大幅加速 + 高对比度 + 暖色调
							filter = "[0:v]setpts=0.5*PTS,eq=contrast=1.7:brightness=0.1,colorlevels=rmax=1.0:gmax=0.9:bmax=0.8[v];[0:a]atempo=2.0[a]"
						} else if strings.Contains(c, "安抚") || strings.Contains(c, "盘点") || strings.Contains(c, "思考") || strings.Contains(c, "家") {
							// 冷静/柔和：减速 + 稍微模糊 + 蓝冷色调
							filter = "[0:v]setpts=1.5*PTS,boxblur=1:1,colorlevels=rmax=0.8:gmax=0.9:bmax=1.0[v];[0:a]atempo=0.75[a]"
						} else if strings.Contains(c, "晕倒") || strings.Contains(c, "讹诈") || strings.Contains(c, "坏") {
							// 阴暗/悬疑：变灰 + 极慢 + 边缘阴影
							filter = "[0:v]setpts=2.0*PTS,hue=s=0,vignette=angle=0.5[v];[0:a]atempo=0.5[a]"
						} else {
							// 默认：明显加速 + 锐化
							filter = "[0:v]setpts=0.75*PTS,unsharp=5:5:1.0:5:5:0.0[v];[0:a]atempo=1.33[a]"
						}

						// 使用 ultrafast 提高处理速度，并添加进度日志
						cmd := exec.Command("ffmpeg", "-y", "-i", ep.LocalPath, "-preset", "ultrafast", "-filter_complex", filter, "-map", "[v]", "-map", "[a]", outFile)
						if err := cmd.Run(); err == nil {
							videoURL = "/" + outFile
							logger.L().Info("FFmpeg fallback processing success", zap.String("url", videoURL))
						} else {
							logger.L().Error("FFmpeg fallback failed", zap.Error(err))
						}
					}

					// 如果 FFmpeg 也失败，则用回退占位符
					if videoURL == "" {
						time.Sleep(2 * time.Second)
						videoURL = fmt.Sprintf("/uploads/ai_gen_%d_%d.mp4", bp.ID, time.Now().Unix())
					}
				}

				newEp := &model.Episode{
					VideoID:        0,
					Title:          fmt.Sprintf("分支: %s", choice),
					VideoURL:       videoURL,
					PlotSummary:    body,
					AnalysisStatus: "ready",
				}
				s.store.DB.Create(newEp)

				s.store.DB.Transaction(func(tx *gorm.DB) error {
					var currentBP model.BranchPoint
					if err := tx.First(&currentBP, bp.ID).Error; err != nil {
						return err
					}
					var mapping map[string]uint
					if currentBP.MappingJSON != "" {
						_ = json.Unmarshal([]byte(currentBP.MappingJSON), &mapping)
					} else {
						mapping = make(map[string]uint)
					}
					mapping[choice] = newEp.ID
					raw, _ := json.Marshal(mapping)
					return tx.Model(&model.BranchPoint{}).Where("id = ?", bp.ID).Update("mapping_json", string(raw)).Error
				})

				logger.L().Info("AI branch video pre-generated", zap.Uint("bp_id", bp.ID), zap.String("choice", choice))
			}(opt)
		}

		wg.Wait()
		s.store.SetEpisodeAnalysis(episodeID, "ready", "", 0)
		logger.L().Info("All AI branches ready, video published to square", zap.Uint("episode_id", episodeID))
	}()
}

func (s *AIGCService) buildStory(ctx context.Context, epTitle, choice, prompt string, highlights []string) (body string, source string) {
	hlText := strings.Join(highlights, "；")
	if hlText == "" {
		hlText = "上一集高潮迭起"
	}
	userLine := strings.TrimSpace(prompt)
	if userLine == "" {
		userLine = "让剧情更反转、更爽"
	}

	if s.llm.Enabled() {
		systemPrompt := `你是一位竖屏短剧编剧。根据剧集高光、用户选择的分支和用户 Prompt，写一段 200-400 字的续写正文。要求：节奏快、有反转、适合弹幕互动；不要写分镜编号；直接输出正文，不要 JSON。`
		userPrompt := fmt.Sprintf(`剧名：%s
分支选择：%s
用户要求：%s
本集高光：%s

请写出个性化续写剧情。`, epTitle, choice, userLine, hlText)

		text, err := s.llm.Chat(ctx, systemPrompt, userPrompt)
		if err != nil {
			logger.L().Warn("deepseek generate failed, fallback to template", zap.Error(err))
		} else {
			return text + "\n\n（由 DeepSeek 大模型生成）", "deepseek"
		}
	}

	return s.buildStoryTemplate(epTitle, choice, userLine, hlText), "template"
}

func (s *AIGCService) buildStoryTemplate(epTitle, choice, userLine, hlText string) string {
	return fmt.Sprintf(`【个性化续写 · %s】
你选择了「%s」，并希望：%s

—— 续写正文 ——

%s之后，主角没有退缩。%s在关键时刻做出决定，全场鸦雀无声。%s
新的伏笔已经埋下：真正的幕后黑手正在靠近，而主角手中握着的，正是观众在互动高潮时埋下的那张「底牌」。
（模板续写；配置好 DeepSeek API Key 后将使用 DeepSeek 大模型）`,
		epTitle, choice, userLine, hlText, choice, s.extraBeat(choice))
}

func (s *AIGCService) extraBeat(choice string) string {
	switch {
	case strings.Contains(choice, "复仇"):
		return "这一夜，她要以牙还牙。"
	case strings.Contains(choice, "和解"):
		return "误会解开的一刻，弹幕都在刷「磕到了」。"
	default:
		return "开放式结局留给下一集最大的悬念。"
	}
}
