package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"shortvideo/pkg/logger"
	"go.uber.org/zap"
)

// BailianVideoService 阿里百炼视频编辑服务
type BailianVideoService struct {
	APIKey  string
	Model   string
	BaseURL string
	Client  *http.Client
}

func NewBailianVideoService() *BailianVideoService {
	key := strings.TrimSpace(os.Getenv("BAILIAN_API_KEY"))
	model := strings.TrimSpace(os.Getenv("BAILIAN_VIDEO_MODEL"))
	if model == "" {
		model = "wan2.1-video-edit-720p"
	}
	return &BailianVideoService{
		APIKey:  key,
		Model:   model,
		BaseURL: "https://dashscope.aliyuncs.com/api/v1/services/aigc/video-generation/video-synthesis",
		Client:  &http.Client{Timeout: 30 * time.Second},
	}
}

func (s *BailianVideoService) Enabled() bool {
	return s.APIKey != ""
}

type bailianMedia struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

type bailianTaskReq struct {
	Model string `json:"model"`
	Input struct {
		Prompt string         `json:"prompt"`
		Media  []bailianMedia `json:"media"`
	} `json:"input"`
}

type bailianTaskResp struct {
	RequestID string `json:"request_id"`
	Output    struct {
		TaskID     string `json:"task_id"`
		TaskStatus string `json:"task_status"`
	} `json:"output"`
	Message string `json:"message"`
	Code    string `json:"code"`
}

// EditVideo 提交视频编辑任务并轮询结果
func (s *BailianVideoService) EditVideo(ctx context.Context, videoURL, prompt string) (string, error) {
	if !s.Enabled() {
		return "", fmt.Errorf("bailian api key not configured")
	}

	// 1. 提交任务
	taskID, err := s.submitTask(ctx, videoURL, prompt)
	if err != nil {
		return "", err
	}

	logger.L().Info("Bailian video edit task submitted", zap.String("task_id", taskID))

	// 2. 轮询状态
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	timeout := time.After(10 * time.Minute) // 视频生成较慢，延长超时到 10 分钟

	for {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-timeout:
			return "", fmt.Errorf("bailian video edit timeout")
		case <-ticker.C:
			resultURL, status, err := s.checkTask(ctx, taskID)
			if err != nil {
				return "", err
			}
			if status == "SUCCEEDED" {
				return resultURL, nil
			}
			if status == "FAILED" || status == "CANCELED" {
				return "", fmt.Errorf("bailian video edit task %s", status)
			}
			logger.L().Info("Bailian task still processing", zap.String("task_id", taskID), zap.String("status", status))
		}
	}
}

func (s *BailianVideoService) submitTask(ctx context.Context, videoURL, prompt string) (string, error) {
	reqBody := bailianTaskReq{
		Model: s.Model,
	}
	reqBody.Input.Prompt = prompt
	reqBody.Input.Media = []bailianMedia{
		{Type: "video", URL: videoURL},
	}

	raw, _ := json.Marshal(reqBody)
	req, _ := http.NewRequestWithContext(ctx, "POST", s.BaseURL, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.APIKey)
	req.Header.Set("X-DashScope-Async", "enable")

	resp, err := s.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var res bailianTaskResp
	if err := json.Unmarshal(body, &res); err != nil {
		return "", err
	}

	if res.Code != "" && res.Code != "200" {
		return "", fmt.Errorf("bailian api error: %s - %s", res.Code, res.Message)
	}

	return res.Output.TaskID, nil
}

func (s *BailianVideoService) checkTask(ctx context.Context, taskID string) (string, string, error) {
	url := fmt.Sprintf("https://dashscope.aliyuncs.com/api/v1/tasks/%s", taskID)
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	req.Header.Set("Authorization", "Bearer "+s.APIKey)

	resp, err := s.Client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var res struct {
		Output struct {
			TaskStatus string `json:"task_status"`
			VideoURL   string `json:"video_url"`
			Message    string `json:"message"`
		} `json:"output"`
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return "", "", err
	}

	if res.Code != "" && res.Code != "200" {
		return "", "", fmt.Errorf("bailian check error: %s - %s", res.Code, res.Message)
	}

	return res.Output.VideoURL, res.Output.TaskStatus, nil
}
