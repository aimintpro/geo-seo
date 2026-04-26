package dto

import "time"

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type PageResponse struct {
	Items      interface{} `json:"items"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalPages int         `json:"total_pages"`
}

type ArticleDTO struct {
	ID              uint       `json:"id"`
	Title           string     `json:"title"`
	Slug            string     `json:"slug"`
	Excerpt         string     `json:"excerpt"`
	CoverImage      string     `json:"cover_image"`
	Status          string     `json:"status"`
	PublishedAt     *time.Time `json:"published_at"`
	Views           int64      `json:"views"`
	Comments        int64      `json:"comments"`
	ReadingTime     int        `json:"reading_time"`
	SeoTitle        string     `json:"seo_title"`
	SeoDescription  string     `json:"seo_description"`
	AiSummary       string     `json:"ai_summary"`
	CategoryID      uint       `json:"category_id"`
	CategoryName    string     `json:"category_name"`
	Tags            []string   `json:"tags"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type CreateArticleRequest struct {
	Title          string   `json:"title" binding:"required"`
	Slug           string   `json:"slug" binding:"required"`
	Excerpt        string   `json:"excerpt"`
	Content        string   `json:"content" binding:"required"`
	CoverImage     string   `json:"cover_image"`
	Status         string   `json:"status"`
	SeoTitle       string   `json:"seo_title"`
	SeoDescription string   `json:"seo_description"`
	AiSummary      string   `json:"ai_summary"`
	CategoryID     uint     `json:"category_id"`
	Tags           []string `json:"tags"`
}

type UpdateArticleRequest struct {
	Title          string   `json:"title"`
	Slug           string   `json:"slug"`
	Excerpt        string   `json:"excerpt"`
	Content        string   `json:"content"`
	CoverImage     string   `json:"cover_image"`
	Status         string   `json:"status"`
	SeoTitle       string   `json:"seo_title"`
	SeoDescription string   `json:"seo_description"`
	AiSummary      string   `json:"ai_summary"`
	CategoryID     uint     `json:"category_id"`
	Tags           []string `json:"tags"`
}

type CategoryDTO struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Sort     int    `json:"sort"`
	ParentID *uint  `json:"parent_id"`
	Count    int64  `json:"count"`
}

type CreateCategoryRequest struct {
	Name     string `json:"name" binding:"required"`
	Slug     string `json:"slug" binding:"required"`
	Sort     int    `json:"sort"`
	ParentID *uint  `json:"parent_id"`
}

type UpdateCategoryRequest struct {
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Sort     int    `json:"sort"`
	ParentID *uint  `json:"parent_id"`
}

type TagDTO struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Count int64  `json:"count"`
}

type CreateTagRequest struct {
	Name string `json:"name" binding:"required"`
	Slug string `json:"slug" binding:"required"`
}

type UpdateTagRequest struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type SeoSettingsDTO struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type CreateSeoSettingsRequest struct {
	Key   string `json:"key" binding:"required"`
	Value string `json:"value" binding:"required"`
}

type RecordPageViewRequest struct {
	ArticleID uint   `json:"article_id" binding:"required"`
	UserID    uint   `json:"user_id"`
	Referrer  string `json:"referrer"`
}

type RecordSearchRequest struct {
	Keyword string `json:"keyword" binding:"required"`
	Results int    `json:"results"`
}

type TopSearchDTO struct {
	Keyword string `json:"keyword"`
	Count   int64  `json:"count"`
}

type TopArticleDTO struct {
	ID    uint   `json:"id"`
	Title string `json:"title"`
	Views int64  `json:"views"`
}

type SiteStatsDTO struct {
	TotalArticles     int64 `json:"total_articles"`
	PublishedArticles int64 `json:"published_articles"`
	DraftArticles     int64 `json:"draft_articles"`
	TotalViews        int64 `json:"total_views"`
	TotalCategories    int64 `json:"total_categories"`
	TotalTags         int64 `json:"total_tags"`
	TotalUsers        int64 `json:"total_users"`
	TotalPageViews    int64 `json:"total_page_views"`
	TotalSearches     int64 `json:"total_searches"`
}

type DailyStatsDTO struct {
	Date         string `json:"date"`
	PageViews    int64  `json:"page_views"`
	NewArticles  int64  `json:"new_articles"`
}

type SourceStatsDTO struct {
	Source string `json:"source"`
	Count  int64  `json:"count"`
}

type AnalyticsSummaryDTO struct {
	SiteStats     SiteStatsDTO      `json:"site_stats"`
	TopArticles   []TopArticleDTO   `json:"top_articles"`
	TopSearches   []TopSearchDTO     `json:"top_searches"`
	DailyStats    []DailyStatsDTO    `json:"daily_stats"`
	SourceStats   []SourceStatsDTO   `json:"source_stats"`
}