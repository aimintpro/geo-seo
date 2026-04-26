import type { APIRoute } from 'astro';

export const GET: APIRoute = async () => {
  const siteUrl = 'https://ai-nav-site.com';
  const siteName = 'AI Nav Site';
  const siteDescription = 'Your AI Tools Navigation Hub';
  
  const articles = [
    {
      title: 'Astro 4.0 完全指南',
      slug: 'astro-4-guide',
      excerpt: '探索 Astro 4.0 的新特性和最佳实践，帮助你构建更快、更高效的网站。',
      publishedAt: new Date('2024-01-15'),
      author: 'Admin'
    },
    {
      title: 'Go 1.22 新特性解析',
      slug: 'go-1-22-features',
      excerpt: '深入了解 Go 1.22 带来的新特性和性能提升。',
      publishedAt: new Date('2024-01-10'),
      author: 'Admin'
    },
    {
      title: 'SEO 和 GEO 优化完全指南',
      slug: 'seo-geo-optimization',
      excerpt: '掌握 SEO 和 GEO（AI 优化）技巧。',
      publishedAt: new Date('2024-01-05'),
      author: 'Admin'
    }
  ];
  
  let rss = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom">
  <channel>
    <title>${siteName}</title>
    <description>${siteDescription}</description>
    <link>${siteUrl}</link>
    <atom:link href="${siteUrl}/rss.xml" rel="self" type="application/rss+xml"/>
    <language>zh-CN</language>
    <lastBuildDate>${new Date().toUTCString()}</lastBuildDate>
    <generator>Astro</generator>`;
  
  articles.forEach(article => {
    rss += `
    <item>
      <title><![CDATA[${article.title}]]></title>
      <description><![CDATA[${article.excerpt}]]></description>
      <link>${siteUrl}/blog/${article.slug}</link>
      <guid isPermaLink="true">${siteUrl}/blog/${article.slug}</guid>
      <pubDate>${new Date(article.publishedAt).toUTCString()}</pubDate>
      <author>${article.author}</author>
    </item>`;
  });
  
  rss += `
  </channel>
</rss>`;
  
  return new Response(rss, {
    headers: {
      'Content-Type': 'application/rss+xml',
    },
  });
};
