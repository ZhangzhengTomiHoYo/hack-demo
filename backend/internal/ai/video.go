package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"
)

// VideoTask 表示 sora-2（或其他异步视频模型）的任务对象。
//
// API 路径约定：
//   - 提交：POST /v1/videos       （multipart/form-data）
//   - 轮询：GET  /v1/videos/{id}
//   - 下载：GET  {URL}（URL 字段值，相对路径，需拼回 host）
type VideoTask struct {
	ID       string  `json:"id"`
	Status   string  `json:"status"`            // queued | in_progress | completed | failed
	Progress int     `json:"progress"`
	URL      string  `json:"url,omitempty"`     // 完成后的内容下载路径，如 /v1/videos/.../content
	Seconds  string  `json:"seconds,omitempty"`
	Size     string  `json:"size,omitempty"`
	Error    *VideoTaskError `json:"error,omitempty"`
}

type VideoTaskError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// SubmitVideo 用 multipart/form-data 提交一个视频生成任务。
//
// 此代理不接受 application/json 提交视频任务，必须 form-data。
// 字段 seconds 必须以字符串形式传（数字会报 unmarshal 错误）。
//
// 默认：seconds="4"，size="720x1280"（竖屏，适合移动端演示）。
func (c *Client) SubmitVideo(prompt, seconds, size string) (*VideoTask, error) {
	if seconds == "" {
		seconds = "4"
	}
	if size == "" {
		size = "720x1280"
	}

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("model", c.cfg.ModelVideo)
	_ = w.WriteField("prompt", prompt)
	_ = w.WriteField("seconds", seconds)
	_ = w.WriteField("size", size)
	if err := w.Close(); err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, c.cfg.BaseURL+"/videos", &buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	req.Header.Set("Content-Type", w.FormDataContentType())

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("submit video request: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("submit video: status %d, body: %s",
			resp.StatusCode, truncate(string(body), 500))
	}

	var t VideoTask
	if err := json.Unmarshal(body, &t); err != nil {
		return nil, fmt.Errorf("parse submit response: %w; body: %s",
			err, truncate(string(body), 300))
	}
	return &t, nil
}

// PollVideo 每 pollInterval 轮询一次，最长等 maxWait。
// 返回时 task.Status 必定是 "completed"，否则返回错误。
func (c *Client) PollVideo(taskID string, maxWait, pollInterval time.Duration) (*VideoTask, error) {
	if pollInterval == 0 {
		pollInterval = 15 * time.Second
	}
	deadline := time.Now().Add(maxWait)

	for {
		req, err := http.NewRequest(http.MethodGet, c.cfg.BaseURL+"/videos/"+taskID, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)

		resp, err := c.http.Do(req)
		if err != nil {
			return nil, fmt.Errorf("poll request: %w", err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode >= 400 {
			return nil, fmt.Errorf("poll: status %d, body: %s",
				resp.StatusCode, truncate(string(body), 300))
		}

		var t VideoTask
		if err := json.Unmarshal(body, &t); err != nil {
			return nil, fmt.Errorf("parse poll: %w; body: %s",
				err, truncate(string(body), 300))
		}

		switch t.Status {
		case "completed":
			return &t, nil
		case "failed":
			msg := "unknown"
			if t.Error != nil {
				msg = t.Error.Message
			}
			return nil, fmt.Errorf("video task failed: %s", msg)
		}

		if time.Now().After(deadline) {
			return nil, fmt.Errorf("video task %s timeout (last status: %s)", taskID, t.Status)
		}
		time.Sleep(pollInterval)
	}
}

// DownloadVideo 把任务的视频内容下载到 outPath。
// task.URL 形如 "/v1/videos/{id}/content"，需要去掉 BaseURL 的 /v1 后缀再拼接。
//
// 关键坑：这个代理的 /v1/videos/{id} 接口 status 字段会先翻 "completed"，
// 但 /v1/videos/{id}/content 端点还要几秒才真正 ready，立刻 GET 会被拒：
//
//	HTTP 400 {"error":"task status is IN_PROGRESS, not completed"}
//
// 对这种"内容未就绪"错误，做指数退避重试。其他错误立即放弃。
func (c *Client) DownloadVideo(task *VideoTask, outPath string) error {
	if task.URL == "" {
		return fmt.Errorf("task has no content url")
	}
	host := strings.TrimSuffix(c.cfg.BaseURL, "/v1")
	full := host + task.URL

	waits := []time.Duration{
		0,
		5 * time.Second,
		10 * time.Second,
		20 * time.Second,
		30 * time.Second,
	}
	var lastErr error
	for i, wait := range waits {
		if wait > 0 {
			log.Printf("[video] content 未就绪，等待 %ds 后重试 (%d/%d)",
				int(wait.Seconds()), i+1, len(waits))
			time.Sleep(wait)
		}
		err := c.downloadVideoOnce(full, outPath)
		if err == nil {
			return nil
		}
		lastErr = err
		// 只在"内容未就绪"时继续重试，其他错误（如 401/403/500）立即放弃
		if !isContentNotReadyError(err) {
			return err
		}
	}
	return fmt.Errorf("download retries exhausted: %w", lastErr)
}

// downloadVideoOnce 是 DownloadVideo 的单次下载实现。
func (c *Client) downloadVideoOnce(fullURL, outPath string) error {
	req, err := http.NewRequest(http.MethodGet, fullURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("download request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("download: status %d, body: %s",
			resp.StatusCode, truncate(string(body), 300))
	}

	if err := os.MkdirAll(dirOf(outPath), 0o755); err != nil {
		return err
	}
	out, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer out.Close()

	n, err := io.Copy(out, resp.Body)
	if err != nil {
		return err
	}
	log.Printf("[video] 下载 → %s (%.1f KB)", outPath, float64(n)/1024)
	return nil
}

// isContentNotReadyError 判断 DownloadVideo 失败是否属于"代理状态先翻完但 content 还没就绪"。
// 看 error 字符串里是否含 IN_PROGRESS 字样（代理上游返回的提示文案）。
func isContentNotReadyError(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return strings.Contains(s, "IN_PROGRESS") ||
		strings.Contains(s, "not completed") ||
		strings.Contains(s, "in_progress")
}

// GenerateVideo 一站式：submit → poll → download。
// 内置一次重试（瞬时失败时再试一次）。
func (c *Client) GenerateVideo(prompt, outPath string) error {
	var lastErr error
	for attempt := 1; attempt <= 2; attempt++ {
		err := c.generateVideoOnce(prompt, outPath)
		if err == nil {
			return nil
		}
		lastErr = err
		log.Printf("[video] 尝试 %d/2 失败: %v", attempt, err)
		if attempt < 2 {
			time.Sleep(5 * time.Second)
		}
	}
	return lastErr
}

func (c *Client) generateVideoOnce(prompt, outPath string) error {
	t, err := c.SubmitVideo(prompt, "", "")
	if err != nil {
		return fmt.Errorf("submit: %w", err)
	}
	log.Printf("[video] 提交成功 task=%s", t.ID)

	t, err = c.PollVideo(t.ID, 10*time.Minute, 12*time.Second)
	if err != nil {
		return fmt.Errorf("poll: %w", err)
	}
	log.Printf("[video] 任务完成 task=%s", t.ID)

	return c.DownloadVideo(t, outPath)
}
