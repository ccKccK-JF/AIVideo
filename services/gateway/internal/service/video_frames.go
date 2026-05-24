package service

import (
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// extractFrameJPEGs 使用 FFmpeg 按进度百分比对视频进行抽帧
// 参数：
// - videoPath: 视频文件的本地绝对路径
// - durationSec: 视频总时长（秒）
// - percents: 抽帧的时间点百分比数组（如 [0.1, 0.5] 表示在 10% 和 50% 处抽帧）
// - maxFrames: 最大抽帧数量限制
// 返回：Base64 编码的图片数组（用于大模型视觉输入）
func extractFrameJPEGs(videoPath string, durationSec int, percents []float64, maxFrames int) ([]string, error) {
	if durationSec <= 0 {
		durationSec = 60
	}
	// 如果未指定百分比，默认提取 5 个分布在不同阶段的帧
	if len(percents) == 0 {
		percents = []float64{0.12, 0.35, 0.55, 0.78, 0.92}
	}
	if maxFrames > 0 && len(percents) > maxFrames {
		percents = percents[:maxFrames]
	}
	// 创建临时目录存储抽帧图片，处理完后自动删除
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
		// 执行 FFmpeg 命令：
		// -ss: 指定跳转的时间点
		// -vframes 1: 只截取一帧
		// -q:v 4: 设置图片质量 (1-31, 越小越好)
		// -vf scale=640:-1: 将图片宽度等比例缩小至 640px，减少大模型上传量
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
		// 读取生成的图片并转换为 Base64 字符串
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
