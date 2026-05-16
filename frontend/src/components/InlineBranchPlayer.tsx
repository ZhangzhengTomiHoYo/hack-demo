import { useCallback, useEffect, useRef, useState } from 'react';
import { AnimatePresence, motion } from 'framer-motion';
import type { FeedItem } from '../types/feed';
import type { Drama, InlineNode, NodeOption } from '../types/drama';
import type { Mode } from '../types/run';
import { videoUrl, mediaURL } from '../services/api';

interface Props {
  item: FeedItem;
  drama: Drama;
  mode: Mode;
}

/**
 * inline_branch 类型剧情的播放器。
 *
 * 区别于 ending_rewrite 走"卡片→生成→4 格"流程，这种剧情在
 * 原视频播放过程中触发多个节点，每个节点让用户选 A/B/C
 * 替换中间一段，然后接回原视频继续播放。
 *
 * 三个相位（phase）：
 *   - startup: 启动遮罩，点击后开始播放（绕过浏览器 autoplay）
 *   - playing: 视频正常播放，timeupdate 监听触发节点
 *   - card:    视频暂停，卡片浮起，5 秒倒计时
 *   - overlay: 选了 A/B 后展示替换内容（图片或视频）+ 旁白 + 进度条
 *   - ended:   原视频播放结束，弹结尾文案
 */
type Phase = 'startup' | 'playing' | 'card' | 'overlay' | 'ended';

