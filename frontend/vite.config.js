import { defineConfig, loadEnv } from 'vite';
import react from '@vitejs/plugin-react';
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
export default defineConfig(function (_a) {
    var mode = _a.mode;
    // loadEnv 第二个参数是 envDir，传 "." 表示当前工作目录（vite 自动 resolve）
    var env = loadEnv(mode, '.', '');
    return {
        plugins: [react()],
        base: env.VITE_BASE_PATH || '/',
        server: {
            port: 5173,
            host: true, // 允许局域网手机访问
            proxy: {
                '/api': {
                    target: 'http://localhost:8080',
                    changeOrigin: true,
                },
            },
        },
        build: {
            // 生产环境 sourcemap 占空间，暂关
            sourcemap: false,
            // 资源内联阈值（4KB 以下转 base64，减少请求数）
            assetsInlineLimit: 4096,
        },
    };
});
