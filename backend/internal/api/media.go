package api

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

// ServeMedia 提供预生成媒体（图片 PNG / 视频 MP4）的 HTTP 访问。
//
// 路径：GET /api/media/:dramaId/:mode/:filename
// 实际文件位置：{dataPath}/precomputed/{dramaId}/{mode}/files/{filename}
//
// mode 限定为 "image" 或 "video"，防止任意目录访问。
// 用 http.ServeFile 是为了自动支持 HTTP Range（视频拖动）和正确的 Content-Type。
func (rt *Router) ServeMedia(c *gin.Context) {
	dramaID := filepath.Base(c.Param("dramaId"))
	mode := c.Param("mode")
	filename := filepath.Base(c.Param("filename"))

	if mode != "image" && mode != "video" {
		c.JSON(400, gin.H{"error": "invalid mode (must be 'image' or 'video')", "mode": mode})
		return
	}

	path := filepath.Join(rt.DataPath, "precomputed", dramaID, mode, "files", filename)
	if _, err := os.Stat(path); err != nil {
		c.JSON(404, gin.H{"error": "media not found", "path": filename})
		return
	}
	http.ServeFile(c.Writer, c.Request, path)
}
