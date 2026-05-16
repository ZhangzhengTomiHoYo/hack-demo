// Package main 实现「剧本准备」一次性离线工具。
//
// 支持两种模式：
//
//	-mode image （默认）：完整 pipeline
//	  1. ffmpeg 抽 6 帧
//	  2. vision 模型生成 drama.json（含 3 个 preset_reversals）
//	  3. 对每个 preset：script 模型生成 4 格剧本 → image 模型生成 4 张 PNG
//	  4. 落盘到 data/precomputed/{id}/image/
//
//	-mode video：仅生成视频
//	  1. 复用已有 drama.json
//	  2. 对每个 preset：从 image/preset_N.json 复制剧本 → 用 image_prompt + 视频后缀
//	                   调 sora-2 生成 4 个 MP4
//	  3. 落盘到 data/precomputed/{id}/video/
//
// 用法：
//
//	cd backend
//	go run ./cmd/prepare -mode image -video ./video/斗破苍穹.mp4 -id 01-doupo
//	go run ./cmd/prepare -mode video -id 01-doupo                     # 必须先跑过 image 模式
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"reversal-card/internal/ai"
	"reversal-card/internal/domain"
)

func main() {
	mode := flag.String("mode", "image", "生成模式：image | video")
	video := flag.String("video", "", "视频文件路径（image 模式必填）")
	id := flag.String("id", "", "drama ID，作为输出目录名，例如 01-doupo（必填）")
	dataDir := flag.String("data", "../data", "数据根目录")
	frames := flag.Int("frames", 6, "抽取的关键帧数量（仅 image 模式）")
	skipMedia := flag.Bool("skip-media", false, "跳过媒体生成，只跑剧本（image 模式有效）")
	force := flag.Bool("force", false, "强制重跑，覆盖已存在的产物")
	flag.Parse()

	if *id == "" {
		flag.Usage()
		os.Exit(2)
	}
	if *mode != "image" && *mode != "video" {
		log.Fatalf("[fatal] -mode 必须是 image 或 video，got: %s", *mode)
	}
	if *mode == "image" && *video == "" {
		log.Fatal("[fatal] image 模式必须提供 -video")
	}

	if err := ai.LoadDotEnvFrom("."); err != nil {
		log.Fatalf("[fatal] 加载 .env 失败: %v", err)
	}
	cfg := ai.LoadConfigFromEnv()
	if cfg.APIKey == "" {
		log.Fatal("[fatal] OPENAI_API_KEY 未配置，请检查 backend/.env")
	}
	log.Printf("[boot] mode=%s, vision=%s, script=%s, image=%s, video=%s",
		*mode, cfg.ModelVision, cfg.ModelScript, cfg.ModelImage, cfg.ModelVideo)

	client := ai.NewClient(cfg)
	start := time.Now()

	// 加载或生成 drama.json
	dramaPath := filepath.Join(*dataDir, "dramas", *id+".json")
	drama, err := loadOrGenerateDrama(client, dramaPath, *video, *frames, *id, *mode, *force)
	if err != nil {
		log.Fatalf("[fatal] %v", err)
	}
	log.Printf("[ready] drama=%q；%d 个预设逆转", drama.Title, len(drama.PresetReversals))

	preDir := filepath.Join(*dataDir, "precomputed", *id)

	// 按 drama.Type 路由：ending_rewrite 走 preset 流程；inline_branch 走 node/option 流程
	switch *mode {
	case "image":
		if drama.Type == "inline_branch" {
			log.Printf("[image] inline_branch 类型暂不支持自动批量生成图片（已用 prepare.py 手工跑过）")
		} else {
			runImageMode(client, drama, preDir, *force, *skipMedia)
		}
	case "video":
		if drama.Type == "inline_branch" {
			runInlineVideoMode(client, drama, preDir, *dataDir, *force)
		} else {
			runVideoMode(client, drama, preDir, *force)
		}
	}

	log.Printf("[done] 总耗时 %.1fs", time.Since(start).Seconds())
}

