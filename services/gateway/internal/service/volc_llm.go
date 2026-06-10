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
)

// 火山方舟 OpenAI 兼容接口：https://ark.cn-beijing.volces.com/api/v3
// 文档：https://www.volcengine.com/docs/82379/1399008

type VolcLLM struct {
	APIKey  string
	Model   string // 推理接入点 ID，如 ep-xxxxxxxx
	BaseURL string
	Client  *http.Client
}

// NewVolcLLMFromEnv 从环境变量初始化大模型配置
func NewVolcLLMFromEnv() *VolcLLM {
	key := strings.TrimSpace(os.Getenv("VOLC_ARK_API_KEY"))
	model := strings.TrimSpace(os.Getenv("VOLC_ARK_MODEL"))
	base := strings.TrimSpace(os.Getenv("VOLC_ARK_BASE_URL"))

	// 降级检查：如果没配置火山专有的，尝试检查标准的 OPENAI 环境变量
	if key == "" {
		key = strings.TrimSpace(os.Getenv("OPENAI_API_KEY"))
	}
	if model == "" {
		model = strings.TrimSpace(os.Getenv("OPENAI_MODEL"))
		if model == "" {
			model = "gpt-4o-mini" // 默认降级模型
		}
	}
	if base == "" {
		base = strings.TrimSpace(os.Getenv("OPENAI_BASE_URL"))
		if base == "" {
			// 默认使用火山引擎北京接入点
			base = "https://ark.cn-beijing.volces.com/api/v3"
		}
	}

	if base == "" {
		base = "https://ark.cn-beijing.volces.com/api/v3"
	}
	base = strings.TrimRight(base, "/")
	return &VolcLLM{
		APIKey:  key,
		Model:   model,
		BaseURL: base,
		Client:  &http.Client{Timeout: 90 * time.Second}, // 设置 90 秒超时，因为视觉分析较慢
	}
}

// NewVisionLLMFromEnv 从环境变量初始化专门的视觉大模型配置
func NewVisionLLMFromEnv() *VolcLLM {
	key := strings.TrimSpace(os.Getenv("VISION_API_KEY"))
	model := strings.TrimSpace(os.Getenv("VISION_MODEL"))
	base := strings.TrimSpace(os.Getenv("VISION_BASE_URL"))

	if key == "" {
		return &VolcLLM{} // 未配置视觉模型
	}

	if base == "" {
		// 默认使用阿里百炼的 OpenAI 兼容接口
		base = "https://dashscope.aliyuncs.com/compatible-mode/v1"
	}
	if model == "" {
		model = "qwen-vl-max"
	}
	
	base = strings.TrimRight(base, "/")
	return &VolcLLM{
		APIKey:  key,
		Model:   model,
		BaseURL: base,
		Client:  &http.Client{Timeout: 90 * time.Second},
	}
}
func (v *VolcLLM) Enabled() bool {
	return v.APIKey != ""
}

type chatMessage struct {
	Role    string      `json:"role"`
	Content interface{} `json:"content"`
}

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	Temperature float64       `json:"temperature,omitempty"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content interface{} `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Code    string `json:"code"`
	} `json:"error"`
}

// VisionModel 获取视觉模型 ID，优先使用专用的 VOLC_ARK_VISION_MODEL
func (v *VolcLLM) VisionModel() string {
	if m := strings.TrimSpace(os.Getenv("VOLC_ARK_VISION_MODEL")); m != "" {
		return m
	}
	return v.Model
}

// Chat 纯文本对话接口
func (v *VolcLLM) Chat(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	if !v.Enabled() {
		return "", fmt.Errorf("volc ark not configured: set VOLC_ARK_API_KEY and VOLC_ARK_MODEL")
	}
	reqBody := chatRequest{
		Model: v.Model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Temperature: 0.85,
		MaxTokens:   1200,
	}
	return v.doRequest(ctx, reqBody)
}

// ChatWithImages 多模态对话接口（支持传图片 Base64 进行视觉分析）
func (v *VolcLLM) ChatWithImages(ctx context.Context, systemPrompt, userText string, imagesBase64 []string) (string, error) {
	if !v.Enabled() {
		return "", fmt.Errorf("volc ark not configured")
	}
	model := v.VisionModel()
	if model == "" {
		return "", fmt.Errorf("vision model not configured")
	}
	userParts := []map[string]interface{}{
		{"type": "text", "text": userText},
	}
	for _, img := range imagesBase64 {
		userParts = append(userParts, map[string]interface{}{
			"type": "image_url",
			"image_url": map[string]string{
				"url": "data:image/jpeg;base64," + img,
			},
		})
	}
	reqBody := chatRequest{
		Model: model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userParts},
		},
		Temperature: 0.4,
		MaxTokens:   2000,
	}
	return v.doRequest(ctx, reqBody)
}

// doRequest 执行 HTTP 请求并处理响应
func (v *VolcLLM) doRequest(ctx context.Context, reqBody chatRequest) (string, error) {
	raw, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}
	url := v.BaseURL + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+v.APIKey)

	resp, err := v.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ark api http %d: %s", resp.StatusCode, string(body))
	}
	var out chatResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return "", err
	}
	if out.Error != nil && out.Error.Message != "" {
		return "", fmt.Errorf("ark api error: %s", out.Error.Message)
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("ark api empty response")
	}
	content := out.Choices[0].Message.Content
	if s, ok := content.(string); ok {
		return strings.TrimSpace(s), nil
	}
	return strings.TrimSpace(fmt.Sprintf("%v", content)), nil
}
