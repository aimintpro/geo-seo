package dto

type MediaDTO struct {
	ID           uint   `json:"id"`
	Filename     string `json:"filename"`
	OriginalName string `json:"original_name"`
	URL          string `json:"url"`
	MimeType     string `json:"mime_type"`
	Size         int64  `json:"size"`
	Category     string `json:"category"`
	UploaderID   uint   `json:"uploader_id"`
	CreatedAt   string `json:"created_at"`
}

type UploadRequest struct {
	Category string `json:"category"`
}

type CommentDTO struct {
	ID         uint         `json:"id"`
	ArticleID uint         `json:"article_id"`
	UserID    uint         `json:"user_id"`
	Username  string       `json:"username"`
	Nickname  string       `json:"nickname"`
	Avatar    string       `json:"avatar"`
	Content   string       `json:"content"`
	ParentID  *uint       `json:"parent_id,omitempty"`
	Status    string       `json:"status"`
	CreatedAt string       `json:"created_at"`
	Replies  []CommentDTO `json:"replies,omitempty"`
}

type CreateCommentRequest struct {
	ArticleID uint   `json:"article_id" binding:"required"`
	Content  string `json:"content" binding:"required,min=1,max=5000"`
	ParentID *uint  `json:"parent_id"`
}

type TopicDTO struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	CoverImage  string `json:"cover_image"`
	Featured    bool   `json:"featured"`
	ArticleCount int    `json:"article_count"`
	CreatedAt   string `json:"created_at"`
}

type CreateTopicRequest struct {
	Name        string `json:"name" binding:"required,min=2,max=100"`
	Slug        string `json:"slug" binding:"required,alphanumunicode"`
	Description string `json:"description"`
	CoverImage  string `json:"cover_image"`
	Featured    bool   `json:"featured"`
}

type UpdateTopicRequest struct {
	Name        string `json:"name" binding:"omitempty,min=2,max=100"`
	Description string `json:"description"`
	CoverImage  string `json:"cover_image"`
	Featured    *bool  `json:"featured"`
}

type AddArticleToTopicRequest struct {
	ArticleIDs []uint `json:"article_ids" binding:"required"`
}