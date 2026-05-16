// Package api 负责 HTTP 路由与请求处理。
package api

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"reversal-card/internal/store"
)

// Router 把所有 handler 需要的依赖打包成结构体，避免散落的 package level 变量。
type Router struct {
	DB        *store.DataStore
	Runs      *store.RunStore
	VideoPath string
	DataPath  string // 用于 ServeImage 定位 precomputed 目录
}

// NewRouter 构造 Gin 引擎并注册所有路由。
//
// 开发期 CORS 全开，便于前端 vite dev server 直连后端调试。
// 实际部署时（vite 代理后），CORS 也用不到。
func NewRouter(db *store.DataStore, runs *store.RunStore, videoPath, dataPath string) *gin.Engine {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowAllOrigins: true,
		AllowMethods:    []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:    []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:   []string{"Content-Length"},
		MaxAge:          12 * time.Hour,
	}))

	rt := &Router{DB: db, Runs: runs, VideoPath: videoPath, DataPath: dataPath}

	api := r.Group("/api")
	{
		api.GET("/feed", rt.GetFeed)
		api.GET("/dramas/:id", rt.GetDrama)
		api.GET("/video/:filename", rt.ServeVideo)
		api.GET("/media/:dramaId/:mode/:filename", rt.ServeMedia)
		api.POST("/reverse", rt.CreateReverse)
		api.GET("/stream/:runId", rt.StreamReverse)
	}

	r.GET("/healthz", func(c *gin.Context) { c.String(200, "ok") })

	return r
}
