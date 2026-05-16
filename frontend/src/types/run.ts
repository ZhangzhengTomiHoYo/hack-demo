/**
 * 与后端 internal/domain/run.go 一一对应。
 */

export interface Scene {
  index: number;
  image_prompt: string;
  narration: string;
  /** 图片模式下被填充 */
  image_url?: string;
  /** 视频模式下被填充 */
  video_url?: string;
}

export interface LLMOutput {
  parallel_title: string;
  scenes: Scene[];
  share_hook: string;
  shuang_score: number;
}

export type Choice =
  | { type: 'preset'; value: string }
  | { type: 'custom'; value: string };

/** 两种内容形态。前端可在 Header 上切换；后端根据该字段从不同子目录读预生成数据。 */
export type Mode = 'image' | 'video';
