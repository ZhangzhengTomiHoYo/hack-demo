package domain

import "time"

// Choice 表示用户选择的逆转方向。
//   - Type == "preset" 时，Value 是 preset_id（如 "preset_01"）
//   - Type == "custom" 时，Value 是用户自由输入的一句话
type Choice struct {
	Type  string `json:"type"  binding:"required,oneof=preset custom"`
	Value string `json:"value" binding:"required"`
}

// Scene 是连环画 4 格中的一格。
//
// ImageURL 和 VideoURL 二选一被填充：
//   - 图片模式：ImageURL 指向 PNG，VideoURL 为空
//   - 视频模式：VideoURL 指向 MP4，ImageURL 为空（或保留作 poster）
type Scene struct {
	Index       int    `json:"index"`             // 1-4
	ImagePrompt string `json:"image_prompt"`      // 给图片/视频生成模型的提示
	Narration   string `json:"narration"`         // 旁白文案
	ImageURL    string `json:"image_url,omitempty"`
	VideoURL    string `json:"video_url,omitempty"`
}

// LLMOutput 是 LLM 生成或预生成的结构化输出。
// 同时也是预生成 JSON 文件的 schema。
type LLMOutput struct {
	ParallelTitle string  `json:"parallel_title"` // 平行宇宙标题，<=8 字
	Scenes        []Scene `json:"scenes"`         // 长度固定 4
	ShareHook     string  `json:"share_hook"`     // 分享引导文案
	ShuangScore   int     `json:"shuang_score"`   // AI 自评爽度 1-10，<8 自动重试
}

// RunState 是一次逆转生成的运行时状态。
// MVP 阶段只在内存中保存，进程重启即清空（足够 Demo）。
type RunState struct {
	RunID     string     `json:"run_id"`
	DramaID   string     `json:"drama_id"`
	Choice    Choice     `json:"choice"`
	Mode      string     `json:"mode"`         // "image" 或 "video"，决定走哪个预生成子目录
	Output    *LLMOutput `json:"output,omitempty"`
	StartTime time.Time  `json:"start_time"`
}

// ReverseRequest 是 POST /api/reverse 的请求体。
type ReverseRequest struct {
	DramaID string `json:"drama_id" binding:"required"`
	Choice  Choice `json:"choice"   binding:"required"`
	Mode    string `json:"mode,omitempty"` // "image" | "video"，默认 "image"
}
