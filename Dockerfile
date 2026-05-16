# syntax=docker/dockerfile:1.7

# ────────────────────────────────────────────────────────────────────
# 阶段 1：编译 Go 静态二进制
# ────────────────────────────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

WORKDIR /src

# 先 copy 依赖描述，利用 docker 层缓存
COPY backend/go.mod backend/go.sum ./
RUN go mod download

# 再 copy 真正的源码（注：backend/video 与 .env 已在 .dockerignore 排除）
COPY backend/ ./

# 编译：禁 CGO，静态链接，去符号表减小体积
ENV CGO_ENABLED=0 GOOS=linux
RUN go build -trimpath -ldflags="-s -w" -o /out/server .

# ────────────────────────────────────────────────────────────────────
# 阶段 2：极小运行时镜像
# ────────────────────────────────────────────────────────────────────
FROM alpine:3.20

# tzdata 解决日志时区；ca-certificates 让 HTTPS 客户端能用
RUN apk add --no-cache ca-certificates tzdata
ENV TZ=Asia/Shanghai

WORKDIR /app
COPY --from=builder /out/server /app/server

# 默认配置（可被 docker-compose / k8s 覆盖）
# 数据与视频通过 volume 挂载到 /data 与 /video
ENV ADDR=":8090" \
    DATA_PATH="/data" \
    VIDEO_PATH="/video"

EXPOSE 8090

# 健康检查（gin 路由里有 /healthz）
HEALTHCHECK --interval=30s --timeout=3s --retries=3 \
  CMD wget -q -O- http://127.0.0.1:8090/healthz || exit 1

ENTRYPOINT ["/app/server"]
