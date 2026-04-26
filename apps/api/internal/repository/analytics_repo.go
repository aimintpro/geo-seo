package repository

import (
	"blog-api/internal/dto"
	"blog-api/internal/model"
	"time"

	"gorm.io/gorm"
)

type AnalyticsRepository struct {
	*Repository
}

func NewAnalyticsRepository(db *gorm.DB) *AnalyticsRepository {
	return &AnalyticsRepository{NewRepository(db)}
}

func (r *AnalyticsRepository) RecordPageView(articleID uint, userID uint, ip, ua, referrer string) error {
	pageView := &model.PageView{
		ArticleID: articleID,
		UserID:    userID,
		IP:        ip,
		UA:        ua,
		Referrer:  referrer,
	}
	return r.DB().Create(pageView).Error
}

func (r *AnalyticsRepository) IncrementArticleViews(articleID uint) error {
	return r.DB().Model(&model.Article{}).Where("id = ?", articleID).
		UpdateColumn("views", gorm.Expr("views + ?", 1)).Error
}

func (r *AnalyticsRepository) GetArticleViews(articleID uint) (int64, error) {
	var article model.Article
	err := r.DB().Select("views").First(&article, articleID).Error
	if err != nil {
		return 0, err
	}
	return article.Views, nil
}

func (r *AnalyticsRepository) GetArticlePVStats(articleID uint, startTime, endTime time.Time) (int64, error) {
	var count int64
	err := r.DB().Model(&model.PageView{}).
		Where("article_id = ? AND created_at BETWEEN ? AND ?", articleID, startTime, endTime).
		Count(&count).Error
	return count, err
}

func (r *AnalyticsRepository) GetArticleUVStats(articleID uint, startTime, endTime time.Time) (int64, error) {
	var count int64
	err := r.DB().Model(&model.PageView{}).
		Where("article_id = ? AND created_at BETWEEN ? AND ? AND user_id > 0", articleID, startTime, endTime).
		Distinct("user_id").
		Count(&count).Error
	return count, err
}

func (r *AnalyticsRepository) RecordSearch(userID uint, keyword string, results int) error {
	searchLog := &model.SearchLog{
		UserID:  userID,
		Keyword: keyword,
		Results: results,
	}
	return r.DB().Create(searchLog).Error
}

func (r *AnalyticsRepository) GetTopSearches(limit int) ([]dto.TopSearchDTO, error) {
	type Result struct {
		Keyword string
		Count   int64
	}
	var results []Result
	err := r.DB().Model(&model.SearchLog{}).
		Select("keyword, COUNT(*) as count").
		Group("keyword").
		Order("count DESC").
		Limit(limit).
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	items := make([]dto.TopSearchDTO, len(results))
	for i, r := range results {
		items[i] = dto.TopSearchDTO{
			Keyword: r.Keyword,
			Count:   r.Count,
		}
	}
	return items, nil
}

func (r *AnalyticsRepository) GetTopArticles(limit int) ([]dto.TopArticleDTO, error) {
	type Result struct {
		ID     uint
		Title  string
		Views  int64
	}
	var results []Result
	err := r.DB().Model(&model.Article{}).
		Select("id, title, views").
		Where("status = ?", "published").
		Order("views DESC").
		Limit(limit).
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	items := make([]dto.TopArticleDTO, len(results))
	for i, r := range results {
		items[i] = dto.TopArticleDTO{
			ID:    r.ID,
			Title: r.Title,
			Views: r.Views,
		}
	}
	return items, nil
}

func (r *AnalyticsRepository) GetSiteStats() (dto.SiteStatsDTO, error) {
	var stats dto.SiteStatsDTO

	r.DB().Model(&model.Article{}).Count(&stats.TotalArticles)

	var publishedCount int64
	r.DB().Model(&model.Article{}).Where("status = ?", "published").Count(&publishedCount)
	stats.PublishedArticles = publishedCount

	var draftCount int64
	r.DB().Model(&model.Article{}).Where("status = ?", "draft").Count(&draftCount)
	stats.DraftArticles = draftCount

	var totalViews int64
	r.DB().Model(&model.Article{}).Select("COALESCE(SUM(views), 0)").Row().Scan(&totalViews)
	stats.TotalViews = totalViews

	r.DB().Model(&model.Category{}).Count(&stats.TotalCategories)
	r.DB().Model(&model.Tag{}).Count(&stats.TotalTags)
	r.DB().Model(&model.User{}).Count(&stats.TotalUsers)

	r.DB().Model(&model.PageView{}).Count(&stats.TotalPageViews)

	r.DB().Model(&model.SearchLog{}).Count(&stats.TotalSearches)

	return stats, nil
}

func (r *AnalyticsRepository) GetDailyStats(days int) ([]dto.DailyStatsDTO, error) {
	type Result struct {
		Date       time.Time
		PV         int64
		Articles   int64
	}
	var results []Result
	err := r.DB().Model(&model.PageView{}).
		Select("DATE(created_at) as date, COUNT(*) as pv, 0 as articles").
		Where("created_at >= ?", time.Now().AddDate(0, 0, -days)).
		Group("DATE(created_at)").
		Order("date DESC").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	items := make([]dto.DailyStatsDTO, len(results))
	for i, r := range results {
		items[i] = dto.DailyStatsDTO{
			Date:       r.Date.Format("2006-01-02"),
			PageViews:  r.PV,
			NewArticles: r.Articles,
		}
	}
	return items, nil
}

func (r *AnalyticsRepository) GetSourceStats() ([]dto.SourceStatsDTO, error) {
	type Result struct {
		Referrer string
		Count   int64
	}
	var results []Result
	err := r.DB().Model(&model.PageView{}).
		Select("COALESCE(NULLIF(referrer, ''), 'direct') as referrer, COUNT(*) as count").
		Group("referrer").
		Order("count DESC").
		Limit(10).
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	items := make([]dto.SourceStatsDTO, len(results))
	for i, r := range results {
		items[i] = dto.SourceStatsDTO{
			Source: r.Referrer,
			Count:  r.Count,
		}
	}
	return items, nil
}