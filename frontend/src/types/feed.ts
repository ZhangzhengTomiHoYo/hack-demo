/**
 * 与后端 internal/domain/feed.go 一一对应。
 * 改后端字段时，记得同步这里。
 */

export interface AICard {
  drama_id: string;
}

export interface FeedItem {
  id: string;
  type: 'video';
  video_filename: string;
  title: string;
  author: string;
  description: string;
  avatar_url?: string;
  like_count: number;
  comment_count: number;
  share_count: number;
  /** 可选：挂载在该条信息流上的 AI 逆转卡 */
  ai_card?: AICard;
}

export interface Feed {
  items: FeedItem[];
}
