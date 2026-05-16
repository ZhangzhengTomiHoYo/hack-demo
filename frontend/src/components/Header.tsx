import type { Mode } from '../types/run';

export interface DramaTab {
  id: string;
  label: string;
  emoji: string;
  type: 'ending_rewrite' | 'inline_branch';
}

interface Props {
  mode: Mode;
  onModeChange: (m: Mode) => void;
  dramaTabs: DramaTab[];
  currentDramaId: string;
  onDramaChange: (id: string) => void;
}

/**
 * Header：顶部说明 + 双切换（drama 选择 + image/video 模式）。
 *
 * 视觉层次（从上到下）：
 *   行1: ✦ 平行宇宙 · 命运逆转卡    [🖼 图片 | 🎬 视频]
 *   行2: 一句副标题
 *   行3: [📜 莫欺少年穷 | 🎬 贺景川挨打记]
 */
export default function Header({
  mode,
  onModeChange,
  dramaTabs,
  currentDramaId,
  onDramaChange,
}: Props) {
  return (
    <header
      className="shrink-0 px-4 pt-3 pb-2.5 border-b border-white/10 relative overflow-hidden"
      style={{
        background:
          'linear-gradient(135deg, rgba(75,30,163,0.55) 0%, rgba(122,92,255,0.32) 60%, rgba(0,0,0,0.4) 100%)',
      }}
    >
      {/* 装饰光点 */}
      <div
        className="absolute -top-8 -right-6 w-32 h-32 rounded-full pointer-events-none"
        style={{
          background:
            'radial-gradient(circle, rgba(255,209,102,0.18) 0%, transparent 70%)',
        }}
      />

      {/* 行 1：标题 + 模式 toggle */}
      <div className="relative flex items-center justify-between gap-3">
        <div className="flex items-center gap-2 min-w-0">
          <span className="text-yellow-300 text-lg drop-shadow">✦</span>
          <h1 className="text-[15px] font-bold tracking-wide truncate">
            平行宇宙 · 命运逆转卡
          </h1>
        </div>
        <ModeToggle mode={mode} onChange={onModeChange} />
      </div>

      {/* 行 2：副标题 */}
      <p className="relative text-[11px] text-white/65 mt-0.5 leading-snug">
        AI 看懂这条短剧，让你改写每一刻
      </p>

      {/* 行 3：剧情 tab */}
      {dramaTabs.length > 1 && (
        <div className="relative mt-2.5 flex gap-1.5">
          {dramaTabs.map((tab) => (
            <button
              key={tab.id}
              type="button"
              onClick={() => onDramaChange(tab.id)}
              className={
                'flex-1 rounded-lg py-1.5 px-2 text-[12px] transition active:scale-[0.97] ' +
                (currentDramaId === tab.id
                  ? 'bg-yellow-300 text-black font-semibold shadow-[0_2px_12px_rgba(255,209,102,0.35)]'
                  : 'bg-white/8 text-white/75 hover:bg-white/12 hover:text-white border border-white/12')
              }
            >
              <span className="mr-1">{tab.emoji}</span>
              <span className="truncate">{tab.label}</span>
            </button>
          ))}
        </div>
      )}
    </header>
  );
}

/** Image / Video 模式切换的 segmented control。 */
function ModeToggle({
  mode,
  onChange,
}: {
  mode: Mode;
  onChange: (m: Mode) => void;
}) {
  return (
    <div className="inline-flex shrink-0 rounded-full bg-black/55 border border-white/15 p-0.5 text-[11px]">
      <button
        type="button"
        onClick={() => onChange('image')}
        className={
          'px-2.5 py-1 rounded-full transition ' +
          (mode === 'image'
            ? 'bg-yellow-300 text-black font-semibold'
            : 'text-white/70')
        }
      >
        🖼 图片
      </button>
      <button
        type="button"
        onClick={() => onChange('video')}
        className={
          'px-2.5 py-1 rounded-full transition ' +
          (mode === 'video'
            ? 'bg-yellow-300 text-black font-semibold'
            : 'text-white/70')
        }
      >
        🎬 视频
      </button>
    </div>
  );
}
