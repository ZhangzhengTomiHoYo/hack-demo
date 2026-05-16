// Package main 是「平行宇宙：短剧命运逆转卡」后端的启动入口。
//
// 启动顺序：
//  1. 加载 backend/.env（含 API key、模型选择等）
//  2. 从 ../data 目录加载剧情数据与信息流配置（DataStore）。
//  3. 初始化内存中的运行时存储（RunStore）——保存每次逆转生成的 run。
//  4. 装配 HTTP 路由（Gin）并监听 :8080。
//
// MVP 阶段没有任何数据库依赖，所有静态数据来自磁盘 JSON 文件。
package main

import (
	"log"
	"os"

	"reversal-card/internal/ai"
	"reversal-card/internal/api"
	"reversal-card/internal/store"
)

func main() {
	// .env 仅用于 prepare 工具；服务端不强依赖，但加载一下方便统一管理。
	_ = ai.LoadDotEnvFrom(".")

	dataPath := envOr("DATA_PATH", "../data")
	videoPath := envOr("VIDEO_PATH", "./video")
	addr := envOr("ADDR", ":8080")

	db, err := store.NewDataStore(dataPath)
	if err != nil {
		log.Fatalf("[fatal] 加载静态数据失败: %v", err)
	}
	log.Printf("[boot] 已加载 %d 条信息流 / %d 个剧情",
		len(db.GetFeed().Items), db.DramaCount())

	runs := store.NewRunStore()

	r := api.NewRouter(db, runs, videoPath, dataPath)
	log.Printf("[boot] 后端服务监听 %s（视频目录: %s）", addr, videoPath)
	if err := r.Run(addr); err != nil {
		log.Fatalf("[fatal] 服务异常退出: %v", err)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
