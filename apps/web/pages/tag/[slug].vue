<script setup lang="ts">
const route = useRoute()
const config = useRuntimeConfig()

const tag = computed(() => String(route.params.slug || ''))
const articles = ref<any[]>([])
const loading = ref(true)

useSeoMeta({
  title: computed(() => `#${tag.value} - 标签文章列表`),
  description: `标签 ${tag.value} 下的所有文章`
})

onMounted(async () => {
  try {
    const apiBase = config.public.apiBase || 'http://localhost:8080/api/v1'
    const response = await $fetch(`${apiBase}/public/articles`, {
      params: { page: 1, page_size: 20, status: 'published' }
    }).catch(() => null)

    if (response?.code === 200 && response?.data?.items) {
      articles.value = response.data.items.filter((a: any) => 
        a.tags?.includes(tag.value)
      )
    }
  } catch (error) {
    console.error('Failed to fetch articles:', error)
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="page-stack">
    <section class="tag-header">
      <h1># {{ tag }}</h1>
      <p>标签 {{ articles.length }} 篇文章</p>
    </section>

    <section v-if="loading" class="loading">
      加载中...
    </section>

    <section v-else-if="articles.length" class="article-list">
      <article v-for="article in articles" :key="article.id" class="article-item">
        <NuxtLink :to="`/article/${article.slug}`">
          <img v-if="article.cover_image" :src="article.cover_image" :alt="article.title" />
          <div class="article-info">
            <h2>{{ article.title }}</h2>
            <p>{{ article.excerpt || article.seo_description }}</p>
            <div class="article-meta">
              <span>{{ article.category_name }}</span>
              <span>{{ article.views }} 阅读</span>
              <span>{{ article.published_at?.split('T')[0] }}</span>
            </div>
          </div>
        </NuxtLink>
      </article>
    </section>

    <section v-else class="empty-state">
      <p>暂无标签相关文章</p>
      <NuxtLink to="/">返回首页</NuxtLink>
    </section>
  </div>
</template>

<style scoped>
.tag-header {
  text-align: center;
  padding: 40px 20px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border-radius: 16px;
  margin-bottom: 24px;
}
.tag-header h1 { margin: 0 0 8px; }
.tag-header p { margin: 0; opacity: .9; }
.loading { text-align: center; padding: 60px; color: #6b7280; }
.empty-state { text-align: center; padding: 60px; }
.empty-state p { color: #6b7280; margin-bottom: 16px; }
.empty-state a { color: #3b82f6; }
.article-list { display: flex; flex-direction: column; gap: 16px; }
.article-item a {
  display: flex;
  gap: 20px;
  padding: 20px;
  background: white;
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0,0,0,.05);
  transition: box-shadow .2s;
}
.article-item a:hover { box-shadow: 0 4px 16px rgba(0,0,0,.1); }
.article-item img {
  width: 200px;
  height: 140px;
  object-fit: cover;
  border-radius: 8px;
}
.article-info h2 { margin: 0 0 8px; font-size: 18px; }
.article-info p { color: #6b7280; margin: 0 0 12px; }
.article-meta { display: flex; gap: 16px; font-size: 13px; color: #9ca3af; }
@media (max-width: 640px) {
  .article-item a { flex-direction: column; }
  .article-item img { width: 100%; height: 200px; }
}
</style>