<script setup lang="ts">
import { ref, computed, watch } from 'vue'

const route = useRoute()
const config = useRuntimeConfig()

const keyword = ref(String(route.query.q || ''))
const searching = ref(false)
const results = ref<any[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = 10

useSeoMeta({
  title: computed(() => keyword.value ? `搜索: ${keyword.value}` : '搜索'),
  description: '搜索文章、专题和站点公告。'
})

const fetchResults = async () => {
  if (!keyword.value.trim()) {
    results.value = []
    total.value = 0
    return
  }

  searching.value = true
  try {
    const apiBase = config.public.apiBase || 'http://localhost:8080/api/v1'
    const response = await $fetch(`${apiBase}/public/articles`, {
      params: {
        page: currentPage.value,
        page_size: pageSize,
        search: keyword.value,
        status: 'published'
      }
    })

    if (response.code === 200 && response.data) {
      results.value = response.data.items || []
      total.value = response.data.total || 0
    }
  } catch (error) {
    console.error('Search failed:', error)
    results.value = []
  } finally {
    searching.value = false
  }
}

const handleSearch = () => {
  currentPage.value = 1
  fetchResults()
}

watch(keyword, (newVal) => {
  if (newVal.length >= 2) {
    fetchResults()
  }
})

const totalPages = computed(() => Math.ceil(total.value / pageSize))
const hasResults = computed(() => results.value.length > 0)
</script>

<template>
  <div class="page-stack">
    <section class="panel-card search-header">
      <h1>站内搜索</h1>
      <div class="search-bar">
        <input
          v-model="keyword"
          type="text"
          placeholder="输入关键词，如 SEO / GEO / Vue / Go"
          @keyup.enter="handleSearch"
        />
        <button @click="handleSearch" :disabled="searching">
          {{ searching ? '搜索中...' : '搜索' }}
        </button>
      </div>
    </section>

    <section v-if="keyword" class="panel-card">
      <div class="results-header">
        <h2>搜索结果</h2>
        <span class="results-count" v-if="total > 0">
          找到 {{ total }} 个结果
        </span>
      </div>

      <div v-if="searching" class="loading">
        搜索中...
      </div>

      <div v-else-if="hasResults" class="results-list">
        <article v-for="item in results" :key="item.id" class="result-item">
          <NuxtLink :to="`/article/${item.slug}`" class="result-title">
            {{ item.title }}
          </NuxtLink>
          <p class="result-excerpt">{{ item.excerpt || item.seo_description || '暂无摘要' }}</p>
          <div class="result-meta">
            <span>{{ item.category_name || '未分类' }}</span>
            <span>{{ item.views || 0 }} 阅读</span>
            <span>{{ item.published_at?.split('T')[0] }}</span>
          </div>
        </article>
      </div>

      <div v-else class="no-results">
        <p>未找到与 "{{ keyword }}" 相关的文章</p>
        <p class="suggestions">
          建议：尝试使用更通用的关键词，或浏览分类页面
        </p>
      </div>

      <div v-if="totalPages > 1" class="pagination">
        <button
          :disabled="currentPage === 1"
          @click="currentPage--; fetchResults()"
        >
          上一页
        </button>
        <span>第 {{ currentPage }} / {{ totalPages }} 页</span>
        <button
          :disabled="currentPage === totalPages"
          @click="currentPage++; fetchResults()"
        >
          下一页
        </button>
      </div>
    </section>

    <section v-else class="panel-card suggestions-section">
      <h2>热门搜索</h2>
      <div class="hot-topics">
        <button
          v-for="topic in ['SEO', 'GEO', 'Vue', 'Nuxt', 'Go', 'Docker', 'TypeScript']"
          :key="topic"
          @click="keyword = topic; fetchResults()"
        >
          {{ topic }}
        </button>
      </div>
    </section>
  </div>
</template>

<style scoped>
.search-header {
  text-align: center;
  padding: 40px 20px;
}

.search-header h1 {
  margin: 0 0 24px;
  font-size: 28px;
}

.search-bar {
  display: flex;
  max-width: 600px;
  margin: 0 auto;
  gap: 12px;
}

.search-bar input {
  flex: 1;
  padding: 14px 20px;
  border: 2px solid #e5e7eb;
  border-radius: 12px;
  font-size: 16px;
  transition: border-color 0.2s;
}

.search-bar input:focus {
  outline: none;
  border-color: #3b82f6;
}

.search-bar button {
  padding: 14px 28px;
  background: linear-gradient(135deg, #ff7a18, #f35334);
  color: white;
  border: none;
  border-radius: 12px;
  font-size: 16px;
  font-weight: 600;
  cursor: pointer;
  transition: opacity 0.2s;
}

.search-bar button:hover:not(:disabled) {
  opacity: 0.9;
}

.search-bar button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.results-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.results-count {
  color: #6b7280;
}

.loading {
  text-align: center;
  padding: 40px;
  color: #6b7280;
}

.results-list {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.result-item {
  padding: 20px;
  background: #f9fafb;
  border-radius: 12px;
  transition: box-shadow 0.2s;
}

.result-item:hover {
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.result-title {
  font-size: 18px;
  font-weight: 600;
  color: #1f2937;
  text-decoration: none;
}

.result-title:hover {
  color: #3b82f6;
}

.result-excerpt {
  margin: 8px 0;
  color: #6b7280;
  line-height: 1.6;
}

.result-meta {
  display: flex;
  gap: 16px;
  font-size: 13px;
  color: #9ca3af;
}

.no-results {
  text-align: center;
  padding: 60px 20px;
}

.suggestions {
  color: #9ca3af;
  font-size: 14px;
  margin-top: 12px;
}

.pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 16px;
  margin-top: 32px;
}

.pagination button {
  padding: 8px 16px;
  background: white;
  border: 1px solid #d1d5db;
  border-radius: 8px;
  cursor: pointer;
}

.pagination button:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.suggestions-section {
  text-align: center;
}

.hot-topics {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  justify-content: center;
  margin-top: 20px;
}

.hot-topics button {
  padding: 8px 20px;
  background: #f3f4f6;
  border: 1px solid #e5e7eb;
  border-radius: 20px;
  cursor: pointer;
  transition: all 0.2s;
}

.hot-topics button:hover {
  background: #3b82f6;
  color: white;
  border-color: #3b82f6;
}
</style>