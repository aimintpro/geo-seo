<script setup lang="ts">
import { ref, computed } from 'vue'
import { Plus, Search, Edit, Delete, View, ChatDotRound } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useRouter } from 'vue-router'
import { api } from '@/api/client'

const router = useRouter()

const searchQuery = ref('')
const selectedCategory = ref('')
const selectedStatus = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const loading = ref(false)

const articles = ref<any[]>([])
const total = ref(0)

const categories = ['全部', '教程', '资源', '笔记', '专题']
const statuses = ['全部', '已发布', '草稿', '定时发布', '回收站']

const fetchArticles = async () => {
  loading.value = true
  try {
    const res = await api.article.list({
      page: currentPage.value,
      page_size: pageSize.value,
      search: searchQuery.value || undefined,
      status: selectedStatus.value || undefined
    })
    if (res.code === 200 && res.data) {
      articles.value = res.data.items
      total.value = res.data.total
    }
  } catch (error) {
    console.error('获取文章列表失败:', error)
  } finally {
    loading.value = false
  }
}

const filteredData = computed(() => {
  let result = articles.value
  
  if (searchQuery.value) {
    result = result.filter(item => 
      item.title.toLowerCase().includes(searchQuery.value.toLowerCase())
    )
  }
  
  if (selectedCategory.value && selectedCategory.value !== '全部') {
    result = result.filter(item => item.category_name === selectedCategory.value)
  }
  
  if (selectedStatus.value && selectedStatus.value !== '全部') {
    const statusMap: Record<string, string> = {
      '已发布': 'published',
      '草稿': 'draft',
      '定时发布': 'scheduled'
    }
    const status = statusMap[selectedStatus.value]
    if (status) {
      result = result.filter(item => item.status === status)
    }
  }
  
  return result
})

const totalItems = computed(() => filteredData.value.length)

const paginatedData = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  return filteredData.value.slice(start, end)
})

const handleSearch = () => {
  currentPage.value = 1
  fetchArticles()
}

const handlePageChange = (page: number) => {
  currentPage.value = page
  fetchArticles()
}

const handleSizeChange = (size: number) => {
  pageSize.value = size
  currentPage.value = 1
  fetchArticles()
}

const handleCreate = () => {
  router.push('/article/editor/new')
}

const handleEdit = (row: any) => {
  router.push(`/article/editor/${row.id}`)
}

const handleDelete = (row: any) => {
  ElMessageBox.confirm(
    `确定要删除文章《${row.title}》吗？`,
    '删除确认',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    }
  ).then(async () => {
    try {
      const res = await api.article.delete(row.id)
      if (res.code === 200) {
        ElMessage.success('删除成功')
        fetchArticles()
      }
    } catch (error) {
      console.error('删除失败:', error)
    }
  }).catch(() => {})
}

const statusType = (status: string) => {
  const map: Record<string, string> = {
    'published': 'success',
    'draft': 'info',
    'scheduled': 'warning'
  }
  return map[status] || 'info'
}

const statusLabel = (status: string) => {
  const map: Record<string, string> = {
    'published': '已发布',
    'draft': '草稿',
    'scheduled': '定时发布'
  }
  return map[status] || status
}

fetchArticles()
</script>

<template>
  <div class="page-stack">
    <section class="panel-card">
      <div class="panel-head">
        <div>
          <h2>文章管理</h2>
          <p>管理草稿、已发布文章、分类、标签与专题归档。</p>
        </div>
        <el-button type="primary" :icon="Plus" @click="handleCreate">新建文章</el-button>
      </div>

      <div class="filter-bar">
        <el-input
          v-model="searchQuery"
          placeholder="搜索文章标题..."
          :prefix-icon="Search"
          clearable
          style="width: 280px"
          @keyup.enter="handleSearch"
          @clear="handleSearch"
        />
        
        <el-select
          v-model="selectedCategory"
          placeholder="全部分类"
          clearable
          style="width: 140px"
          @change="handleSearch"
        >
          <el-option
            v-for="cat in categories"
            :key="cat"
            :label="cat"
            :value="cat === '全部' ? '' : cat"
          />
        </el-select>
        
        <el-select
          v-model="selectedStatus"
          placeholder="全部状态"
          clearable
          style="width: 140px"
          @change="handleSearch"
        >
          <el-option
            v-for="st in statuses"
            :key="st"
            :label="st"
            :value="st === '全部' ? '' : st"
          />
        </el-select>
        
        <el-button type="primary" :icon="Search" @click="handleSearch">搜索</el-button>
      </div>

      <el-table 
        :data="paginatedData" 
        stripe 
        v-loading="loading"
        style="width: 100%; margin-top: 20px"
      >
        <el-table-column prop="title" label="标题" min-width="280">
          <template #default="{ row }">
            <span class="article-title">{{ row.title }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="category_name" label="分类" width="100" align="center" />
        <el-table-column prop="status" label="状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="statusType(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="数据" width="140" align="center">
          <template #default="{ row }">
            <span class="stat-item">
              <el-icon><View /></el-icon> {{ row.views }}
            </span>
            <span class="stat-item">
              <el-icon><ChatDotRound /></el-icon> {{ row.comments }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="published_at" label="发布时间" width="120">
          <template #default="{ row }">
            {{ row.published_at ? new Date(row.published_at).toLocaleDateString() : '-' }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" :icon="Edit" @click="handleEdit(row)">编辑</el-button>
            <el-button link type="danger" :icon="Delete" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-wrapper">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[5, 10, 20, 50]"
          :total="totalItems"
          layout="total, sizes, prev, pager, next, jumper"
          @current-change="handlePageChange"
          @size-change="handleSizeChange"
        />
      </div>
    </section>
  </div>
</template>

<style scoped>
.filter-bar {
  display: flex;
  gap: 12px;
  align-items: center;
  flex-wrap: wrap;
}

.article-title {
  font-weight: 500;
  color: #1f2937;
}

.stat-item {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  margin: 0 8px;
  font-size: 13px;
  color: #6b7280;
}

.pagination-wrapper {
  margin-top: 24px;
  display: flex;
  justify-content: flex-end;
}
</style>