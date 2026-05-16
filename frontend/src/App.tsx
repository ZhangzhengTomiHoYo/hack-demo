import { useEffect, useMemo, useState } from 'react';
import { AnimatePresence, motion } from 'framer-motion';
import type { Feed, FeedItem } from './types/feed';
import type { Drama } from './types/drama';
import type { Mode } from './types/run';
import { fetchDrama, fetchFeed } from './services/api';
import Header, { type DramaTab } from './components/Header';
import VideoPanel from './components/VideoPanel';
import ReversalPanel from './components/ReversalPanel';
import InlineBranchPlayer from './components/InlineBranchPlayer';

/**
 * 顶层应用。
 *
 * 加载序列：
 *  1. fetchFeed() → 找出所有挂了 ai_card 的条目
 *  2. 并发 fetchDrama() 把这些剧情全部拉下来
 *  3. 默认选中第一个，Header 上的 tab 可切换
 *
 * 渲染分支（按 drama.type）：
 *  - "ending_rewrite"  → VideoPanel + ReversalPanel（卡片→生成→4 格大图）
 *  - "inline_branch"   → InlineBranchPlayer（视频内多节点选 A/B/C）
 *
 * mode 状态（image/video）影响：
 *  - ReversalPanel：4 格用 PNG 还是 MP4
 *  - InlineBranchPlayer：节点选项替换内容用图片还是视频（无 video 时 fallback 到 image）
 */
export default function App() {
  const [feed, setFeed] = useState<Feed | null>(null);
  const [dramas, setDramas] = useState<Map<string, Drama>>(new Map());
  const [currentDramaId, setCurrentDramaId] = useState<string | null>(null);
  const [mode, setMode] = useState<Mode>('image');
  const [error, setError] = useState<string | null>(null);

  // 一次性拉 feed + 所有挂卡片的 drama
  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const f = await fetchFeed();
        if (cancelled) return;
        setFeed(f);

        const items = f.items.filter((i) => i.ai_card);
        const dramaList = await Promise.all(
          items.map((i) => fetchDrama(i.ai_card!.drama_id))
        );
        if (cancelled) return;
        const map = new Map<string, Drama>();
        dramaList.forEach((d) => map.set(d.id, d));
        setDramas(map);
        setCurrentDramaId(items[0]?.ai_card?.drama_id ?? null);
      } catch (e) {
        if (!cancelled) setError(String(e));
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  // 派生：drama tabs
  const dramaTabs: DramaTab[] = useMemo(() => {
    if (!feed) return [];
    return feed.items
      .filter((i) => i.ai_card)
      .map((i) => {
        const d = dramas.get(i.ai_card!.drama_id);
        return {
          id: i.ai_card!.drama_id,
          label: d?.title ?? i.ai_card!.drama_id,
          emoji: d?.type === 'inline_branch' ? '🎬' : '📜',
          type: (d?.type ?? 'ending_rewrite') as DramaTab['type'],
        };
      });
  }, [feed, dramas]);

  if (error) return <CenteredMessage>加载失败：{error}</CenteredMessage>;
  if (!feed || !currentDramaId) return <CenteredMessage>加载中…</CenteredMessage>;

  const currentDrama = dramas.get(currentDramaId);
  const currentItem: FeedItem | undefined = feed.items.find(
    (i) => i.ai_card?.drama_id === currentDramaId
  );
  if (!currentDrama || !currentItem)
    return <CenteredMessage>剧情数据缺失：{currentDramaId}</CenteredMessage>;

  return (
    <div className="flex flex-col h-screen max-w-md mx-auto bg-black text-white relative">
      <Header
        mode={mode}
        onModeChange={setMode}
        dramaTabs={dramaTabs}
        currentDramaId={currentDramaId}
        onDramaChange={setCurrentDramaId}
      />

      {/* key 包含 drama+mode → 切换时整段重置（避免上次状态残留）*/}
      <AnimatePresence mode="wait">
        <motion.div
          key={`${currentDramaId}-${mode}-${currentDrama.type}`}
          initial={{ opacity: 0, y: 8 }}
          animate={{ opacity: 1, y: 0 }}
          exit={{ opacity: 0 }}
          transition={{ duration: 0.28 }}
          className="flex-1 flex flex-col min-h-0"
        >
          {currentDrama.type === 'inline_branch' ? (
            <InlineBranchPlayer
              item={currentItem}
              drama={currentDrama}
              mode={mode}
            />
          ) : (
            <>
              <VideoPanel item={currentItem} />
              <ReversalPanel dramaId={currentDramaId} mode={mode} />
            </>
          )}
        </motion.div>
      </AnimatePresence>
    </div>
  );
}

function CenteredMessage({ children }: { children: React.ReactNode }) {
  return (
    <div className="h-screen w-screen flex items-center justify-center text-white/70 text-sm bg-black">
      {children}
    </div>
  );
}
