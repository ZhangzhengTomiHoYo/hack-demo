package ai

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"reversal-card/internal/domain"
)

// GenerateScript 根据 drama 上下文 + 用户选择的 preset 方向，调用 LLM 生成 4 格连环画剧本。
//
// 返回结构与 domain.LLMOutput 对齐，可直接落盘为 precomputed JSON。
func (c *Client) GenerateScript(drama *domain.Drama, preset domain.PresetReversal) (*domain.LLMOutput, error) {
	charactersJSON, _ := json.Marshal(drama.Characters)

	user := ScriptUserTemplate
	user = strings.ReplaceAll(user, "{{plot_summary}}", drama.PlotSummary)
	user = strings.ReplaceAll(user, "{{characters}}", string(charactersJSON))
	user = strings.ReplaceAll(user, "{{conflict_focus}}", drama.ConflictFocus)
	user = strings.ReplaceAll(user, "{{preset_label}}", preset.Label)
	user = strings.ReplaceAll(user, "{{preset_intent}}", preset.Intent)

	req := ChatRequest{
		Model: c.cfg.ModelScript,
		Messages: []Message{
			{Role: "system", Content: ScriptSystemPrompt},
			{Role: "user", Content: user},
		},
		Temperature: 0.85,
		MaxTokens:   2000,
	}

	var resp ChatResponse
	if err := c.doJSON("/chat/completions", req, &resp); err != nil {
		return nil, err
	}
	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("script: 模型返回空响应")
	}

	jsonText := stripCodeFence(resp.Choices[0].Message.Content)
	var out domain.LLMOutput
	if err := json.Unmarshal([]byte(jsonText), &out); err != nil {
		return nil, fmt.Errorf("解析 script JSON 失败: %w; 原文: %s", err, truncate(jsonText, 500))
	}

	// 安全检查：必须 4 个场景
	if len(out.Scenes) != 4 {
		return nil, fmt.Errorf("script: 期望 4 个 scene，实际 %d", len(out.Scenes))
	}
	// 保证 index 字段正确
	for i := range out.Scenes {
		out.Scenes[i].Index = i + 1
	}

	log.Printf("[script] 完成预设「%s」剧本生成，标题=%q，爽度=%d",
		preset.Label, out.ParallelTitle, out.ShuangScore)
	return &out, nil
}
