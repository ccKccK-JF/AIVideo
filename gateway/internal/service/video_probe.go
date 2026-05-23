package service

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

func probeDurationSec(videoPath string) (int, error) {
	cmd := exec.Command("ffprobe",
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "json",
		videoPath,
	)
	out, err := cmd.Output()
	if err != nil {
		return 0, err
	}
	var parsed struct {
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
	}
	if err := json.Unmarshal(out, &parsed); err != nil {
		return 0, err
	}
	sec, err := strconv.ParseFloat(strings.TrimSpace(parsed.Format.Duration), 64)
	if err != nil || sec <= 0 {
		return 0, fmt.Errorf("invalid duration")
	}
	return int(sec + 0.5), nil
}
