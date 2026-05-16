import { useEffect, useRef, useState } from 'react';
import type { FeedItem } from '../types/feed';
import { videoUrl } from '../services/api';

interface Props {
  item: FeedItem;
}

/**
 * VideoPanel：视频播放区 + 控制栏。
 *
 * 布局：
 *   ┌─────────────────────┐
 *   │      视频画面        │  16:9 aspect
 *   └─────────────────────┘
 *   ▶/⏸  ─────●─────────    控制栏：播放/暂停 + 进度条
 *
 * 特别处理：
 *   - 视频静音自动播放（浏览器策略要求 muted）
 *   - 用户可手动点击暂停/继续
 *   - 进度条点击跳转（点哪播哪）
 */
export default function VideoPanel({ item }: Props) {
  const videoRef = useRef<HTMLVideoElement>(null);
  const [playing, setPlaying] = useState(false);
  const [progress, setProgress] = useState(0); // 0-100

  // 首次加载尝试自动播放
  useEffect(() => {
    const v = videoRef.current;
    if (!v) return;
    v.play().catch(() => {
      /* autoplay 被阻止时静默忽略 */
    });
  }, []);

  const toggle = () => {
    const v = videoRef.current;
    if (!v) return;
    if (v.paused) v.play().catch(() => {});
    else v.pause();
  };

  const handleSeek = (e: React.MouseEvent<HTMLDivElement>) => {
    const v = videoRef.current;
    if (!v || !v.duration) return;
    const rect = e.currentTarget.getBoundingClientRect();
    const ratio = (e.clientX - rect.left) / rect.width;
    v.currentTime = Math.max(0, Math.min(1, ratio)) * v.duration;
  };

  return (
    <>
      <div className="relative w-full bg-black shrink-0" style={{ aspectRatio: '16 / 9' }}>
        <video
          ref={videoRef}
          src={videoUrl(item.video_filename)}
          className="absolute inset-0 w-full h-full object-contain"
          loop
          muted
          playsInline
          preload="metadata"
          onPlay={() => setPlaying(true)}
          onPause={() => setPlaying(false)}
          onTimeUpdate={(e) => {
            const v = e.currentTarget;
            if (v.duration > 0) {
              setProgress((v.currentTime / v.duration) * 100);
            }
          }}
        />
      </div>

      {/* 控制栏 */}
      <div className="shrink-0 px-4 py-2 flex items-center gap-3 border-b border-white/10 bg-black">
        <button
          type="button"
          onClick={toggle}
          className="w-9 h-9 rounded-full bg-white/10 hover:bg-white/20 flex items-center justify-center text-base"
          aria-label={playing ? '暂停' : '播放'}
        >
          {playing ? '⏸' : '▶'}
        </button>

        <div className="flex-1 text-xs text-white/70 truncate">
          {item.author} · {item.title}
        </div>

        <div
          className="w-28 h-1.5 bg-white/15 rounded-full overflow-hidden cursor-pointer"
          onClick={handleSeek}
        >
          <div
            className="h-full bg-yellow-300 transition-[width] duration-150"
            style={{ width: `${progress}%` }}
          />
        </div>
      </div>
    </>
  );
}
