package ai

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"reversal-card/internal/domain"
)

// ExtractFrames 用 ffmpeg 从视频中均匀采样 N 帧 JPEG，输出到 outDir。
//
// 步骤：
//   1. ffprobe 获取视频时长
//   2. 计算每 N 段的中点时间戳
//   3. 用一次 ffmpeg 调用按 select 滤镜抽帧 + 缩放到 512 宽
//
// 返回每帧的本地路径（按时间顺序）。
func ExtractFrames(videoPath string, count int, outDir string) ([]string, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}

	duration, err := probeDuration(videoPath)
	if err != nil {
		return nil, fmt.Errorf("ffprobe 获取视频时长失败: %w", err)
	}
	if duration <= 0 {
		return nil, fmt.Errorf("视频时长无效: %v", duration)
	}
	log.Printf("[vision] 视频时长 %.1fs，将抽取 %d 帧", duration, count)

	// 均匀采样：跳过首尾各 5% 避免片头/片尾黑屏
	margin := duration * 0.05
	step := (duration - 2*margin) / float64(count-1)
	if count == 1 {
		step = 0
	}

	pattern := filepath.Join(outDir, "frame_%02d.jpg")
	args := []string{"-y"} // 覆盖已有
	for i := 0; i < count; i++ {
		ts := margin + float64(i)*step
		args = append(args, "-ss", strconv.FormatFloat(ts, 'f', 2, 64), "-i", videoPath)
	}
	// 多输入 + filter_complex 拼接缩放
	var filter strings.Builder
	for i := 0; i < count; i++ {
		fmt.Fprintf(&filter, "[%d:v]scale=512:-1[v%d];", i, i)
	}
	args = append(args, "-filter_complex", strings.TrimSuffix(filter.String(), ";"))
	for i := 0; i < count; i++ {
		args = append(args,
			"-map", fmt.Sprintf("[v%d]", i),
			"-frames:v", "1",
			"-q:v", "3",
			filepath.Join(outDir, fmt.Sprintf("frame_%02d.jpg", i+1)),
		)
	}
	_ = pattern // 留作命名约定提示

	cmd := exec.Command("ffmpeg", args...)
	stderr, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("ffmpeg 抽帧失败: %w; 输出: %s", err, truncate(string(stderr), 500))
	}

	// 收集生成的帧路径
	var paths []string
	for i := 1; i <= count; i++ {
		p := filepath.Join(outDir, fmt.Sprintf("frame_%02d.jpg", i))
		if _, err := os.Stat(p); err != nil {
			return nil, fmt.Errorf("帧文件未生成: %s", p)
		}
		paths = append(paths, p)
	}
	log.Printf("[vision] 抽帧完成，共 %d 张 → %s", len(paths), outDir)
	return paths, nil
}

// probeDuration 用 ffprobe 拿到视频的秒数（浮点）。
func probeDuration(videoPath string) (float64, error) {
	cmd := exec.Command("ffprobe",
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1",
		videoPath,
	)
	out, err := cmd.Output()
	if err != nil {
		return 0, err
	}
	return strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
}

// AnalyzeVideo 把抽出来的帧送给 vision 模型，返回结构化的 Drama 数据。
//
// 注意：返回的 Drama.ID 由调用方设置，本函数不负责。
func (c *Client) AnalyzeVideo(framePaths []string, videoFilename string) (*domain.Drama, error) {
	// 1. 把帧编码为 data URL
	parts := []ContentPart{
		{Type: "text", Text: strings.ReplaceAll(VisionUserTemplate, "{{filename}}", videoFilename)},
	}
	for _, p := range framePaths {
		dataURL, err := encodeImageAsDataURL(p)
		if err != nil {
			return nil, fmt.Errorf("编码帧失败 %s: %w", p, err)
		}
		parts = append(parts, ContentPart{
			Type:     "image_url",
			ImageURL: &ImageURL{URL: dataURL},
		})
	}

	// 2. 构造请求
	req := ChatRequest{
		Model: c.cfg.ModelVision,
		Messages: []Message{
			{Role: "system", Content: VisionSystemPrompt},
			{Role: "user", Content: parts},
		},
		Temperature: 0.7,
		MaxTokens:   2000,
	}

	var resp ChatResponse
	if err := c.doJSON("/chat/completions", req, &resp); err != nil {
		return nil, err
	}
	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("vision: 模型返回空响应")
	}

	// 3. 解析 JSON 内容
	jsonText := stripCodeFence(resp.Choices[0].Message.Content)
	var drama domain.Drama
	if err := json.Unmarshal([]byte(jsonText), &drama); err != nil {
		return nil, fmt.Errorf("解析 vision JSON 失败: %w; 原文: %s", err, truncate(jsonText, 500))
	}
	log.Printf("[vision] 模型返回剧情 title=%q, %d 个预设逆转", drama.Title, len(drama.PresetReversals))
	return &drama, nil
}

// encodeImageAsDataURL 读取图片文件并编码为 data:image/jpeg;base64,... 形式。
func encodeImageAsDataURL(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	mime := "image/jpeg"
	if strings.HasSuffix(strings.ToLower(path), ".png") {
		mime = "image/png"
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(raw), nil
}

// stripCodeFence 删除 LLM 可能输出的 ```json ... ``` 包裹。
func stripCodeFence(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		// 去掉首行 ``` 或 ```json
		if i := strings.Index(s, "\n"); i >= 0 {
			s = s[i+1:]
		}
		// 去掉尾部 ```
		s = strings.TrimSuffix(strings.TrimSpace(s), "```")
	}
	return strings.TrimSpace(s)
}
