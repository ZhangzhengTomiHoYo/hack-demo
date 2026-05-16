// Package ai 提供对 OpenAI 兼容代理（https://api.openai-next.com）的调用封装。
//
// 这个包同时支持三类调用：
//   - Chat Completions（含多模态：文本 + 图片输入）→ vision.go / script.go
//   - Image Generations（文生图）→ image.go
//
// 所有调用统一通过 Client 走，自带：
//   - 配置自动从 .env 加载
//   - 透明的重试（瞬时网络错误）
//   - 响应错误结构化打印
package ai

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Config 是调用 OpenAI 兼容代理所需的全部参数。
// 默认从环境变量加载，环境变量缺失时使用 fallback。
type Config struct {
	BaseURL      string // 例如 https://api.openai-next.com/v1
	APIKey       string
	ModelVision  string // 看视频帧的模型
	ModelScript  string // 写剧本的模型
	ModelImage   string // 生成图片的模型
	ModelVideo   string // 生成视频的模型（sora-2 等异步任务模型）
	Timeout      time.Duration
}

// LoadConfigFromEnv 加载 .env 并构造 Config。
// 调用前请确保已经把 .env 加载到 os.Environ()（或通过 LoadDotEnv 加载）。
func LoadConfigFromEnv() *Config {
	return &Config{
		BaseURL:     getenv("OPENAI_BASE_URL", "https://api.openai-next.com/v1"),
		APIKey:      os.Getenv("OPENAI_API_KEY"),
		ModelVision: getenv("MODEL_VISION", "gpt-4o"),
		ModelScript: getenv("MODEL_SCRIPT", "claude-sonnet-4-6"),
		ModelImage:  getenv("MODEL_IMAGE", "gpt-image-2"),
		ModelVideo:  getenv("MODEL_VIDEO", "sora-2"),
		Timeout:     180 * time.Second,
	}
}

// LoadDotEnv 把 .env 文件中的 KEY=VALUE 注入 os.Environ。
// 已存在的环境变量优先（不会被 .env 覆盖）。
//
// 不引第三方库；MVP 阶段够用。
func LoadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // .env 不存在不算错
		}
		return err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		eq := strings.Index(line, "=")
		if eq < 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		// 去掉行内 # 注释
		if i := strings.Index(val, " #"); i >= 0 {
			val = strings.TrimSpace(val[:i])
		}
		// 去掉两端引号
		if len(val) >= 2 && (val[0] == '"' || val[0] == '\'') && val[0] == val[len(val)-1] {
			val = val[1 : len(val)-1]
		}
		if os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
	return sc.Err()
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// LoadDotEnvFrom 自动从给定目录开始向上查找 .env 文件并加载。
// 找到第一个就停止。
func LoadDotEnvFrom(startDir string) error {
	dir, _ := filepath.Abs(startDir)
	for i := 0; i < 5; i++ {
		path := filepath.Join(dir, ".env")
		if _, err := os.Stat(path); err == nil {
			return LoadDotEnv(path)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return nil
}

// Client 是统一的 HTTP 客户端，所有 AI 调用走它。
type Client struct {
	cfg  *Config
	http *http.Client
}

func NewClient(cfg *Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// Cfg 暴露配置只读访问。
func (c *Client) Cfg() *Config { return c.cfg }

// doJSON 发送 POST JSON 请求，把响应反序列化到 out。
// 自动加 Authorization header 与 Content-Type。
// 失败时返回带状态码的错误，便于上层判断重试。
func (c *Client) doJSON(path string, body any, out any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, c.cfg.BaseURL+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("http call %s: %w", path, err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return fmt.Errorf("%s -> %d: %s", path, resp.StatusCode, truncate(string(respBody), 500))
	}

	if out != nil {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("unmarshal response (%s): %w; body: %s", path, err, truncate(string(respBody), 300))
		}
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