// loadOrGenerateDrama 在 image 模式下：drama.json 不存在或 -force 时跑抽帧+vision。
// 在 video 模式下：drama.json 必须已存在（不会主动生成）；force 只影响后续 preset 级
// 重跑，不重跑 vision（避免浪费 token）。
func loadOrGenerateDrama(c *ai.Client, dramaPath, videoFile string, frames int,
	id, mode string, force bool,
) (*domain.Drama, error) {
	// video 模式下 force 不影响 drama，永远复用
	shouldUseCache := !force || mode == "video"
	if d, ok := tryLoadDrama(dramaPath); ok && shouldUseCache {
		log.Printf("[drama] 复用 %s", dramaPath)
		return d, nil
	}
	if mode == "video" {
		return nil, fmt.Errorf("video 模式下 drama.json 不存在：%s（请先跑 -mode image）", dramaPath)
	}

	tmpDir := filepath.Join(os.TempDir(), "reversal-prepare", id)
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return nil, fmt.Errorf("创建临时目录失败: %w", err)
	}
	framePaths, err := ai.ExtractFrames(videoFile, frames, tmpDir)
	if err != nil {
		return nil, fmt.Errorf("抽帧失败: %w", err)
	}
	videoBase := filepath.Base(videoFile)
	drama, err := c.AnalyzeVideo(framePaths, videoBase)
	if err != nil {
		return nil, fmt.Errorf("视觉理解失败: %w", err)
	}
	drama.ID = id
	if err := writeJSON(dramaPath, drama); err != nil {
		return nil, fmt.Errorf("写 drama.json 失败: %w", err)
	}
	return drama, nil
}

// runImageMode 跑图片模式 pipeline。
// 输出：preDir/image/preset_N.json + preDir/image/files/*.png
func runImageMode(c *ai.Client, drama *domain.Drama, preDir string, force, skipMedia bool) {
	imgDir := filepath.Join(preDir, "image")
	filesDir := filepath.Join(imgDir, "files")
	if err := os.MkdirAll(filesDir, 0o755); err != nil {
		log.Fatalf("[fatal] 创建目录失败: %v", err)
	}

	for _, preset := range drama.PresetReversals {
		out := filepath.Join(imgDir, preset.ID+".json")
		script, exists := tryLoadScript(out)

		switch {
		case exists && !force && (skipMedia || allImagesPresent(script)):
			log.Printf("[image:%s] 已完整，跳过（-force 重生成）", preset.ID)
			continue
		case exists && !force:
			log.Printf("[image:%s] 复用剧本，补生成图片", preset.ID)
		default:
			log.Printf("[image:%s] 生成剧本…", preset.ID)
			s, err := c.GenerateScript(drama, preset)
			if err != nil {
				log.Printf("[error] preset=%s 剧本失败: %v", preset.ID, err)
				continue
			}
			script = s
		}

		if !skipMedia {
			generateImagesConcurrent(c, script, preset.ID, drama.ID, filesDir)
		} else {
			log.Printf("[image:%s] 跳过图片生成（--skip-media）", preset.ID)
		}

		if err := writeJSON(out, script); err != nil {
			log.Printf("[error] 写 %s 失败: %v", out, err)
			continue
		}
		log.Printf("[image:%s] 完成 → %s", preset.ID, out)
	}
}

// runVideoMode 跑视频模式 pipeline。
// 必须先有 image 模式产物（提供剧本）。视频模式不重新调 script 模型，复用现有剧本。
// 输出：preDir/video/preset_N.json + preDir/video/files/*.mp4
func runVideoMode(c *ai.Client, drama *domain.Drama, preDir string, force bool) {
	imgDir := filepath.Join(preDir, "image")
	vidDir := filepath.Join(preDir, "video")
	filesDir := filepath.Join(vidDir, "files")
	if err := os.MkdirAll(filesDir, 0o755); err != nil {
		log.Fatalf("[fatal] 创建目录失败: %v", err)
	}

	for _, preset := range drama.PresetReversals {
		out := filepath.Join(vidDir, preset.ID+".json")

		// 先尝试加载已有的 video 模式剧本
		script, exists := tryLoadScript(out)
		if exists && !force && allVideosPresent(script) {
			log.Printf("[video:%s] 已完整，跳过（-force 重生成）", preset.ID)
			continue
		}

		// 已有但 image_url 缺失（旧版本生成的，没保留 fallback）→ 重新从 image 模式拷贝
		needReload := !exists || !allImagesPresent(script)
		if needReload {
			imgScript, ok := tryLoadScript(filepath.Join(imgDir, preset.ID+".json"))
			if !ok {
				log.Printf("[error] preset=%s 缺少 image 模式剧本，跳过", preset.ID)
				continue
			}
			script = copyScriptForVideo(imgScript)
		} else {
			log.Printf("[video:%s] 复用剧本，补生成视频", preset.ID)
		}

		generateVideosConcurrent(c, script, preset.ID, drama.ID, filesDir)

		if err := writeJSON(out, script); err != nil {
			log.Printf("[error] 写 %s 失败: %v", out, err)
			continue
		}
		successCount := countVideosPresent(script)
		log.Printf("[video:%s] 完成 → %s（%d/4 视频成功，缺失格走 image fallback）",
			preset.ID, out, successCount)
	}
}

