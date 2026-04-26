<script setup lang="ts">
import type { HomePayload } from '../types/content'

const config = useRuntimeConfig()

useSeoMeta({
  title: '首页',
  description: '资讯门户风格博客首页，覆盖 SEO、GEO、建站教程、源码资源与运营专题。',
  keywords: '资讯博客,SEO,GEO,建站教程,资源站,Nuxt'
})

const { data } = await useAsyncData('home-payload', () => {
  return $fetch<{ code: number; data: HomePayload }>('/api/public/home')
})

const topCards = computed(() => data.value?.data.topCards ?? [])
const spotlightPosts = computed(() => data.value?.data.spotlightPosts ?? [])
const postFeed = computed(() => data.value?.data.postFeed ?? [])
const latestList = computed(() => data.value?.data.latestList ?? [])
const noticeItems = computed(() => data.value?.data.noticeItems ?? [])

const jsonLd = {
  '@context': 'https://schema.org',
  '@type': 'WebSite',
  name: config.public.siteName,
  url: config.public.siteUrl,
  description: config.public.siteDescription,
  potentialAction: {
    '@type': 'SearchAction',
    target: `${config.public.siteUrl}/search?q={search_term_string}`,
    'query-input': 'required name=search_term_string'
  }
}

useHead({
  script: [
    {
      type: 'application/ld+json',
      children: JSON.stringify(jsonLd)
    }
  ]
})
</script>

<template>
  <div class="home-page">
    <div class="home-main">
      <section class="main-content">
        <div class="section-header">
          <h2>最新文章</h2>
          <span class="section-tag">持续更新</span>
        </div>
        
        <article v-for="post in postFeed" :key="post.title" class="article-card">
          <div class="article-cover">
            <span class="article-tag">{{ post.category }}</span>
          </div>
          <div class="article-info">
            <h3>
              <NuxtLink :to="`/article/${post.slug}`">{{ post.title }}</NuxtLink>
            </h3>
            <p>{{ post.summary }}</p>
            <div class="article-meta">
              <span class="meta-item">
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/>
                  <circle cx="12" cy="12" r="3"/>
                </svg>
                {{ post.views }} 浏览
              </span>
              <span class="meta-item">
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/>
                </svg>
                {{ post.comments }} 评论
              </span>
              <span class="meta-date">{{ post.publishedAt }}</span>
            </div>
          </div>
        </article>
      </section>

      <aside class="sidebar">
        <div class="sidebar-section">
          <h3>精选推荐</h3>
          <article v-for="item in topCards" :key="item.title" class="sidebar-article">
            <span class="sidebar-badge">{{ item.tag }}</span>
            <h4>
              <NuxtLink :to="`/article/${item.articleSlug}`">{{ item.title }}</NuxtLink>
            </h4>
            <p>{{ item.excerpt }}</p>
          </article>
        </div>

        <div class="sidebar-section hot-section">
          <h3>🔥 热门文章</h3>
          <ul class="hot-list">
            <li v-for="(item, index) in spotlightPosts" :key="item.title">
              <span class="hot-num">{{ index + 1 }}</span>
              <div class="hot-info">
                <h4>
                  <NuxtLink :to="`/article/${item.articleSlug}`">{{ item.title }}</NuxtLink>
                </h4>
                <span class="hot-desc">{{ item.desc }}</span>
              </div>
            </li>
          </ul>
        </div>

        <div class="sidebar-section notice-section">
          <h3>📢 最新公告</h3>
          <ul class="notice-list">
            <li v-for="notice in noticeItems" :key="notice">{{ notice }}</li>
          </ul>
        </div>
      </aside>
    </div>
  </div>
</template>

<style scoped>
.home-page {
  padding: 24px 0;
}

.home-main {
  display: grid;
  grid-template-columns: 1fr 360px;
  gap: 28px;
}

