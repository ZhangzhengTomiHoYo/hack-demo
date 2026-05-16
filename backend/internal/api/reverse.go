package api

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"

	"reversal-card/internal/domain"
)

// CreateReverse 接收前端的逆转请求，创建一个 RunState 并返回 run_id。
//
// 设计选择：拆成 POST + GET 两步，是因为 EventSource（SSE 浏览器客户端）只支持 GET。
// POST 用来携带请求体（drama_id + choice + mode），返回 run_id 作为短期引用，
// 再用 GET /api/stream/{runId} 建立 SSE 连接。
func (rt *Router) CreateReverse(c *gin.Context) {
	var req domain.ReverseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if _, ok := rt.DB.GetDrama(req.DramaID); !ok {
		c.JSON(404, gin.H{"error": "drama not found", "id": req.DramaID})
		return
	}

	mode := req.Mode
	if mode != "image" && mode != "video" {
		mode = "image"
	}

	state := &domain.RunState{
		DramaID:   req.DramaID,
		Choice:    req.Choice,
		Mode:      mode,
		StartTime: time.Now(),
	}
	rt.Runs.Create(state)
	c.JSON(200, gin.H{"run_id": state.RunID, "mode": mode})
}

// StreamReverse 通过 SSE 把生成过程推送给前端。
//
// 事件序列：
//
//	event: llm_chunk    （仅 custom 路径，多次）  → 流式吐字
//	event: llm_done     （一次）                  → 含 parallel_title/scenes/share_hook
//	event: scene_ready  （4 次）                  → 每个场景的图片/视频就绪
//	                                                 payload: {index, url, type: "image"|"video"}
//	event: complete     （一次）                  → 全部就绪，前端关闭连接
//
// MVP 阶段不实时调 LLM/生成模型，直接从 precomputed/{mode}/{presetID}.json 取数据并
// 模拟时间间隔，保证前端的渐进式 reveal 视觉一致。
func (rt *Router) StreamReverse(c *gin.Context) {
	runID := c.Param("runId")
	run, ok := rt.Runs.Get(runID)
	if !ok {
		c.JSON(404, gin.H{"error": "run not found", "run_id": runID})
		return
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	send := func(event string, data any) {
		b, _ := json.Marshal(data)
		fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event, string(b))
		c.Writer.Flush()
	}

	// 用 run.Mode 决定加载哪份预生成数据；preset/custom 都走同一份
	presetKey := run.Choice.Value
	if run.Choice.Type == "custom" {
		// MVP 阶段 custom 路径兜底用 preset_01
		presetKey = "preset_01"
	}

	out, err := rt.DB.LoadPrecomputed(run.DramaID, presetKey, run.Mode)
	if err != nil {
		send("error", gin.H{"message": err.Error()})
		return
	}

	// 模拟节奏：300ms 让前端进入 "改写中" 动画
	time.Sleep(300 * time.Millisecond)

	// 如果是 custom，模拟流式吐标题
	if run.Choice.Type == "custom" {
		for _, r := range out.ParallelTitle {
			send("llm_chunk", gin.H{"text": string(r)})
			time.Sleep(120 * time.Millisecond)
		}
		time.Sleep(400 * time.Millisecond)
	}
	send("llm_done", out)

	// 逐场景推送。视频模式间隔稍长，给视频加载留时间。
	interval := 600 * time.Millisecond
	if run.Mode == "video" {
		interval = 1200 * time.Millisecond
	}

	for _, s := range out.Scenes {
		time.Sleep(interval)

		// 优先匹配请求 mode 的 URL；若该 mode 没有 URL（生成失败留下的空字段），
		// 自动 fallback 到另一个 mode 的 URL，保证前端不会卡 loading。
		var url, mediaType string
		if run.Mode == "video" && s.VideoURL != "" {
			url, mediaType = s.VideoURL, "video"
		} else if s.ImageURL != "" {
			url, mediaType = s.ImageURL, "image"
		} else if s.VideoURL != "" {
			url, mediaType = s.VideoURL, "video"
		}
		if url == "" {
			// 两边都没有，跳过这一格，前端会显示空占位
			continue
		}

		send("scene_ready", gin.H{
			"index": s.Index - 1,
			"url":   url,
			"type":  mediaType,
		})
	}
	send("complete", gin.H{"run_id": runID})
}
