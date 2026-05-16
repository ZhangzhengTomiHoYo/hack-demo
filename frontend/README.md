# reversal-card 前端

「平行宇宙：短剧命运逆转卡」黑客松 MVP 的前端（Vite + React + TypeScript + Tailwind）。

## 技术栈

| 选型 | 用途 |
|------|------|
| Vite | 极速 dev server / 构建 |
| React 18 + TypeScript | UI 框架 |
| Tailwind CSS | 样式（抖音黑暗风 + 平行宇宙紫金） |
| XState v5 | 逆转流程的有限状态机 |
| Framer Motion | 卡片浮现 / reveal 过场动画 |

## 目录结构

```
frontend/
├── index.html
├── vite.config.ts           # 含 /api 代理到 :8080
├── tailwind.config.js
└── src/
    ├── main.tsx
    ├── App.tsx              # 顶层路由：信息流 + 逆转界面 modal
    ├── index.css            # Tailwind + 全局样式
    ├── types/               # 与后端 JSON tag 一一对应
    ├── services/api.ts      # REST + SSE 客户端
    └── components/
        ├── Feed/
        │   ├── FeedContainer.tsx     # 纵向 snap scroll 容器
        │   ├── FeedItem.tsx          # 单条信息流
        │   ├── VideoPlayer.tsx       # 视频播放 + IntersectionObserver
        │   └── FeedItemUI.tsx        # 仿抖音左下/右下 UI 元素
        ├── Card/
        │   └── ReversalCard.tsx      # 视频上浮现的 AI 卡片
        └── Reversal/
            └── ReversalScreen.tsx    # 命运逆转选择 / 输入界面（占位）
```

## 运行

```bash
cd frontend
npm install
npm run dev
```

打开 [http://localhost:5173](http://localhost:5173)。

**前提**：后端要已经在 `:8080` 跑起来（详见 `../backend/README.md`）。

## 手机访问（局域网内）

`vite.config.ts` 里设了 `host: true`，启动后日志会打出局域网 IP，
手机连同一 WiFi 直接访问该 IP:5173 即可。Demo 用手机演示效果最佳。
