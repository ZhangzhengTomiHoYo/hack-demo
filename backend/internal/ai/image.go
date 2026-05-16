package ai

import (
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

// GenerateImage 生成一张图片，返回原始字节。
//
// 实现细节：
//   - 走标准 OpenAI /v1/images/generations 端点
//   - 优先用 response_format=b64_json，避免下载 URL 多一次往返
//   - 失败时打印有限响应片段便于排错
//
// prompt 已由调用方拼接好风格后缀。
func (c *Client) GenerateImage(prompt string) ([]byte, error) {
	req := ImageRequest{
		Model:          c.cfg.ModelImage,
		Prompt:         prompt,
		N:              1,
		Size:           "1024x1024",
		ResponseFormat: "b64_json",
	}

	var resp ImageResponse
	if err := c.doJSON("/images/generations", req, &resp); err != nil {
		return nil, err
	}
	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("image: 模型返回空 data")
	}

	d := resp.Data[0]
	if d.B64JSON != "" {
		return base64.StdEncoding.DecodeString(d.B64JSON)
	}
	// 兜底：如果代理只返回 URL，再 GET 下载
	if d.URL != "" {
		return downloadURL(d.URL)
	}
	return nil, fmt.Errorf("image: data 中无 b64_json 也无 url")
}

func downloadURL(url string) ([]byte, error) {
	r, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("download %s -> %d", url, r.StatusCode)
	}
	return io.ReadAll(r.Body)
}

// SaveImage 把字节写到 path（自动创建上层目录）。
func SaveImage(path string, data []byte) error {
	if err := os.MkdirAll(dirOf(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return err
	}
	log.Printf("[image] 保存 → %s (%.1f KB)", path, float64(len(data))/1024)
	return nil
}

func dirOf(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' || p[i] == '\\' {
			return p[:i]
		}
	}
	return "."
}
