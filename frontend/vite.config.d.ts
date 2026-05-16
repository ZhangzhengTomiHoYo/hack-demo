/**
 * Vite 配置
 *
 * 通过环境变量分支：
 *   - dev:  base="/"，/api → 代理到本机 :8080
 *   - prod: base="/team/v1/"（由 .env.production 提供），编译产物里的资源 URL 全部带前缀
 *
 * 前后端通信：
 *   - dev:  fetch("/api/feed") → vite proxy 转给 localhost:8080
 *   - prod: fetch("/team/v1/api/feed") → nginx 反代到 127.0.0.1:8090
 *     由 VITE_API_BASE_URL 控制（见 src/services/api.ts 的 apiURL 函数）
 */
declare const _default: import("vite").UserConfigFnObject;
export default _default;
