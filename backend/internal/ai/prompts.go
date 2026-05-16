package ai

// 本文件集中存放所有 Prompt 模板，便于调教与版本对比。
//
// 三类 Prompt：
//   - VisionSystemPrompt + VisionUserTemplate：看视频帧 → 输出 Drama 结构
//   - ScriptSystemPrompt + ScriptUserTemplate：根据 preset 写剧本 → 输出 LLMOutput
//   - ImagePromptSuffix：图片生成提示后缀，统一画风

// VisionSystemPrompt：视觉理解的系统指令。
const VisionSystemPrompt = `你是一个专业的短视频内容理解助手，擅长把视频画面翻译成结构化剧情数据。

输出要求：
1. 严格输出 JSON，不要任何额外说明、不要 markdown 代码块
2. 所有字符串字段必须是简体中文
3. 设计的 3 个"逆转方向"必须**走向差异化**（例如：硬刚反派 / 揭穿真相 / 给主角光明结局）
4. card_copy 要 ≤20 字、口语化、能激起情绪`

// VisionUserTemplate：视觉理解的 User 消息模板。
// 实际调用时把 {{filename}} 替换为视频文件名，便于模型推测题材。
const VisionUserTemplate = `下面是视频「{{filename}}」的几帧关键截图，按时间顺序排列。
请基于这些帧 + 你对该作品的先验知识（如果识别得出），分析剧情并设计 3 个"爽文逆转方向"。

输出严格遵守以下 JSON schema：

{
  "title": "≤10 字的剧情标题（不一定是原作名）",
  "genre": "题材类型，如 都市情感 / 玄幻 / 古装 / 校园 等",
  "emotion_type": "愤怒 / 憋屈 / 心疼 / 意难平 / 惊吓 其中之一",
  "trigger_moment": "观众刷到这一刻的情绪锚点（≤30 字）",
  "plot_summary": "100-180 字的剧情摘要，要写清当前冲突",
  "characters": [
    {"name": "...", "role": "主角/反派/配角/...", "trait": "≤15 字的人物特征"}
  ],
  "conflict_focus": "核心矛盾点 ≤30 字",
  "card_copy": "信息流卡片正文 ≤20 字，要勾人",
  "thumbnail_hint": "缩略图视觉描述 ≤30 字",
  "preset_reversals": [
    {"id": "preset_01", "label": "≤5 字按钮文案", "intent": "≤30 字描述这个逆转走向"},
    {"id": "preset_02", "label": "...", "intent": "..."},
    {"id": "preset_03", "label": "...", "intent": "..."}
  ]
}`

// ScriptSystemPrompt：剧本生成的系统指令。
const ScriptSystemPrompt = `你是一位"平行宇宙编剧"——擅长把短剧/动漫的剧情改写成观众期待的爽文走向，并以 4 格连环画的形式输出。

风格要求：
1. 节奏：起 → 承 → 转 → 合，最后一格必须给到"爽点"
2. 旁白要有网感、口语化，避免说教
3. 画面要"出片"，每格构图明确（近景/全景/特写/远景搭配）
4. 人物在 4 格中保持视觉一致性：每格的 image_prompt 都要重复人物关键特征

输出要求：
- 严格 JSON，不要 markdown 代码块、不要任何解释文字
- **关键约束：JSON 字符串值内绝对禁止使用英文双引号。引用中文短语必须用「」（全角直角引号）包裹。**
  错误写法（会破坏 JSON）：
    "image_prompt": "卷轴上写着\"废物\"二字"
    "image_prompt": "卷轴上写着"废物"二字"
  正确写法：
    "image_prompt": "卷轴上写着「废物」二字"
- 所有中文都用简体`

// ScriptUserTemplate：剧本生成的 User 消息模板。
// 占位符：{{plot_summary}} {{characters}} {{conflict_focus}} {{preset_label}} {{preset_intent}}
const ScriptUserTemplate = `【原剧情】
{{plot_summary}}

【人物】
{{characters}}

【核心冲突】
{{conflict_focus}}

【用户选择的逆转方向】
按钮文案：{{preset_label}}
具体意图：{{preset_intent}}

请基于以上信息生成 4 格连环画剧本。

输出 JSON schema：
{
  "parallel_title": "平行宇宙标题 ≤8 字，戏剧感强",
  "scenes": [
    {
      "index": 1,
      "image_prompt": "画面描述 80-120 字，含人物外貌/表情/动作/构图/光影",
      "narration": "旁白 ≤25 字"
    },
    {"index": 2, "image_prompt": "...", "narration": "..."},
    {"index": 3, "image_prompt": "...", "narration": "..."},
    {"index": 4, "image_prompt": "...", "narration": "..."}
  ],
  "share_hook": "分享引导文案 ≤20 字",
  "shuang_score": 1-10 的整数，自评爽度
}`

// ImagePromptSuffix：所有 image_prompt 拼接的风格统一后缀，保证 12 张图视觉一致。
const ImagePromptSuffix = "，手绘漫画风格，电影感分镜构图，鲜明色彩，高质量插画，叙事感强"

// VideoPromptSuffix：视频生成时附加的镜头/动效指令，把静态 prompt 转成 4 秒动态描述。
//
// 设计思路：image_prompt 描述的是一帧画面，sora-2 需要时间维度的指令。
// 这里通过 suffix 注入「缓慢推镜」「角色细腻动作」「光影流动」三类时序信息，
// 不重写 prompt 主体，保留剧本设计的构图意图。
//
// ⚠️ 此版本面向 **动漫/玄幻题材**（斗破苍穹 ending_rewrite），含 anime style。
// 真人题材请用 VideoPromptSuffixLive。
const VideoPromptSuffix = "，电影级 4 秒长镜头，缓慢推镜+轻微角度变化，角色细腻动作（呼吸起伏、眼神流转、衣袂飘动），氛围光影动态流动，anime cinematic style，dramatic atmosphere"

// VideoPromptSuffixLive：真人现代短剧版的视频后缀。
//
// 用于 inline_branch 类型（例如「短剧」02-xiaju）：演员、室内、自然光感。
// 严格避开 anime/cartoon/illustration 等会触发动漫风格的关键词，
// 转而强调「真人演员」「现代影视拍摄」「自然表演」。
const VideoPromptSuffixLive = "，电影级 4 秒长镜头，真人演员实拍，写实风格，自然表情过渡（呼吸起伏/微表情/眼神流转），室内戏剧光影动态流动，现代中国都市短剧影视质感，cinematic live-action shot，photorealistic，NOT anime NOT cartoon NOT illustration"