.main-content {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.section-header {
  display: flex;
  align-items: center;
  gap: 12px;
  padding-bottom: 16px;
  border-bottom: 2px solid #f35334;
}

.section-header h2 {
  margin: 0;
  font-size: 20px;
  color: #1f2937;
}

.section-tag {
  padding: 4px 10px;
  background: linear-gradient(135deg, #ff7a18, #f35334);
  color: white;
  font-size: 12px;
  border-radius: 20px;
}

.article-card {
  display: flex;
  gap: 20px;
  padding: 20px;
  background: white;
  border: 1px solid rgba(229, 231, 235, 0.8);
  border-radius: 12px;
  transition: all 0.2s;
}

.article-card:hover {
  border-color: #fed7aa;
  box-shadow: 0 8px 24px rgba(255, 122, 24, 0.1);
  transform: translateY(-2px);
}

.article-cover {
  width: 200px;
  height: 140px;
  background: linear-gradient(135deg, #ff7a18, #f35334);
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  position: relative;
}

.article-tag {
  position: absolute;
  top: 10px;
  left: 10px;
  padding: 4px 10px;
  background: white;
  color: #f35334;
  font-size: 12px;
  font-weight: 600;
  border-radius: 6px;
}

.article-info {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.article-info h3 {
  margin: 0 0 10px;
  font-size: 17px;
}

.article-info h3 a {
  color: #1f2937;
  text-decoration: none;
  transition: color 0.2s;
}

.article-info h3 a:hover {
  color: #f35334;
}

.article-info p {
  margin: 0;
  flex: 1;
  font-size: 14px;
  color: #6b7280;
  line-height: 1.6;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.article-meta {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid #f3f4f6;
}

.meta-item {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 13px;
  color: #9ca3af;
}

.meta-date {
  font-size: 13px;
  color: #9ca3af;
  margin-left: auto;
}

.sidebar {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.sidebar-section {
  background: white;
  border: 1px solid rgba(229, 231, 235, 0.8);
  border-radius: 12px;
  padding: 20px;
}

.sidebar-section h3 {
  margin: 0 0 16px;
  font-size: 16px;
  color: #1f2937;
  padding-bottom: 12px;
  border-bottom: 1px solid #e5e7eb;
}

.sidebar-article {
  padding: 12px 0;
  border-bottom: 1px solid #f3f4f6;
}

.sidebar-article:last-child {
  border-bottom: none;
}

.sidebar-badge {
  display: inline-block;
  padding: 2px 8px;
  background: linear-gradient(135deg, #ff7a18, #f35334);
  color: white;
  font-size: 11px;
  border-radius: 4px;
  margin-bottom: 6px;
}

.sidebar-article h4 {
  margin: 0 0 6px;
  font-size: 14px;
}

.sidebar-article h4 a {
  color: #374151;
  text-decoration: none;
}

.sidebar-article h4 a:hover {
  color: #f35334;
}

.sidebar-article p {
  margin: 0;
  font-size: 12px;
  color: #9ca3af;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.hot-section {
  background: linear-gradient(135deg, #fef7ed 0%, #fff 100%);
  border-color: #fed7aa;
}

.hot-list {
  list-style: none;
  padding: 0;
  margin: 0;
}

.hot-list li {
  display: flex;
  gap: 12px;
  padding: 10px 0;
  border-bottom: 1px solid #f3f4f6;
}

.hot-list li:last-child {
  border-bottom: none;
}

.hot-num {
  width: 24px;
  height: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #ff7a18, #f35334);
  color: white;
  font-size: 12px;
  font-weight: 600;
  border-radius: 6px;
  flex-shrink: 0;
}

.hot-info {
  flex: 1;
  min-width: 0;
}

.hot-info h4 {
  margin: 0 0 4px;
  font-size: 13px;
}

.hot-info h4 a {
  color: #374151;
  text-decoration: none;
}

.hot-info h4 a:hover {
  color: #f35334;
}

.hot-desc {
  font-size: 11px;
  color: #9ca3af;
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.notice-section {
  background: linear-gradient(135deg, #fef2f2 0%, #fff 100%);
  border-color: #fecaca;
}

.notice-list {
  list-style: none;
  padding: 0;
  margin: 0;
}

.notice-list li {
  padding: 8px 0;
  font-size: 13px;
  color: #374151;
  border-bottom: 1px dashed #fecaca;
}

.notice-list li:last-child {
  border-bottom: none;
}

@media (max-width: 1023px) {
  .home-main {
    grid-template-columns: 1fr;
  }
  
  .sidebar {
    order: -1;
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 16px;
  }
  
  .hot-section {
    grid-column: span 2;
  }
}

@media (max-width: 767px) {
  .home-page {
    padding: 16px 0;
  }
  
  .article-card {
    flex-direction: column;
    padding: 14px;
  }
  
  .article-cover {
    width: 100%;
    height: 160px;
  }
  
  .article-info h3 {
    font-size: 15px;
  }
  
  .article-meta {
    flex-wrap: wrap;
    gap: 10px;
  }
  
  .meta-date {
    margin-left: 0;
    width: 100%;
  }
  
  .sidebar {
    grid-template-columns: 1fr;
  }
  
  .hot-section {
    grid-column: span 1;
  }
}
</style>