// copyScriptForVideo 把 image-mode 剧本结构拷贝一份。
// 保留 ImageURL 作为视频生成失败时的 fallback，让前端在 video 模式下若 VideoURL 空，
// 仍可降级显示图片版本，避免演示卡 loading。
// VideoURL 由后续生成步骤填充。
func copyScriptForVideo(s *domain.LLMOutput) *domain.LLMOutput {
	out := *s
	out.Scenes = make([]domain.Scene, len(s.Scenes))
	for i, sc := range s.Scenes {
		out.Scenes[i] = domain.Scene{
			Index:       sc.Index,
			ImagePrompt: sc.ImagePrompt,
			Narration:   sc.Narration,
			ImageURL:    sc.ImageURL, // 保留作 fallback
			// VideoURL 留空，待 sora-2 填
		}
	}
	return &out
}

// generateImagesConcurrent：每 preset 4 张图并发生成。
// 命名约定：files/{presetID}_s{index}.png
// URL：     /api/media/{dramaID}/image/{filename}
func generateImagesConcurrent(c *ai.Client, script *domain.LLMOutput, presetID, dramaID, filesDir string) {
	var wg sync.WaitGroup
	for i := range script.Scenes {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			s := &script.Scenes[idx]
			prompt := s.ImagePrompt + ai.ImagePromptSuffix

			log.Printf("[image:%s_s%d] 生成中…", presetID, s.Index)
			data, err := c.GenerateImage(prompt)
			if err != nil {
				log.Printf("[error] image %s_s%d 失败: %v", presetID, s.Index, err)
				return
			}
			filename := fmt.Sprintf("%s_s%d.png", presetID, s.Index)
			path := filepath.Join(filesDir, filename)
			if err := ai.SaveImage(path, data); err != nil {
				log.Printf("[error] 保存图片失败: %v", err)
				return
			}
			s.ImageURL = fmt.Sprintf("/api/media/%s/image/%s", dramaID, filename)
		}(i)
	}
	wg.Wait()
}

// generateVideosConcurrent：每 preset 4 个视频并发生成。
// 4 路并发，每个内部走 sora-2 异步任务（submit → poll → download）。
//
// 命名约定：files/{presetID}_s{index}.mp4
// URL：     /api/media/{dramaID}/video/{filename}
func generateVideosConcurrent(c *ai.Client, script *domain.LLMOutput, presetID, dramaID, filesDir string) {
	var wg sync.WaitGroup
	for i := range script.Scenes {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			s := &script.Scenes[idx]
			prompt := s.ImagePrompt + ai.VideoPromptSuffix
			filename := fmt.Sprintf("%s_s%d.mp4", presetID, s.Index)
			path := filepath.Join(filesDir, filename)

			log.Printf("[video:%s_s%d] 提交 sora-2 任务…", presetID, s.Index)
			if err := c.GenerateVideo(prompt, path); err != nil {
				log.Printf("[error] video %s_s%d 失败: %v", presetID, s.Index, err)
				return
			}
			s.VideoURL = fmt.Sprintf("/api/media/%s/video/%s", dramaID, filename)
		}(i)
	}
	wg.Wait()
}

