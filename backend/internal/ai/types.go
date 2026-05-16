package ai

// 本文件定义 OpenAI / OpenAI 兼容代理的 REST 请求与响应结构。
//
// 兼容点：
//   - Chat Completions: 标准 OpenAI 格式，messages.content 既可以是 string，
//     也可以是 []Content（多模态）。我们用 any 类型让 JSON marshalling 兼容两者。
//   - Image Generations: 标准 OpenAI 格式 /v1/images/generations。
//     Gemini nano-banana 模型也走同一个端点（代理桥接）。

// Message 是 Chat Completions 的一条消息。
// Content 既可以是 string（纯文本），也可以是 []ContentPart（多模态）。
type Message struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

// ContentPart 是多模态消息的一个内容块。
type ContentPart struct {
	Type     string    `json:"type"`                // "text" 或 "image_url"
	Text     string    `json:"text,omitempty"`
	ImageURL *ImageURL `json:"image_url,omitempty"`
}

// ImageURL 在 vision 调用中传入图片。
// URL 可以是 http(s) 链接，也可以是 data:image/jpeg;base64,... 的 data URL。
type ImageURL struct {
	URL string `json:"url"`
}

// ChatRequest 是 /v1/chat/completions 请求体。
type ChatRequest struct {
	Model          string          `json:"model"`
	Messages       []Message       `json:"messages"`
	Temperature    float64         `json:"temperature,omitempty"`
	MaxTokens      int             `json:"max_tokens,omitempty"`
	ResponseFormat *ResponseFormat `json:"response_format,omitempty"`
}

// ResponseFormat 让模型严格输出 JSON（仅部分模型支持）。
type ResponseFormat struct {
	Type string `json:"type"` // 通常用 "json_object"
}

// ChatResponse 是 /v1/chat/completions 响应。
type ChatResponse struct {
	ID      string       `json:"id"`
	Choices []ChatChoice `json:"choices"`
	Usage   *Usage       `json:"usage,omitempty"`
}

type ChatChoice struct {
	Index        int           `json:"index"`
	Message      ChatChoiceMsg `json:"message"`
	FinishReason string        `json:"finish_reason"`
}

type ChatChoiceMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"` // 输出永远是 string
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ImageRequest 是 /v1/images/generations 请求体。
type ImageRequest struct {
	Model          string `json:"model"`
	Prompt         string `json:"prompt"`
	N              int    `json:"n,omitempty"`               // 一次生成几张
	Size           string `json:"size,omitempty"`            // 如 "1024x1024"
	ResponseFormat string `json:"response_format,omitempty"` // "b64_json" 或 "url"
}

// ImageResponse 是 /v1/images/generations 响应。
type ImageResponse struct {
	Created int64       `json:"created"`
	Data    []ImageData `json:"data"`
}

// ImageData 一张生成出来的图。URL 或 B64JSON 二选一。
type ImageData struct {
	URL     string `json:"url,omitempty"`
	B64JSON string `json:"b64_json,omitempty"`
}
