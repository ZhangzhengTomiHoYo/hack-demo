/**
 * 后端 API 客户端。
 *
 * - REST: fetchFeed / fetchDrama / createReverse
 * - SSE:  streamReverse
 *
 * 路径策略：
 *   - dev:  API_BASE = "/api"          → vite proxy 转给本机 :8080
 *   - prod: API_BASE = "/team/v1/api"  → nginx 反代到 127.0.0.1:8090
 *
 * 后端永远以 "/api/..." 开头返回 image_url / video_url。前端用 apiURL() 把它
 * 翻译成当前部署 base 下的真实 URL（开发环境是 /api/，生产是 /team/v1/api/）。
 */

import type { Feed } from '../types/feed';
import type { Drama } from '../types/drama';
import type { Choice, LLMOutput, Mode } from '../types/run';

// 末尾不带斜杠，方便拼接
export const API_BASE = (
  import.meta.env.VITE_API_BASE_URL ?? '/api'
).replace(/\/+$/, '');

/**
 * 把后端返回的 "/api/foo" 或相对路径 "foo" 转成 "${API_BASE}/foo"。
 *
 * 例：
 *   apiURL("/api/media/01-doupo/image/preset_01_s1.png")
 *     dev  → "/api/media/01-doupo/image/preset_01_s1.png"
 *     prod → "/team/v1/api/media/01-doupo/image/preset_01_s1.png"
 *   apiURL("media/01-doupo/image/x.png")  // 也支持相对
 */
export function apiURL(path: string): string {
  if (!path) return path;
  if (path.startsWith('/api/')) return API_BASE + path.substring(4);
  if (path.startsWith('/api')) return API_BASE + path.substring(4); // edge: "/api"
  // 已经是完整 URL（http/https）就原样返回
  if (/^https?:\/\//i.test(path)) return path;
  // 相对路径
  if (path.startsWith('/')) return API_BASE + path;
  return `${API_BASE}/${path}`;
}

export async function fetchFeed(): Promise<Feed> {
  const r = await fetch(`${API_BASE}/feed`);
  if (!r.ok) throw new Error(`feed fetch failed: ${r.status}`);
  return r.json();
}

export async function fetchDrama(id: string): Promise<Drama> {
  const r = await fetch(`${API_BASE}/dramas/${id}`);
  if (!r.ok) throw new Error(`drama fetch failed: ${r.status}`);
  return r.json();
}

/** 视频源文件 URL（用于主视频播放器 <video src>）。 */
export function videoUrl(filename: string): string {
  return `${API_BASE}/video/${encodeURIComponent(filename)}`;
}

/** 预生成媒体 URL（per drama / mode / filename），inline_branch 用得多。 */
export function mediaURL(
  dramaId: string,
  mode: 'image' | 'video',
  filename: string
): string {
  return `${API_BASE}/media/${encodeURIComponent(dramaId)}/${mode}/${encodeURIComponent(filename)}`;
}

/**
 * 创建一次逆转 run，返回 run_id。
 * mode 决定后端从哪个子目录读预生成数据（image/ 或 video/）。
 */
export async function createReverse(
  dramaId: string,
  choice: Choice,
  mode: Mode = 'image'
): Promise<string> {
  const r = await fetch(`${API_BASE}/reverse`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ drama_id: dramaId, choice, mode }),
  });
  if (!r.ok) throw new Error(`create reverse failed: ${r.status}`);
  const { run_id } = (await r.json()) as { run_id: string };
  return run_id;
}

export interface StreamHandlers {
  onChunk?: (text: string) => void;
  onLLMDone?: (output: LLMOutput) => void;
  /** 每个场景的图片/视频就绪。type 决定前端用 <img> 还是 <video> 渲染。 */
  onSceneReady?: (index: number, url: string, type: 'image' | 'video') => void;
  onComplete?: () => void;
  onError?: (message: string) => void;
}

/**
 * 订阅一次 SSE 流。返回 dispose 函数，调用即关闭连接。
 *
 * EventSource 在收到服务器关闭时会自动重连——我们在 complete 事件中显式
 * close() 来避免循环。
 */
export function streamReverse(
  runId: string,
  handlers: StreamHandlers
): () => void {
  const es = new EventSource(`${API_BASE}/stream/${runId}`);

  es.addEventListener('llm_chunk', (e: MessageEvent) => {
    try {
      const d = JSON.parse(e.data);
      handlers.onChunk?.(d.text);
    } catch {
      /* ignore */
    }
  });

  es.addEventListener('llm_done', (e: MessageEvent) => {
    try {
      handlers.onLLMDone?.(JSON.parse(e.data) as LLMOutput);
    } catch (err) {
      handlers.onError?.(String(err));
    }
  });

  es.addEventListener('scene_ready', (e: MessageEvent) => {
    try {
      const d = JSON.parse(e.data) as {
        index: number;
        url: string;
        type: 'image' | 'video';
      };
      // 后端 SSE 推送的 url 形如 /api/media/...，需翻译到当前 API_BASE
      handlers.onSceneReady?.(d.index, apiURL(d.url), d.type);
    } catch {
      /* ignore */
    }
  });

  es.addEventListener('complete', () => {
    handlers.onComplete?.();
    es.close();
  });

  es.onerror = () => {
    handlers.onError?.('sse connection error');
    es.close();
  };

  return () => es.close();
}