// runInlineVideoMode：给 inline_branch 类型剧情的 A/B 选项生成 sora-2 视频。
//
// 流程：
//   1. 遍历 drama.Nodes × Options，跳过 C 选项（原视频）和 Duration<=0 的
//   2. 用 buildInlineVideoPrompt(drama, narration) 构造 prompt
//   3. 并发 4 路调 sora-2 生成（每个 ~80-120s）
//   4. 落盘到 data/precomputed/{id}/video/files/{nodeID}_{optID_lower}.mp4
//   5. 回写 02-xiaju.json：每个生成成功的 option 加上 video_filename
//
// 命名约定保持和 image 模式对称：node1_a.png ↔ node1_a.mp4
func runInlineVideoMode(c *ai.Client, drama *domain.Drama, preDir, dataDir string, force bool) {
	vidDir := filepath.Join(preDir, "video")
	filesDir := filepath.Join(vidDir, "files")
	if err := os.MkdirAll(filesDir, 0o755); err != nil {
		log.Fatalf("[fatal] 创建目录失败: %v", err)
	}

	charContext := buildCharContext(drama.Characters)

	// 收集所有要生成的任务
	type vidTask struct {
		nodeIdx, optIdx int
		nodeID, optID   string
		filename        string
		prompt          string
	}
	var tasks []vidTask
	skipped := 0
	for ni, node := range drama.Nodes {
		for oi, opt := range node.Options {
			if opt.ID == "C" || opt.Duration <= 0 {
				continue
			}
			filename := fmt.Sprintf("%s_%s.mp4", node.ID, strings.ToLower(opt.ID))
			path := filepath.Join(filesDir, filename)
			// 幂等：已存在则只回填字段，不重跑
			if !force {
				if _, err := os.Stat(path); err == nil {
					drama.Nodes[ni].Options[oi].VideoFilename = filename
					skipped++
					continue
				}
			}
			prompt := charContext + "\n\n场景：" + opt.Narration + ai.VideoPromptSuffixLive
			tasks = append(tasks, vidTask{
				nodeIdx: ni, optIdx: oi,
				nodeID: node.ID, optID: opt.ID,
				filename: filename, prompt: prompt,
			})
		}
	}

	log.Printf("[inline-video] %d 个待生成 / %d 个已存在跳过", len(tasks), skipped)

	if len(tasks) > 0 {
		// 限制并发 4 个，避免 sora-2 上游被打满
		sem := make(chan struct{}, 4)
		var wg sync.WaitGroup
		var mu sync.Mutex
		successCount := 0

		for _, t := range tasks {
			wg.Add(1)
			sem <- struct{}{}
			go func(t vidTask) {
				defer wg.Done()
				defer func() { <-sem }()

				path := filepath.Join(filesDir, t.filename)
				log.Printf("[inline-video:%s_%s] 提交 sora-2…", t.nodeID, t.optID)
				if err := c.GenerateVideo(t.prompt, path); err != nil {
					log.Printf("[error] %s_%s 失败: %v", t.nodeID, t.optID, err)
					return
				}
				mu.Lock()
				drama.Nodes[t.nodeIdx].Options[t.optIdx].VideoFilename = t.filename
				successCount++
				mu.Unlock()
				log.Printf("[inline-video:%s_%s] ✓ → %s", t.nodeID, t.optID, t.filename)
			}(t)
		}
		wg.Wait()
		log.Printf("[inline-video] 完成 %d/%d 个新任务", successCount, len(tasks))
	}

	// 回写 drama JSON（加上 video_filename 字段）
	dramaPath := filepath.Join(dataDir, "dramas", drama.ID+".json")
	if err := writeJSON(dramaPath, drama); err != nil {
		log.Printf("[error] 写回 %s 失败: %v", dramaPath, err)
		return
	}
	log.Printf("[inline-video] 已更新 %s 的 video_filename 字段", dramaPath)
}

// buildCharContext 把 drama 人物档案拼成 prompt 顶部的上下文段落。
// 这段会贴到每个视频 prompt 前，保证 8 个视频里人物视觉一致。
func buildCharContext(chars []domain.Character) string {
	var sb strings.Builder
	sb.WriteString("人物（视频中保持视觉一致）：")
	for _, c := range chars {
		sb.WriteString(fmt.Sprintf("\n- %s（%s）：%s", c.Name, c.Role, c.Trait))
	}
	sb.WriteString("\n\n场景背景：民国/现代风格中式豪宅室内大厅，木质雕花装饰，暖黄灯光")
	return sb.String()
}

// ─── 辅助 ───

func tryLoadDrama(path string) (*domain.Drama, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	var d domain.Drama
	if err := json.Unmarshal(data, &d); err != nil {
		return nil, false
	}
	return &d, true
}

func tryLoadScript(path string) (*domain.LLMOutput, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	var s domain.LLMOutput
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, false
	}
	return &s, true
}

func allImagesPresent(s *domain.LLMOutput) bool {
	if s == nil || len(s.Scenes) != 4 {
		return false
	}
	for _, sc := range s.Scenes {
		if sc.ImageURL == "" {
			return false
		}
	}
	return true
}

func allVideosPresent(s *domain.LLMOutput) bool {
	if s == nil || len(s.Scenes) != 4 {
		return false
	}
	for _, sc := range s.Scenes {
		if sc.VideoURL == "" {
			return false
		}
	}
	return true
}

// countVideosPresent 数有多少个 scene 成功生成了 video。
func countVideosPresent(s *domain.LLMOutput) int {
	n := 0
	if s == nil {
		return 0
	}
	for _, sc := range s.Scenes {
		if sc.VideoURL != "" {
			n++
		}
	}
	return n
}

// writeJSON 漂亮地写一个 JSON 文件。
func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
