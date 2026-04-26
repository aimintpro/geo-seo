<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <div class="flex items-center space-x-4">
        <input
          v-model="searchKeyword"
          type="search"
          placeholder="搜索文章..."
          class="input w-64"
        />
        <select v-model="filterStatus" class="input w-40">
          <option value="">全部状态</option>
          <option value="published">已发布</option>
          <option value="draft">草稿</option>
        </select>
      </div>
      <router-link to="/articles/new" class="btn-primary">
        写文章
      </router-link>
    </div>
    
    <div class="card">
      <div class="overflow-x-auto">
        <table class="w-full">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                标题
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                分类
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                状态
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                日期
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                操作
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr v-for="article in filteredArticles" :key="article.id">
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center">
                  <div v-if="article.cover" class="w-10 h-10 rounded bg-gray-200 flex-shrink-0">
                    <img :src="article.cover" class="w-full h-full object-cover rounded" />
                  </div>
                  <div class="ml-4">
                    <div class="text-sm font-medium text-gray-900">{{ article.title }}</div>
                  </div>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span class="text-sm text-gray-600">{{ article.category }}</span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span 
                  :class="article.status === 'published' ? 'bg-green-100 text-green-800' : 'bg-yellow-100 text-yellow-800'"
                  class="px-2 py-1 text-xs font-medium rounded-full"
                >
                  {{ article.status === 'published' ? '已发布' : '草稿' }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                {{ article.date }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                <router-link :to="`/articles/${article.id}/edit`" class="text-primary-600 hover:text-primary-900 mr-3">
                  编辑
                </router-link>
                <button 
                  v-if="article.status === 'draft'"
                  @click="publishArticle(article.id)"
                  class="text-green-600 hover:text-green-900 mr-3"
                >
                  发布
                </button>
                <button 
                  v-else
                  @click="unpublishArticle(article.id)"
                  class="text-yellow-600 hover:text-yellow-900 mr-3"
                >
                  下架
                </button>
                <button @click="deleteArticle(article.id)" class="text-red-600 hover:text-red-900">
                  删除
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      
      <div class="mt-4 flex justify-between items-center">
        <p class="text-sm text-gray-700">
          显示 {{ filteredArticles.length }} 条结果
        </p>
        <div class="flex space-x-2">
          <button class="btn-secondary px-3 py-1">上一页</button>
          <button class="btn-secondary px-3 py-1">下一页</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';

const searchKeyword = ref('');
const filterStatus = ref('');

const articles = ref([
  {
    id: 1,
    title: 'Astro 4.0 完全指南',
    cover: 'https://picsum.photos/100/100',
    category: '前端开发',
    status: 'published',
    date: '2024-01-15',
  },
  {
    id: 2,
    title: 'Go 1.22 新特性解析',
    cover: 'https://picsum.photos/100/100',
    category: '后端开发',
    status: 'published',
    date: '2024-01-10',
  },
  {
    id: 3,
    title: 'SEO 和 GEO 优化指南',
    cover: null,
    category: 'SEO',
    status: 'draft',
    date: '2024-01-05',
  },
]);

const filteredArticles = computed(() => {
  return articles.value.filter(article => {
    const matchKeyword = !searchKeyword.value || 
      article.title.toLowerCase().includes(searchKeyword.value.toLowerCase());
    const matchStatus = !filterStatus.value || article.status === filterStatus.value;
    return matchKeyword && matchStatus;
  });
});

function publishArticle(id: number) {
  console.log('Publish article:', id);
}

function unpublishArticle(id: number) {
  console.log('Unpublish article:', id);
}

function deleteArticle(id: number) {
  if (confirm('确定要删除这篇文章吗？')) {
    console.log('Delete article:', id);
  }
}
</script>
