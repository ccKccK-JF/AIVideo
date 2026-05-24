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

// 鐏北鏂硅垷 OpenAI 鍏煎鎺ュ彛锛歨ttps://ark.cn-beijing.volces.com/api/v3
// 鏂囨。锛歨ttps://www.volcengine.com/docs/82379/1399008

type VolcLLM struct {
	APIKey  string
	Model   string // 鎺ㄧ悊鎺ュ叆鐐?ID锛屽 ep-xxxxxxxx
	BaseURL string
	Client  *http.Client
}

func NewVolcLLMFromEnv() *VolcLLM {
	key := strings.TrimSpace(os.Getenv("VOLC_ARK_API_KEY"))
	model := strings.TrimSpace(os.Getenv("VOLC_ARK_MODEL"))
	base := strings.TrimSpace(os.Getenv("VOLC_ARK_BASE_URL"))

	// Fallback to standard OpenAI env vars
	if key == "" {
		key = strings.TrimSpace(os.Getenv("OPENAI_API_KEY"))
	}
	if model == "" {
		model = strings.TrimSpace(os.Getenv("OPENAI_MODEL"))
		if model == "" {
			model = "gpt-4o-mini" // default fallback model
		}
	}
	if base == "" {
		base = strings.TrimSpace(os.Getenv("OPENAI_BASE_URL"))
		if base == "" {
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
	if len(out.Choices) == 0 || out.Choices[0].Message.Content == "" {
		return "", fmt.Errorf("ark api empty response")
	}
	content := out.Choices[0].Message.Content
	if s, ok := content.(string); ok {
		return strings.TrimSpace(s), nil
	}
	return strings.TrimSpace(fmt.Sprintf("%v", content)), nil
}

// VisionModel 浼樺厛 VOLC_ARK_VISION_MODEL锛屽惁鍒欏鐢?VOLC_ARK_MODEL锛堥渶涓烘敮鎸佽瘑鍥剧殑鎺ュ叆鐐癸級
func (v *VolcLLM) VisionModel() string {
	if m := strings.TrimSpace(os.Getenv("VOLC_ARK_VISION_MODEL")); m != "" {
		return m
	}
	return v.Model
}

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
		return "", fmt.Errorf("ark vision http %d: %s", resp.StatusCode, string(body))
	}
	var out chatResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return "", err
	}
	if out.Error != nil && out.Error.Message != "" {
		return "", fmt.Errorf("ark vision error: %s", out.Error.Message)
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("ark vision empty response")
	}
	c := out.Choices[0].Message.Content
	if s, ok := c.(string); ok {
		return strings.TrimSpace(s), nil
	}
	return strings.TrimSpace(fmt.Sprintf("%v", c)), nil
}
