import { useEffect, useRef, useState } from 'react';
import { AnimatePresence, motion } from 'framer-motion';
import type { Drama, PresetReversal } from '../types/drama';
import type { LLMOutput, Mode } from '../types/run';
import { createReverse, fetchDrama, streamReverse } from '../services/api';

interface Props {
  /** 当前 video 关联的剧情 ID。null 表示这条 video 没挂 AI 卡片。 */
  dramaId: string | null;
  /** 图片或视频模式。从父组件透传，影响后端走哪个子目录。 */
  mode: Mode;
}

type Stage = 'choosing' | 'generating' | 'result';

/** 一格场景就绪的状态。url 配合 type 决定渲染 <img> 还是 <video>。 */
interface SceneMedia {
  url: string;
  type: 'image' | 'video';
}

/**
 * ReversalPanel：底部交互区。
 *
 * 三态切换：
 *   - choosing：剧情摘要 + 3 个预设按钮
 *   - generating：发起 reverse run，订阅 SSE，逐格 reveal
 *   - result：4 格大图/视频纵向列出 + 旁白 + 重玩按钮
 *
 * mode 切换时，App.tsx 会用 key 重置整个组件，所以这里只需关心当前 mode。
 */
export default function ReversalPanel({ dramaId, mode }: Props) {
  const [drama, setDrama] = useState<Drama | null>(null);
  const [stage, setStage] = useState<Stage>('choosing');
  const [output, setOutput] = useState<LLMOutput | null>(null);
  const [scenes, setScenes] = useState<(SceneMedia | null)[]>([
    null,
    null,
    null,
    null,
  ]);

  const disposeRef = useRef<(() => void) | null>(null);

  useEffect(() => {
    if (!dramaId) return;
    fetchDrama(dramaId).then(setDrama).catch(() => setDrama(null));
  }, [dramaId]);

  // 离开页面或切换 dramaId/mode 时关闭可能的 SSE
  useEffect(() => {
    return () => {
      disposeRef.current?.();
    };
  }, [dramaId, mode]);

  if (!dramaId) {
    return (
      <div className="flex-1 flex items-center justify-center text-white/40 text-sm">
        当前视频没有挂载 AI 卡片
      </div>
    );
  }
  if (!drama) {
    return (
      <div className="flex-1 flex items-center justify-center text-white/40 text-sm">
        剧情加载中...
      </div>
    );
  }

  const startReversal = async (preset: PresetReversal) => {
    setStage('generating');
    setOutput(null);
    setScenes([null, null, null, null]);
    disposeRef.current?.();

    try {
      const runId = await createReverse(
        dramaId,
        { type: 'preset', value: preset.id },
        mode
      );
      disposeRef.current = streamReverse(runId, {
        onLLMDone: (out) => setOutput(out),
        onSceneReady: (idx, url, type) => {
          setScenes((prev) => {
            const next = [...prev];
            next[idx] = { url, type };
            return next;
          });
        },
        onComplete: () => setStage('result'),
        onError: (msg) => {
          console.error('[reversal] SSE error:', msg);
          setStage('choosing');
        },
      });
    } catch (e) {
      console.error('[reversal] create reverse failed:', e);
      setStage('choosing');
    }
  };

  const reset = () => {
    disposeRef.current?.();
    setStage('choosing');
    setOutput(null);
    setScenes([null, null, null, null]);
  };

  return (
    <div className="flex-1 overflow-y-auto px-4 py-3">
      <AnimatePresence mode="wait">
        {stage === 'choosing' && (
          <motion.div
            key="choosing"
            initial={{ opacity: 0, y: 10 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: -10 }}
            transition={{ duration: 0.25 }}
          >
            <ChoosingView drama={drama} mode={mode} onPick={startReversal} />
          </motion.div>
        )}

        {stage === 'generating' && (
          <motion.div
            key="generating"
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.25 }}
          >
            <GeneratingView output={output} scenes={scenes} />
          </motion.div>
        )}

        {stage === 'result' && output && (
          <motion.div
            key="result"
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.3 }}
          >
            <ResultView output={output} scenes={scenes} onReset={reset} />
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────────────────────
// Sub-components
// ─────────────────────────────────────────────────────────────────────────────

function ChoosingView({
  drama,
  mode,
  onPick,
}: {
  drama: Drama;
  mode: Mode;
  onPick: (p: PresetReversal) => void;
}) {
  return (
    <>
      <SectionLabel>当前剧情</SectionLabel>
      <p className="text-sm leading-relaxed text-white/85 bg-white/5 border border-white/10 rounded-xl p-3 mb-4">
        {drama.plot_summary}
      </p>

      <SectionLabel>
        选择你的平行宇宙
        <span className="ml-2 text-[10px] text-white/40">
          （当前：{mode === 'video' ? '🎬 视频方案' : '🖼 图片方案'}）
        </span>
      </SectionLabel>
      <div className="space-y-2">
        {(drama.preset_reversals ?? []).map((p) => (
          <button
            key={p.id}
            type="button"
            onClick={() => onPick(p)}
            className="w-full text-left rounded-xl px-4 py-3 bg-white/10 border border-white/15 hover:border-yellow-300/60 active:scale-[0.99] transition"
          >
            <div className="font-bold text-base">{p.label}</div>
            <div className="text-xs text-white/65 mt-1 leading-snug">
              {p.intent}
            </div>
          </button>
        ))}
      </div>
    </>
  );
}

