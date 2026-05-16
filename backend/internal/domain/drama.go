// Package domain 定义业务实体的结构。
//
// 这些结构同时用于：JSON 反序列化（从磁盘）、HTTP 响应序列化、内存状态。
// 字段名 tag 与前端 TypeScript 类型一一对应，需同步修改。
package domain

// Character 表示剧情中的人物，用于让 LLM 理解人物关系。
type Character struct {
	Name  string `json:"name"`  // 人物名字
	Role  string `json:"role"`  // 角色定位
	Trait string `json:"trait"` // 人物特征
}

// PresetReversal 是 ending_rewrite 类型剧情的"逆转方向"按钮。
type PresetReversal struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Intent string `json:"intent"`
}

// FewShotExample 给 LLM 的少样本黄金示例。
type FewShotExample struct {
	UserInput     string `json:"user_input,omitempty"`
	IdealOutputID string `json:"ideal_output_id,omitempty"`
}

// InlineNode 是 inline_branch 类型剧情的一个交互节点。
//
// 视频播放到 TriggerTime 时暂停 → 弹出选项卡 → 用户选择后
// 播放对应 NodeOption 的 image/video 持续 Duration 秒 → 从 ResumeTime 恢复。
type InlineNode struct {
	ID           string       `json:"id"`            // "node1"/"node2"...
	TriggerTime  float64      `json:"trigger_time"`  // 视频暂停时间（秒）
	ResumeTime   float64      `json:"resume_time"`   // 二创结束后跳到的时间（秒）
	CardTitle    string       `json:"card_title"`    // 卡片主标题
	CardSubtitle string       `json:"card_subtitle"` // 卡片副标题
	SocialProof  string       `json:"social_proof,omitempty"`
	Options      []NodeOption `json:"options"`       // 通常 3 个：A、B、C
}

// NodeOption 是节点的一个选择分支。
//
//   - ID 通常 "A"/"B"/"C"，其中 "C" 是"原视频"路径（duration=0 + 无媒体文件）
//   - ImageFilename / VideoFilename 至少填一个；按前端 mode 渲染
//   - Duration 是二创片段播放时长（秒）
type NodeOption struct {
	ID            string  `json:"id"`
	Label         string  `json:"label"`
	ImageFilename string  `json:"image_filename,omitempty"`
	VideoFilename string  `json:"video_filename,omitempty"`
	Narration     string  `json:"narration,omitempty"`
	Duration      float64 `json:"duration"`
}

// DramaEnding 是 inline_branch 剧情结束后弹出的"殊途同归"文案。
type DramaEnding struct {
	Title string   `json:"title"`
	Lines []string `json:"lines"`
}

// Drama 表示一个剧情数据。
//
// 通过 Type 字段区分两种形态：
//
//   - "ending_rewrite"：传统"3 个逆转方向→4 格连环画"。
//     使用 PresetReversals + 预生成 scenes（在 precomputed/{id}/{mode}/preset_N.json）
//
//   - "inline_branch"：在原视频播放过程中触发多个节点，每个节点让用户选 A/B/C 替换。
//     使用 Nodes + Ending；媒体文件直接命名为 nodeN_a/b.png|mp4 放在
//     precomputed/{id}/{mode}/files/ 下
type Drama struct {
	ID            string      `json:"id"`
	Type          string      `json:"type"` // "ending_rewrite" | "inline_branch"
	Title         string      `json:"title"`
	Genre         string      `json:"genre"`
	EmotionType   string      `json:"emotion_type"`
	TriggerMoment string      `json:"trigger_moment"`
	PlotSummary   string      `json:"plot_summary"`
	Characters    []Character `json:"characters"`
	ConflictFocus string      `json:"conflict_focus"`
	CardCopy      string      `json:"card_copy"`
	ThumbnailHint string      `json:"thumbnail_hint"`

	// ending_rewrite 专用
	PresetReversals []PresetReversal `json:"preset_reversals,omitempty"`
	FewShot         FewShotExample   `json:"fewshot_example,omitempty"`

	// inline_branch 专用
	Nodes  []InlineNode `json:"nodes,omitempty"`
	Ending *DramaEnding `json:"ending,omitempty"`
}
