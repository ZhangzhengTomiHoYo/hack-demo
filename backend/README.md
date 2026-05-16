# reversal-card 后端

「平行宇宙：短剧命运逆转卡」黑客松 MVP 的后端服务（Go + Gin）。

## 目录结构

```
backend/
├── main.go                       # 启动入口（加载数据 + 注册路由）
├── go.mod                        # Go 依赖
├── internal/
│   ├── api/                      # HTTP 层
│   │   ├── router.go             # 路由注册 + CORS
│   │   ├── feed.go               # GET  /api/feed
│   │   ├── drama.go              # GET  /api/dramas/:id
│   │   ├── video.go              # GET  /api/video/:filename
│   │   └── reverse.go            # POST /api/reverse + GET /api/stream/:runId（SSE）
│   ├── domain/                   # 业务模型（结构体定义）
│   │   ├── drama.go
│   │   ├── feed.go
│   │   └── run.go
│   └── store/
│       ├── data.go               # 从磁盘加载剧情 / 预生成 JSON
│       └── runs.go               # 内存中的 run 状态管理
└── video/                        # 放视频文件（默认 drama1.mp4）
```

## 数据来源

- **`../data/feed.json`** —— 信息流配置（每条 video 可挂载 ai_card）
- **`../data/dramas/*.json`** —— 每个短剧的结构化剧情
- **`../data/precomputed/{dramaId}/{presetId}.json`** —— 离线预生成的逆转结果

MVP 阶段后端**不直接调用 LLM/图片生成**，preset 路径直接读预生成 JSON，custom 路径目前也兜底回 `preset_01` 内容（后续接真实生成）。

## 视频文件

把视频放到 `backend/video/`，默认期望文件名 `drama1.mp4`。
若想换名字，改 `../data/feed.json` 中的 `video_filename` 即可。

## 运行

```bash
cd backend
go mod tidy
go run .
```

服务监听 `:8080`。环境变量可调：

- `DATA_PATH`（默认 `../data`）
- `VIDEO_PATH`（默认 `./video`）
- `ADDR`（默认 `:8080`）

## API

| 方法 | 路径 | 说明 |
|------|------|------|
| GET  | `/api/feed`              | 返回信息流列表 |
| GET  | `/api/dramas/:id`        | 返回某个剧情的详情 |
| GET  | `/api/video/:filename`   | 流式返回视频文件 |
| POST | `/api/reverse`           | 创建一次逆转 run，返回 `run_id` |
| GET  | `/api/stream/:runId`     | SSE 推送 LLM / 图片就绪事件 |

### SSE 事件序列

```
event: llm_chunk         （仅 custom 路径，多次）
event: llm_done          （一次）
event: image_ready       （4 次，按完成顺序）
event: complete          （一次，连接结束）
```
