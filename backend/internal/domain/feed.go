package domain

// AICard 表示挂载在某条信息流上的"命运逆转卡"。
// MVP 阶段只需要关联 drama_id，前端拿到后再单独 fetch 详情。
type AICard struct {
	DramaID string `json:"drama_id"`
}

// FeedItem 是信息流中的一条内容。
// MVP 仅支持 video 类型。
type FeedItem struct {
	ID            string  `json:"id"`
	Type          string  `json:"type"` // 目前固定 "video"
	VideoFilename string  `json:"video_filename"`
	Title         string  `json:"title"`
	Author        string  `json:"author"`
	Description   string  `json:"description"`
	AvatarURL     string  `json:"avatar_url,omitempty"`
	LikeCount     int     `json:"like_count"`
	CommentCount  int     `json:"comment_count"`
	ShareCount    int     `json:"share_count"`
	AICard        *AICard `json:"ai_card,omitempty"` // 可选：挂载逆转卡
}

// Feed 是返回给前端的信息流容器。
type Feed struct {
	Items []FeedItem `json:"items"`
}
