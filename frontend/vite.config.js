import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
/**
 * Vite 配置
 *
 * - 前端开发端口: 5173
 * - 后端服务端口: 8080
 *
 * 通过 server.proxy 把 /api 转发到后端，避免 CORS。
 * SSE 走原生 HTTP（非 WebSocket），proxy 默认即可透传。
 */
export default defineConfig({
    plugins: [react()],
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
});
