package seo

import (
	"time"

	"gorm.io/gorm"
)

type SeoService struct {
	db  *gorm.DB
	cfg *SeoConfig
}

type SeoConfig struct {
	SiteUrl         string
	SiteName        string
	SiteDescription string
	DefaultChangefreq string
	DefaultPriority float64
}

func NewSeoService(db *gorm.DB, cfg SeoConfig) *SeoService {
	if cfg.DefaultChangefreq == "" {
		cfg.DefaultChangefreq = "weekly"
	}
	if cfg.DefaultPriority == 0 {
		cfg.DefaultPriority = 0.7
	}
	return &SeoService{db: db, cfg: &cfg}
}

func (s *SeoService) GenerateSitemap() (string, error) {
	urls, err := s.collectUrls()
	if err != nil {
		return "", err
	}

	sitemap := `<?xml version="1.0" encoding="UTF-8"?>`
	sitemap += "\n<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">"

	for _, url := range urls {
		sitemap += "\n  <url>"
		sitemap += "\n    <loc>" + url.Loc + "</loc>"
		if !url.Lastmod.IsZero() {
			sitemap += "\n    <lastmod>" + url.Lastmod.Format("2006-01-02") + "</lastmod>"
		}
		sitemap += "\n    <changefreq>" + url.Changefreq + "</changefreq>"
		sitemap += "\n    <priority>" + formatFloat(url.Priority) + "</priority>"
		sitemap += "\n  </url>"
	}

	sitemap += "\n</urlset>"
	return sitemap, nil
}

type SitemapUrl struct {
	Loc        string
	Lastmod    time.Time
	Changefreq string
	Priority   float64
}

func (s *SeoService) collectUrls() ([]SitemapUrl, error) {
	var urls []SitemapUrl

	urls = append(urls, SitemapUrl{
		Loc:        s.cfg.SiteUrl + "/",
		Lastmod:    time.Now(),
		Changefreq: "daily",
		Priority:   1.0,
	})

	type Article struct {
		Slug        string
		UpdatedAt   time.Time
		PublishedAt *time.Time
	}
	var articles []Article
	if err := s.db.Table("articles").Where("status = ?", "published").
		Select("slug, updated_at, published_at").Find(&articles).Error; err != nil {
		return urls, err
	}
	for _, a := range articles {
		lastmod := a.UpdatedAt
		if !a.PublishedAt.IsZero() && a.PublishedAt.Before(lastmod) {
			lastmod = *a.PublishedAt
		}
		urls = append(urls, SitemapUrl{
			Loc:        s.cfg.SiteUrl + "/article/" + a.Slug,
			Lastmod:    lastmod,
			Changefreq: s.cfg.DefaultChangefreq,
			Priority:   s.cfg.DefaultPriority,
		})
	}

	type Category struct {
		Slug      string
		UpdatedAt time.Time
	}
	var categories []Category
	if err := s.db.Table("categories").Select("slug, updated_at").Find(&categories).Error; err == nil {
		for _, c := range categories {
			urls = append(urls, SitemapUrl{
				Loc:        s.cfg.SiteUrl + "/category/" + c.Slug,
				Lastmod:    c.UpdatedAt,
				Changefreq: "weekly",
				Priority:   0.8,
			})
		}
	}

	urls = append(urls, SitemapUrl{
		Loc:        s.cfg.SiteUrl + "/topic/",
		Lastmod:    time.Now(),
		Changefreq: "weekly",
		Priority:   0.7,
	})

	urls = append(urls, SitemapUrl{
		Loc:        s.cfg.SiteUrl + "/search/",
		Lastmod:    time.Now(),
		Changefreq: "weekly",
		Priority:   0.6,
	})

	urls = append(urls, SitemapUrl{
		Loc:        s.cfg.SiteUrl + "/about/",
		Lastmod:    time.Now(),
		Changefreq: "monthly",
		Priority:   0.5,
	})

	return urls, nil
}

func (s *SeoService) GenerateRobotsTxt() string {
	return `User-agent: *
Allow: /
Disallow: /admin/
Disallow: /api/
Disallow: /_nuxt/
Disallow: /*.json$
Disallow: /*.xml$

# Sitemap
Sitemap: ` + s.cfg.SiteUrl + `/sitemap.xml

# Crawl-delay
Crawl-delay: 1`
}

func (s *SeoService) GenerateRSS() (string, error) {
	type Article struct {
		Title      string
		Slug       string
		Excerpt    string
		UpdatedAt  time.Time
		PublishedAt *time.Time
	}
	var articles []Article
	if err := s.db.Table("articles").Where("status = ?", "published").
		Select("title, slug, excerpt, updated_at, published_at").
		Order("published_at DESC").Limit(20).Find(&articles).Error; err != nil {
		return "", err
	}

	rss := `<?xml version="1.0" encoding="UTF-8"?>`
	rss += "\n<rss version=\"2.0\" xmlns:atom=\"http://www.w3.org/2005/Atom\">"
	rss += "\n  <channel>"
	rss += "\n    <title>" + xmlEscape(s.cfg.SiteName) + "</title>"
	rss += "\n    <link>" + s.cfg.SiteUrl + "</link>"
	rss += "\n    <description>" + xmlEscape(s.cfg.SiteDescription) + "</description>"
	rss += "\n    <language>zh-CN</language>"
	rss += "\n    <lastBuildDate>" + time.Now().Format(time.RFC1123Z) + "</lastBuildDate>"
	rss += "\n    <atom:link href=\"" + s.cfg.SiteUrl + "/rss.xml\" rel=\"self\" type=\"application/rss+xml\" />"

	for _, a := range articles {
		pubDate := a.UpdatedAt
		if a.PublishedAt != nil {
			pubDate = *a.PublishedAt
		}

		rss += "\n    <item>"
		rss += "\n      <title>" + xmlEscape(a.Title) + "</title>"
		rss += "\n      <link>" + s.cfg.SiteUrl + "/article/" + a.Slug + "</link>"
		rss += "\n      <guid isPermaLink=\"true\">" + s.cfg.SiteUrl + "/article/" + a.Slug + "</guid>"
		if a.Excerpt != "" {
			rss += "\n      <description>" + xmlEscape(a.Excerpt) + "</description>"
		}
		rss += "\n      <pubDate>" + pubDate.Format(time.RFC1123Z) + "</pubDate>"
		rss += "\n    </item>"
	}

	rss += "\n  </channel>"
	rss += "\n</rss>"
	return rss, nil
}

func formatFloat(f float64) string {
	return string(rune('0'+int(f))) + ".0"
}

func xmlEscape(s string) string {
	result := make([]byte, 0, len(s)*2)
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '<':
			result = append(result, '&', 'l', 't', ';')
		case '>':
			result = append(result, '&', 'g', 't', ';')
		case '&':
			result = append(result, '&', 'a', 'm', 'p', ';')
		case '"':
			result = append(result, '&', 'q', 'u', 'o', 't', ';')
		case '\'':
			result = append(result, '&', 'a', 'p', 'o', 's', ';')
		default:
			result = append(result, s[i])
		}
	}
	return string(result)
}