package api

import "github.com/gin-gonic/gin"

// GetFeed 返回完整信息流。
//
// MVP 不分页，信息流条目数可控（5-10 条），全量返回最简单。
func (rt *Router) GetFeed(c *gin.Context) {
	c.JSON(200, rt.DB.GetFeed())
}
