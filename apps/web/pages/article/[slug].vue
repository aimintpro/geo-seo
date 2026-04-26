<script setup lang="ts">
import type { ArticleDetail } from '../../types/content'

const route = useRoute()
const config = useRuntimeConfig()
const slug = computed(() => String(route.params.slug || ''))

const { data, error } = await useAsyncData(`article-${slug.value}`, () => {
  return $fetch<{ code: number; data: ArticleDetail }>(`/api/public/articles/${slug.value}`)
})

if (error.value) {
  throw createError({ statusCode: 404, statusMessage: '文章不存在' })
}

const article = computed(() => data.value?.data)

useSeoMeta({
  title: () => article.value?.title || '文章详情',
  description: () => article.value?.summary || config.public.siteDescription,
  keywords: () => (article.value?.tags || []).join(',')
})

const articleJsonLd = computed(() => {
  if (!article.value) return null

  return {
    '@context': 'https://schema.org',
    '@type': 'Article',
    headline: article.value.title,
    description: article.value.summary,
    image: article.value.cover,
    author: {
      '@type': 'Person',
      name: article.value.author
    },
    datePublished: article.value.publishedAt,
    dateModified: article.value.updatedAt,
    mainEntityOfPage: `${config.public.siteUrl}/article/${article.value.slug}`
  }
})

const faqJsonLd = computed(() => {
  if (!article.value?.faq?.length) return null

  return {
    '@context': 'https://schema.org',
    '@type': 'FAQPage',
    mainEntity: article.value.faq.map((item) => ({
      '@type': 'Question',
      name: item.question,
      acceptedAnswer: {
        '@type': 'Answer',
        text: item.answer
      }
    }))
  }
})

useHead({
  script: computed(() => {
    const scripts = []
    if (articleJsonLd.value) {
      scripts.push({
        type: 'application/ld+json',
        children: JSON.stringify(articleJsonLd.value)
      })
    }
    if (faqJsonLd.value) {
      scripts.push({
        type: 'application/ld+json',
        children: JSON.stringify(faqJsonLd.value)
      })
    }

    return scripts
  })
})
</script>

<template>
  <article v-if="article" class="article-shell">
    <nav class="article-breadcrumb">
      <NuxtLink to="/" class="breadcrumb-item">首页</NuxtLink>
      <span class="breadcrumb-separator">/</span>
      <NuxtLink :to="`/category/${article.categorySlug}`" class="breadcrumb-item">{{ article.category }}</NuxtLink>
      <span class="breadcrumb-separator">/</span>
      <span class="breadcrumb-current">{{ article.title }}</span>
    </nav>

    <header class="article-header">
      <span class="article-category">{{ article.category }}</span>
      <h1>{{ article.title }}</h1>
      <p>{{ article.summary }}</p>
      <div class="article-meta">
        <span>作者：{{ article.author }}</span>
        <span>发布时间：{{ article.publishedAt }}</span>
        <span>更新时间：{{ article.updatedAt }}</span>
        <span>阅读时长：{{ article.readingTime }}</span>
        <span>浏览：{{ article.views }}</span>
      </div>
    </header>

    <div class="article-cover-wrap">
      <img :src="article.cover" :alt="article.title" class="article-cover">
    </div>

    <section class="article-content">
      <p v-for="(paragraph, idx) in article.content" :key="idx">{{ paragraph }}</p>
    </section>

    <section class="article-tags">
      <span v-for="tag in article.tags" :key="tag"># {{ tag }}</span>
    </section>

    <section v-if="article.faq.length" class="article-faq">
      <h2>常见问题</h2>
      <div v-for="item in article.faq" :key="item.question" class="faq-item">
        <h3>{{ item.question }}</h3>
        <p>{{ item.answer }}</p>
      </div>
    </section>

    <CommentSection :article-slug="article.slug" />
  </article>
</template>
