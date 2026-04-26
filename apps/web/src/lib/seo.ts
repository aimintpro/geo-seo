export interface SEOConfig {
  title: string;
  description: string;
  keywords?: string[];
  author?: string;
  ogImage?: string;
  canonicalURL?: string;
  type?: 'website' | 'article';
  publishedTime?: Date;
  modifiedTime?: Date;
}

export function generateMetaTags(config: SEOConfig): Record<string, string> {
  const siteName = 'AI Nav Site';
  const defaultDescription = '探索最新的人工智能工具和资源导航平台';
  
  const meta: Record<string, string> = {
    'title': config.title,
    'description': config.description || defaultDescription,
    'og:title': `${config.title} | ${siteName}`,
    'og:description': config.description || defaultDescription,
    'og:type': config.type || 'website',
    'og:url': config.canonicalURL || '',
    'og:site_name': siteName,
    'twitter:card': 'summary_large_image',
    'twitter:title': `${config.title} | ${siteName}`,
    'twitter:description': config.description || defaultDescription,
  };
  
  if (config.ogImage) {
    meta['og:image'] = config.ogImage;
    meta['twitter:image'] = config.ogImage;
  }
  
  if (config.keywords && config.keywords.length > 0) {
    meta['keywords'] = config.keywords.join(', ');
  }
  
  if (config.author) {
    meta['article:author'] = config.author;
  }
  
  if (config.publishedTime) {
    meta['article:published_time'] = config.publishedTime.toISOString();
  }
  
  if (config.modifiedTime) {
    meta['article:modified_time'] = config.modifiedTime.toISOString();
  }
  
  return meta;
}

export function generateCanonicalURL(baseURL: string, path: string): string {
  return `${baseURL.replace(/\/$/, '')}${path}`;
}

export function slugify(text: string): string {
  return text
    .toLowerCase()
    .trim()
    .replace(/[^\w\s-]/g, '')
    .replace(/[\s_-]+/g, '-')
    .replace(/^-+|-+$/g, '');
}

export function truncate(text: string, maxLength: number): string {
  if (text.length <= maxLength) return text;
  return text.slice(0, maxLength).trim() + '...';
}

export function formatDate(date: Date | string, locale: string = 'zh-CN'): string {
  const d = typeof date === 'string' ? new Date(date) : date;
  return d.toLocaleDateString(locale, {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
  });
}

export function estimateReadingTime(content: string, wordsPerMinute: number = 200): number {
  const words = content.trim().split(/\s+/).length;
  return Math.ceil(words / wordsPerMinute);
}

export function generateExcerpt(content: string, maxLength: number = 160): string {
  const plainText = content
    .replace(/<[^>]*>/g, '')
    .replace(/\s+/g, ' ')
    .trim();
  return truncate(plainText, maxLength);
}