export default function InlineBranchPlayer({ item, drama, mode }: Props) {
  const videoRef = useRef<HTMLVideoElement>(null);
  const firedNodesRef = useRef<Set<string>>(new Set());
  const stateBusyRef = useRef(false);
  const countdownTimerRef = useRef<number | null>(null);

  const [phase, setPhase] = useState<Phase>('startup');
  const [activeNode, setActiveNode] = useState<InlineNode | null>(null);
  const [activeOption, setActiveOption] = useState<NodeOption | null>(null);
  const [countdownLeft, setCountdownLeft] = useState(5);
  const [progress, setProgress] = useState(0); // 主视频进度 0-100

  const nodes = drama.nodes ?? [];
  const ending = drama.ending;

  // ── 主视频时间监听 ────────────────────────────────────
  const onTimeUpdate = useCallback(() => {
    const v = videoRef.current;
    if (!v) return;
    if (v.duration > 0) setProgress((v.currentTime / v.duration) * 100);

    if (stateBusyRef.current) return;
    const t = v.currentTime;
    for (const node of nodes) {
      if (firedNodesRef.current.has(node.id)) continue;
      if (t >= node.trigger_time) {
        firedNodesRef.current.add(node.id);
        stateBusyRef.current = true;
        v.pause();
        setActiveNode(node);
        setCountdownLeft(5);
        setPhase('card');
        startCountdown(node);
        return;
      }
    }
  }, [nodes]);

  const startCountdown = (node: InlineNode) => {
    if (countdownTimerRef.current) clearInterval(countdownTimerRef.current);
    let left = 5;
    setCountdownLeft(left);
    countdownTimerRef.current = window.setInterval(() => {
      left--;
      setCountdownLeft(left);
      if (left <= 0) {
        if (countdownTimerRef.current)
          clearInterval(countdownTimerRef.current);
        const cOpt =
          node.options.find((o) => o.id === 'C') ??
          node.options[node.options.length - 1];
        pickOption(node, cOpt);
      }
    }, 1000);
  };

  // ── 启动 ────────────────────────────────────────────
  const start = () => {
    setPhase('playing');
    videoRef.current?.play().catch(() => {});
  };

  // ── 选择处理 ────────────────────────────────────────
  const pickOption = async (node: InlineNode, opt: NodeOption) => {
    if (countdownTimerRef.current) clearInterval(countdownTimerRef.current);
    setActiveOption(opt);
    await sleep(140);

    const media = resolveMedia(opt);
    const hasMedia = media !== null;

    // C 选项 / 无媒体 / duration=0 → 直接跳到 resume_time
    if (opt.id === 'C' || !hasMedia || opt.duration <= 0) {
      const v = videoRef.current!;
      v.currentTime = node.resume_time;
      stateBusyRef.current = false;
      setActiveNode(null);
      setActiveOption(null);
      setPhase('playing');
      v.play().catch(() => {});
      return;
    }

    // 否则展示 overlay
    setPhase('overlay');
    await sleep(opt.duration * 1000);
    const v = videoRef.current!;
    v.currentTime = node.resume_time;
    stateBusyRef.current = false;
    setActiveNode(null);
    setActiveOption(null);
    setPhase('playing');
    v.play().catch(() => {});
  };

  // ── 主视频结束 → 结尾页 ─────────────────────────────
  const onEnded = () => setPhase('ended');

  // ── 重玩 ────────────────────────────────────────────
  const restart = () => {
    firedNodesRef.current.clear();
    stateBusyRef.current = false;
    setActiveNode(null);
    setActiveOption(null);
    const v = videoRef.current;
    if (v) {
      v.currentTime = 0;
      v.play().catch(() => {});
    }
    setPhase('playing');
  };

  // ── 切换 drama/mode 时清理 ──────────────────────────
  useEffect(() => {
    return () => {
      if (countdownTimerRef.current) clearInterval(countdownTimerRef.current);
    };
  }, []);

  // mode 决定走 image 还是 video；如果当前模式没媒体，fallback 到另一种
  const resolveMedia = (
    opt: NodeOption
  ): { url: string; type: 'image' | 'video' } | null => {
    if (mode === 'video' && opt.video_filename) {
      return {
        url: mediaURL(drama.id, 'video', opt.video_filename),
        type: 'video',
      };
    }
    if (opt.image_filename) {
      return {
        url: mediaURL(drama.id, 'image', opt.image_filename),
        type: 'image',
      };
    }
    if (opt.video_filename) {
      return {
        url: mediaURL(drama.id, 'video', opt.video_filename),
        type: 'video',
      };
    }
    return null;
  };

  return (
    <div className="flex-1 relative bg-black overflow-hidden">
      {/* ── 底层视频 ─────────────────────────── */}
      <video
        ref={videoRef}
        src={videoUrl(item.video_filename)}
        className="absolute inset-0 w-full h-full object-contain"
        playsInline
        preload="metadata"
        onTimeUpdate={onTimeUpdate}
        onEnded={onEnded}
      />

      {/* ── 顶部进度条（细线）──────────────── */}
      {phase !== 'startup' && phase !== 'ended' && (
        <div className="absolute top-0 left-0 right-0 h-[2px] bg-white/10 z-10">
          <div
            className="h-full transition-[width] duration-150"
            style={{
              width: `${progress}%`,
              background: 'linear-gradient(90deg, #ffd166, #fe2c55)',
              boxShadow: '0 0 6px rgba(255,209,102,0.55)',
            }}
          />
        </div>
      )}

      {/* ── 卡片浮起时：视频底部 vignette 渐变（提升卡片可读性）── */}
      <AnimatePresence>
        {phase === 'card' && (
          <motion.div
            key="vignette"
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.4 }}
            className="absolute left-0 right-0 bottom-0 h-[55%] pointer-events-none z-[15]"
            style={{
              background:
                'linear-gradient(to top, rgba(0,0,0,0.72) 0%, rgba(0,0,0,0.35) 55%, transparent 100%)',
            }}
          />
        )}
      </AnimatePresence>

      {/* ── 启动遮罩 ───────────────────────── */}
      <AnimatePresence>
        {phase === 'startup' && (
          <motion.button
            key="startup"
            type="button"
            onClick={start}
            initial={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.35 }}
            className="absolute inset-0 z-30 flex flex-col items-center justify-center text-white"
            style={{
              background:
                'radial-gradient(circle at center, rgba(75,30,163,0.7), rgba(0,0,0,0.97))',
            }}
          >
            <div
              className="w-24 h-24 rounded-full border-2 flex items-center justify-center text-3xl mb-4"
              style={{
                borderColor: '#ffd166',
                color: '#ffd166',
                background: 'rgba(255,209,102,0.12)',
                animation: 'pulse 1.8s ease-in-out infinite',
              }}
            >
              ▶
            </div>
            <div className="text-lg font-bold mb-1">点击开始</div>
            <div className="text-xs opacity-70 px-10 text-center leading-relaxed">
              这是一段 AI 互动短剧 · 关键时刻你做主
            </div>
            <style>{`
              @keyframes pulse {
                0%,100% { transform: scale(1); box-shadow: 0 0 0 0 rgba(255,209,102,0.5); }
                50%     { transform: scale(1.06); box-shadow: 0 0 0 18px rgba(255,209,102,0); }
              }
            `}</style>
          </motion.button>
        )}
      </AnimatePresence>

      {/* ── 卡片层 ───────────────────────────── */}
      <AnimatePresence>
        {phase === 'card' && activeNode && (
          <motion.div
            key={`card-${activeNode.id}`}
            initial={{ opacity: 0, y: 36 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: 18 }}
            transition={{ duration: 0.42, ease: [0.2, 0.7, 0.2, 1] }}
            className="absolute left-4 right-4 bottom-5 z-20 rounded-[20px] p-4"
            style={{
              // 磨砂玻璃：低不透明度 + 强 backdrop blur，让竖屏视频从下方透出
              background: 'rgba(14, 10, 26, 0.55)',
              border: '1px solid rgba(255,255,255,0.10)',
              backdropFilter: 'blur(28px) saturate(150%)',
              WebkitBackdropFilter: 'blur(28px) saturate(150%)',
              boxShadow:
                '0 12px 40px rgba(0,0,0,0.55), 0 -2px 18px rgba(122,92,255,0.28), inset 0 0 0 1px rgba(255,209,102,0.16)',
            }}
          >
            <div className="flex items-start gap-2 mb-1.5">
              <span className="text-yellow-300 mt-[3px] text-[14px] drop-shadow">
                ✦
              </span>
              <h2
                className="flex-1 text-[16px] font-bold leading-snug"
                style={{ textShadow: '0 2px 8px rgba(0,0,0,0.6)' }}
              >
                {activeNode.card_title}
              </h2>
              <span
                className="shrink-0 text-[11px] text-yellow-300 rounded-full px-2 py-0.5"
                style={{
                  fontVariantNumeric: 'tabular-nums',
                  background: 'rgba(255,209,102,0.14)',
                  border: '1px solid rgba(255,209,102,0.42)',
                  boxShadow: '0 0 12px rgba(255,209,102,0.22)',
                }}
              >
                {countdownLeft}s
              </span>
            </div>
            <p
              className="text-[12px] text-white/72 mb-3 pl-5"
              style={{ textShadow: '0 1px 6px rgba(0,0,0,0.5)' }}
            >
              {activeNode.card_subtitle}
            </p>
            <div className="space-y-2">
              {activeNode.options.map((opt) => (
                <button
                  key={opt.id}
                  type="button"
                  onClick={() => pickOption(activeNode, opt)}
                  className={
                    'w-full text-left flex items-center gap-3 rounded-xl px-3 py-2.5 transition active:scale-[0.985] ' +
                    (activeOption?.id === opt.id
                      ? 'bg-yellow-300/20 border border-yellow-300'
                      : 'bg-white/[0.07] border border-white/14 hover:bg-yellow-300/10 hover:border-yellow-300/50')
                  }
                  style={{ backdropFilter: 'blur(4px)' }}
                >
                  <span
                    className={
                      'w-7 h-7 shrink-0 flex items-center justify-center rounded-md font-bold text-sm border ' +
                      (opt.id === 'C'
                        ? 'bg-white/5 text-white/55 border-white/15'
                        : 'bg-yellow-300/18 text-yellow-300 border-yellow-300/45')
                    }
                  >
                    {opt.id}
                  </span>
                  <span
                    className="text-[13.5px] leading-snug flex-1"
                    style={{ textShadow: '0 1px 4px rgba(0,0,0,0.45)' }}
                  >
                    {opt.label}
                  </span>
                </button>
              ))}
            </div>
            {activeNode.social_proof && (
              <div className="text-[10.5px] text-white/52 text-center mt-3 tracking-wide">
                {activeNode.social_proof}
              </div>
            )}
          </motion.div>
        )}
      </AnimatePresence>

      {/* ── 二创覆盖层 ───────────────────────── */}
      <AnimatePresence>
        {phase === 'overlay' &&
          activeOption &&
          (() => {
            const media = resolveMedia(activeOption);
            if (!media) return null;
            return (
              <motion.div
                key={`overlay-${activeOption.id}`}
                initial={{ opacity: 0 }}
                animate={{ opacity: 1 }}
                exit={{ opacity: 0 }}
                transition={{ duration: 0.32 }}
                className="absolute inset-0 z-20 bg-black overflow-hidden"
              >
                <div
                  className="absolute top-3 left-3 z-10 text-yellow-300 text-[11px] font-semibold px-2.5 py-1 rounded-md backdrop-blur"
                  style={{
                    background: 'rgba(255,209,102,0.18)',
                    border: '1px solid rgba(255,209,102,0.55)',
                  }}
                >
                  ✦ AI 平行宇宙
                </div>

                {media.type === 'video' ? (
                  <video
                    src={media.url}
                    autoPlay
                    loop
                    muted
                    playsInline
                    className="absolute inset-0 w-full h-full object-cover"
                  />
                ) : (
                  <motion.img
                    src={media.url}
                    alt=""
                    initial={{ scale: 1, opacity: 0 }}
                    animate={{ scale: 1.07, opacity: 1 }}
                    transition={{
                      scale: { duration: activeOption.duration, ease: 'easeOut' },
                      opacity: { duration: 0.3 },
                    }}
                    className="absolute inset-0 w-full h-full object-cover"
                  />
                )}

                <motion.div
                  initial={{ opacity: 0, y: 14 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{ duration: 0.5, delay: 0.35 }}
                  className="absolute left-3 right-3 bottom-6 rounded-xl p-3 text-[14px] leading-relaxed"
                  style={{
                    background: 'rgba(10, 8, 20, 0.55)',
                    borderLeft: '3px solid #ffd166',
                    backdropFilter: 'blur(20px) saturate(150%)',
                    WebkitBackdropFilter: 'blur(20px) saturate(150%)',
                    boxShadow:
                      '0 6px 22px rgba(0,0,0,0.5), inset 0 0 0 1px rgba(255,255,255,0.06)',
                    textShadow: '0 1px 6px rgba(0,0,0,0.6)',
                  }}
                >
                  {activeOption.narration}
                </motion.div>

                <div className="absolute bottom-0 left-0 right-0 h-[3px] bg-white/10">
                  <motion.div
                    initial={{ width: '0%' }}
                    animate={{ width: '100%' }}
                    transition={{
                      duration: activeOption.duration,
                      ease: 'linear',
                    }}
                    className="h-full"
                    style={{
                      background: 'linear-gradient(90deg, #ffd166, #fe2c55)',
                      boxShadow: '0 0 10px rgba(255,209,102,0.7)',
                    }}
                  />
                </div>
              </motion.div>
            );
          })()}
      </AnimatePresence>

      {/* ── 结尾层 ───────────────────────────── */}
      <AnimatePresence>
        {phase === 'ended' && ending && (
          <motion.div
            key="ending"
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.6 }}
            className="absolute inset-0 z-40 flex flex-col items-center justify-center px-7 text-center"
            style={{
              background:
                'linear-gradient(180deg, rgba(75,30,163,0.6), rgba(0,0,0,0.97))',
            }}
          >
            <div className="text-yellow-300 text-[11px] tracking-[4px] mb-3">
              ✦ 殊途同归 ✦
            </div>
            <h1
              className="text-[26px] font-extrabold mb-5"
              style={{ textShadow: '0 0 22px rgba(255,209,102,0.45)' }}
            >
              {ending.title}
            </h1>
            <div className="text-[14px] leading-[1.95] opacity-90 max-w-xs">
              {ending.lines.map((line, i) =>
                line ? <div key={i}>{line}</div> : <div key={i} className="h-3" />
              )}
            </div>
            <button
              type="button"
              onClick={restart}
              className="mt-7 px-6 py-2.5 rounded-full bg-yellow-300 text-black font-bold text-sm active:scale-95 transition"
            >
              再看一次
            </button>
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}

const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));
