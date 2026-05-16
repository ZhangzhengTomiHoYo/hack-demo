/**
 * 与后端 internal/domain/drama.go 一一对应。
 */

export type DramaType = 'ending_rewrite' | 'inline_branch';

export interface Character {
  name: string;
  role: string;
  trait: string;
}

export interface PresetReversal {
  id: string;
  label: string;
  intent: string;
}

/** inline_branch 专用：一个节点中的一个选项。 */
export interface NodeOption {
  id: string;
  label: string;
  image_filename?: string;
  video_filename?: string;
  narration?: string;
  duration: number;
}

/** inline_branch 专用：一个交互节点。 */
export interface InlineNode {
  id: string;
  trigger_time: number;
  resume_time: number;
  card_title: string;
  card_subtitle: string;
  social_proof?: string;
  options: NodeOption[];
}

/** inline_branch 专用：剧终展示的文案。 */
export interface DramaEnding {
  title: string;
  lines: string[];
}

export interface Drama {
  id: string;
  type: DramaType;
  title: string;
  genre: string;
  emotion_type: string;
  trigger_moment: string;
  plot_summary: string;
  characters: Character[];
  conflict_focus: string;
  card_copy: string;
  thumbnail_hint: string;
  // ending_rewrite only
  preset_reversals?: PresetReversal[];
  // inline_branch only
  nodes?: InlineNode[];
  ending?: DramaEnding;
}
