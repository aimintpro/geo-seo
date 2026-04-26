<script setup lang="ts">
useSeoMeta({
  title: '专题聚合',
  description: '技术专题内容聚合'
})

type Topic = {
  title: string
  slug: string
  gradient: string
  description: string
  tags: string[]
  views: number
  articleCount: number
}

const topics: Topic[] = [
  {
    title: 'Vue 生态',
    slug: 'vue',
    gradient: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
    description: 'Vue 3、Pinia、Nuxt 3、Composition API 等生态内容',
    tags: ['Vue3', 'Nuxt', 'Pinia'],
    views: 12580,
    articleCount: 24
  },
  {
    title: 'Go 后端',
    slug: 'golang',
    gradient: 'linear-gradient(135deg, #f093fb 0%, #f5576c 100%)',
    description: 'Go 语言、Gin 框架、微服务、云原生',
    tags: ['Go', 'Gin', '微服务'],
    views: 8960,
    articleCount: 18
  },
  {
    title: 'SEO 与 GEO',
    slug: 'seo',
    gradient: 'linear-gradient(135deg, #4facfe 0%, #00f2fe 100%)',
    description: 'SEO 技巧、结构化数据、GEO 优化指南',
    tags: ['SEO', 'GEO', '结构化数据'],
    views: 15820,
    articleCount: 32
  },
  {
    title: 'DevOps 实践',
    slug: 'devops',
    gradient: 'linear-gradient(135deg, #fa709a 0%, #fee140 100%)',
    description: 'Docker、Kubernetes、CI/CD 实践',
    tags: ['Docker', 'K8s', 'CI/CD'],
    views: 6240,
    articleCount: 15
  }
]

const formatNumber = (num: number) => {
  if (num >= 1000) {
    return (num / 1000).toFixed(1) + 'k'
  }
  return num.toString()
}
</script>

<template>
  <div class="topics-page">
    <section class="topics-header">
      <h1>专题聚合</h1>
      <p>精选优质内容专题</p>
    </section>

    <section class="topics-grid">
      <NuxtLink
        v-for="topic in topics"
        :key="topic.slug"
        :to="`/category/${topic.slug}`"
        class="topic-card"
      >
        <div class="topic-cover" :style="{ background: topic.gradient }">
          <h2>{{ topic.title }}</h2>
          <p>{{ topic.description }}</p>
        </div>
        <div class="topic-info">
          <p>{{ topic.description }}</p>
          <div class="topic-meta">
            <div class="topic-tags">
              <span v-for="tag in topic.tags" :key="tag" class="tag">{{ tag }}</span>
            </div>
            <div class="topic-stats">
              <span class="stat-item">
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/>
                  <circle cx="12" cy="12" r="3"/>
                </svg>
                {{ formatNumber(topic.views) }}
              </span>
              <span class="stat-item">
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>
                  <polyline points="14 2 14 8 20 8"/>
                  <line x1="16" y1="13" x2="8" y2="13"/>
                  <line x1="16" y1="17" x2="8" y2="17"/>
                </svg>
                {{ topic.articleCount }} 篇
              </span>
            </div>
          </div>
        </div>
      </NuxtLink>
    </section>
  </div>
</template>

<style scoped>
.topics-page {
  max-width: 1200px;
  margin: 0 auto;
  padding: 40px 24px;
}

.topics-header {
  text-align: center;
  margin-bottom: 48px;
}

.topics-header h1 {
  font-size: 32px;
  margin: 0 0 12px;
}

.topics-header p {
  color: #6b7280;
  font-size: 18px;
}

.topics-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 24px;
}

.topic-card {
  background: white;
  border-radius: 16px;
  overflow: hidden;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.05);
  transition: transform 0.2s, box-shadow 0.2s;
  text-decoration: none;
  color: inherit;
}

.topic-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 12px 24px rgba(0, 0, 0, 0.1);
}

.topic-cover {
  padding: 48px 24px;
  min-height: 180px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  color: white;
  text-align: center;
}

.topic-cover h2 {
  font-size: 24px;
  margin: 0 0 8px;
}

.topic-cover p {
  opacity: 0.9;
  font-size: 14px;
}

.topic-info {
  padding: 20px;
}

.topic-info > p {
  color: #6b7280;
  font-size: 14px;
  margin: 0 0 16px;
  line-height: 1.5;
}

.topic-meta {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.topic-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.tag {
  padding: 4px 10px;
  background: #f3f4f6;
  color: #6b7280;
  font-size: 12px;
  border-radius: 6px;
}

.topic-stats {
  display: flex;
  align-items: center;
  gap: 16px;
}

.stat-item {
  display: flex;
  align-items: center;
  gap: 4px;
  color: #9ca3af;
  font-size: 13px;
}

.stat-item svg {
  color: #d1d5db;
}

@media (max-width: 767px) {
  .topics-page {
    padding: 24px 16px;
  }

  .topics-header h1 {
    font-size: 24px;
  }

  .topics-header p {
    font-size: 14px;
  }

  .topics-grid {
    grid-template-columns: 1fr;
    gap: 16px;
  }

  .topic-cover {
    padding: 32px 20px;
    min-height: 140px;
  }

  .topic-cover h2 {
    font-size: 20px;
  }
}
</style>