import type { APIRoute } from 'astro';

export const GET: APIRoute = async () => {
  const siteUrl = 'https://ai-nav-site.com';
  
  const staticPages = [
    { url: '/', priority: '1.0', changefreq: 'daily' },
    { url: '/blog', priority: '0.9', changefreq: 'daily' },
    { url: '/nav', priority: '0.8', changefreq: 'weekly' },
    { url: '/about', priority: '0.6', changefreq: 'monthly' },
    { url: '/search', priority: '0.5', changefreq: 'weekly' },
  ];
  
  const articles = [
    { slug: 'astro-4-guide', lastmod: '2024-01-15' },
    { slug: 'go-1-22-features', lastmod: '2024-01-10' },
    { slug: 'seo-geo-optimization', lastmod: '2024-01-05' },
  ];
  
  const categories = [
    { slug: 'frontend', lastmod: '2024-01-01' },
    { slug: 'backend', lastmod: '2024-01-01' },
    { slug: 'ai', lastmod: '2024-01-01' },
  ];
  
  let sitemap = `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`;
  
  staticPages.forEach(page => {
    sitemap += `
  <url>
    <loc>${siteUrl}${page.url}</loc>
    <priority>${page.priority}</priority>
    <changefreq>${page.changefreq}</changefreq>
  </url>`;
  });
  
  articles.forEach(article => {
    sitemap += `
  <url>
    <loc>${siteUrl}/blog/${article.slug}</loc>
    <lastmod>${article.lastmod}</lastmod>
    <priority>0.8</priority>
    <changefreq>monthly</changefreq>
  </url>`;
  });
  
  categories.forEach(category => {
    sitemap += `
  <url>
    <loc>${siteUrl}/category/${category.slug}</loc>
    <lastmod>${category.lastmod}</lastmod>
    <priority>0.7</priority>
    <changefreq>weekly</changefreq>
  </url>`;
  });
  
  sitemap += `
</urlset>`;
  
  return new Response(sitemap, {
    headers: {
      'Content-Type': 'application/xml',
    },
  });
};