function GeneratingView({
  output,
  scenes,
}: {
  output: LLMOutput | null;
  scenes: (SceneMedia | null)[];
}) {
  const readyCount = scenes.filter(Boolean).length;
  return (
    <div className="text-center pt-2">
      <div className="my-2 text-yellow-300 text-sm tracking-wide animate-pulse">
        ✦ 命运正在改写...
      </div>

      {output ? (
        <motion.div
          initial={{ opacity: 0, y: 6 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.4 }}
          className="text-2xl font-extrabold my-4 tracking-wide"
          style={{ textShadow: '0 0 12px rgba(255,209,102,0.4)' }}
        >
          {output.parallel_title}
        </motion.div>
      ) : (
        <div className="text-white/40 text-xs my-4">AI 正在构思标题...</div>
      )}

      <div className="grid grid-cols-2 gap-2">
        {[0, 1, 2, 3].map((i) => (
          <ScenePlaceholder key={i} idx={i} media={scenes[i]} />
        ))}
      </div>

      <div className="text-xs text-white/40 mt-3">{readyCount} / 4 格已就绪</div>
    </div>
  );
}

function ScenePlaceholder({
  idx,
  media,
}: {
  idx: number;
  media: SceneMedia | null;
}) {
  return (
    <div className="relative aspect-square rounded-lg overflow-hidden bg-white/5 border border-white/10">
      {media ? (
        <motion.div
          initial={{ opacity: 0, scale: 1.04 }}
          animate={{ opacity: 1, scale: 1 }}
          transition={{ duration: 0.45 }}
          className="absolute inset-0"
        >
          <MediaTag media={media} />
        </motion.div>
      ) : (
        <div className="absolute inset-0 flex items-center justify-center text-white/25 text-xs animate-pulse">
          第 {idx + 1} 格
        </div>
      )}
    </div>
  );
}

function ResultView({
  output,
  scenes,
  onReset,
}: {
  output: LLMOutput;
  scenes: (SceneMedia | null)[];
  onReset: () => void;
}) {
  return (
    <>
      <div className="text-center mb-5 mt-1">
        <div className="text-xs text-yellow-300 mb-1">— 平行宇宙 —</div>
        <h2
          className="text-2xl font-extrabold tracking-wide"
          style={{ textShadow: '0 0 16px rgba(255,209,102,0.45)' }}
        >
          {output.parallel_title}
        </h2>
      </div>

      <div className="space-y-4">
        {output.scenes.map((scene, i) => (
          <motion.div
            key={scene.index}
            initial={{ opacity: 0, y: 12 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.4, delay: i * 0.08 }}
            className="rounded-xl overflow-hidden border border-white/10 bg-white/5"
          >
            <div className="aspect-square bg-black">
              {scenes[i] && <MediaTag media={scenes[i]!} />}
            </div>
            <div className="px-3 py-3 text-sm leading-relaxed">
              <span className="text-yellow-300/80 mr-2">#{scene.index}</span>
              {scene.narration}
            </div>
          </motion.div>
        ))}
      </div>

      <div className="my-5 text-center text-sm text-white/85 italic">
        「{output.share_hook}」
      </div>

      <div className="flex gap-2 pb-4">
        <button
          type="button"
          onClick={onReset}
          className="flex-1 rounded-full py-3 bg-white/10 border border-white/15 text-sm font-semibold"
        >
          再改一版
        </button>
        <button
          type="button"
          className="flex-1 rounded-full py-3 bg-yellow-300 text-black text-sm font-bold"
          onClick={() => alert('分享功能下一轮实现')}
        >
          分享这个宇宙
        </button>
      </div>
    </>
  );
}

/**
 * 根据 type 渲染图片或视频。
 * 视频自动播放、循环、静音、嵌入式播放（iOS 不弹全屏）。
 */
function MediaTag({ media }: { media: SceneMedia }) {
  if (media.type === 'video') {
    return (
      <video
        src={media.url}
        className="w-full h-full object-cover"
        autoPlay
        loop
        muted
        playsInline
        preload="metadata"
      />
    );
  }
  return (
    <img
      src={media.url}
      alt=""
      className="w-full h-full object-cover"
      loading="lazy"
    />
  );
}

function SectionLabel({ children }: { children: React.ReactNode }) {
  return (
    <div className="text-xs text-yellow-300 mb-2 tracking-wide">— {children} —</div>
  );
}
