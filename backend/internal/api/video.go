package api

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

// ServeVideo 流式返回视频文件，支持 HTTP Range（浏览器原生 <video> 拖动需要）。
//
// 用 http.ServeFile 是因为它会：
//   - 自动处理 Range 请求（206 Partial Content）
//   - 设置正确的 Content-Type / Content-Length
//   - 支持 If-Modified-Since 等缓存语义
//
// 这是浏览器 video 元素流畅拖动的关键。
func (rt *Router) ServeVideo(c *gin.Context) {
	filename := c.Param("filename")

	// 防御 path traversal：丢掉所有目录成分，只留 basename。
	safe := filepath.Base(filename)
	if safe == "." || safe == "/" || safe == "" {
		c.JSON(400, gin.H{"error": "invalid filename"})
		return
	}

	full := filepath.Join(rt.VideoPath, safe)
	if _, err := os.Stat(full); err != nil {
		c.JSON(404, gin.H{"error": "video not found", "filename": safe})
		return
	}

	http.ServeFile(c.Writer, c.Request, full)
}
