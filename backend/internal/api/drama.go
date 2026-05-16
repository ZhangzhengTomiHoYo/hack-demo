package api

import "github.com/gin-gonic/gin"

// GetDrama 按 ID 返回剧情详情，供前端"逆转界面"渲染使用。
func (rt *Router) GetDrama(c *gin.Context) {
	id := c.Param("id")
	drama, ok := rt.DB.GetDrama(id)
	if !ok {
		c.JSON(404, gin.H{"error": "drama not found", "id": id})
		return
	}
	c.JSON(200, drama)
}
