package service

import (
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// extractFrameJPEGs 按进度百分比抽帧，最多 maxFrames 张
func extractFrameJPEGs(videoPath string, durationSec int, percents []float64, maxFrames int) ([]string, error) {
	if durationSec <= 0 {
		durationSec = 60
	}
	if len(percents) == 0 {
		percents = []float64{0.12, 0.35, 0.55, 0.78, 0.92}
	}
	if maxFrames > 0 && len(percents) > maxFrames {
		percents = percents[:maxFrames]
	}
	tmpDir, err := os.MkdirTemp("", "sv-frames-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	var images []string
	for i, p := range percents {
		if p < 0 {
			p = 0
		}
		if p > 0.98 {
			p = 0.98
		}
		sec := int(float64(durationSec) * p)
		out := filepath.Join(tmpDir, fmt.Sprintf("f%d.jpg", i))
		cmd := exec.Command("ffmpeg",
			"-y", "-ss", fmt.Sprintf("%d", sec),
			"-i", videoPath,
			"-vframes", "1",
			"-q:v", "4",
			"-vf", "scale=640:-1",
			out,
		)
		if err := cmd.Run(); err != nil {
			continue
		}
		raw, err := os.ReadFile(out)
		if err != nil || len(raw) == 0 {
			continue
		}
		images = append(images, base64.StdEncoding.EncodeToString(raw))
	}
	if len(images) == 0 {
		return nil, fmt.Errorf("no frames extracted")
	}
	return images, nil
}
