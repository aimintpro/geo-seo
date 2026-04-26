<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { FolderOpened, Edit, Delete, Picture } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api } from '../../api/client'
import type { Topic } from '../../api/client'

const loading = ref(false)
const dialogVisible = ref(false)
const mediaDialogVisible = ref(false)
const currentTopic = ref<Topic | null>(null)
const topics = ref<Topic[]>([])
const pagination = ref({ page: 1, pageSize: 20, total: 0 })

const formData = ref({
  name: '',
  slug: '',
  description: '',
  cover_image: '',
  featured: false
})

const fetchTopics = async () => {
  loading.value = true
  try {
    const res = await api.topic.list({ page: pagination.value.page, page_size: pagination.value.pageSize })
    if (res.code === 200 && res.data) {
      topics.value = res.data.items
      pagination.value.total = res.data.total
    }
  } catch (e) {
    console.error('Failed to fetch topics:', e)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchTopics()
})

const openDialog = (topic?: Topic) => {
  if (topic) {
    currentTopic.value = topic
    formData.value = {
      name: topic.name,
      slug: topic.slug,
      description: topic.description,
      cover_image: topic.cover_image,
      featured: topic.featured
    }
  } else {
    currentTopic.value = null
    formData.value = { name: '', slug: '', description: '', cover_image: '', featured: false }
  }
  dialogVisible.value = true
}

const handleSubmit = async () => {
  if (!formData.value.name || !formData.value.slug) {
    ElMessage.warning('请填写名称和 slug')
    return
  }

  try {
    if (currentTopic.value) {
      const res = await api.topic.update(currentTopic.value.id, formData.value)
      if (res.code === 200) {
        ElMessage.success('专题更新成功')
        await fetchTopics()
      }
    } else {
      const res = await api.topic.create(formData.value)
      if (res.code === 201) {
        ElMessage.success('专题创建成功')
        await fetchTopics()
      }
    }
    dialogVisible.value = false
  } catch (e) {
    console.error('Failed to submit topic:', e)
  }
}

const handleDelete = async (topic: Topic) => {
  try {
    await ElMessageBox.confirm(`确定要删除专题「${topic.name}」吗？`, '删除确认', { type: 'warning' })
    const res = await api.topic.delete(topic.id)
    if (res.code === 200) {
      ElMessage.success('删除成功')
      await fetchTopics()
    }
  } catch (e) {
    console.error('Failed to delete topic:', e)
  }
}

const openMediaDialog = (topic: Topic) => {
  currentTopic.value = topic
  mediaDialogVisible.value = true
}
</script>

<template>
  <div class="page-stack">
    <section class="panel-card">
      <div class="panel-head">
        <div>
          <h2>专题管理</h2>
          <p>管理和创建内容专题，聚合相关文章</p>
        </div>
        <el-button type="primary" :icon="FolderOpened" @click="openDialog()">创建专题</el-button>
      </div>

      <div v-loading="loading" class="topics-grid">
        <article v-for="topic in topics" :key="topic.id" class="topic-card">
          <div class="topic-cover" @click="openMediaDialog(topic)">
            <img v-if="topic.cover_image" :src="topic.cover_image" :alt="topic.name" />
            <div v-else class="cover-placeholder">
              <el-icon :size="48"><Picture /></el-icon>
              <span>添加封面</span>
            </div>
          </div>
          <div class="topic-info">
            <div class="topic-header">
              <h3>{{ topic.name }}</h3>
              <el-tag v-if="topic.featured" type="warning" size="small">精选</el-tag>
            </div>
            <p class="topic-desc">{{ topic.description }}</p>
            <div class="topic-meta">
              <span>{{ topic.article_count }} 篇文章</span>
              <span>{{ topic.created_at }}</span>
            </div>
          </div>
          <div class="topic-actions">
            <el-button link type="primary" :icon="Edit" @click="openDialog(topic)">编辑</el-button>
            <el-button link type="primary" @click="openMediaDialog(topic)">文章</el-button>
            <el-button link type="danger" :icon="Delete" @click="handleDelete(topic)">删除</el-button>
          </div>
        </article>

        <el-empty v-if="!loading && topics.length === 0" description="暂无专题" />
      </div>

      <div v-if="pagination.total > 0" class="pagination-wrapper">
        <el-pagination
          v-model:current-page="pagination.page"
          :page-size="pagination.pageSize"
          :total="pagination.total"
          layout="prev, pager, next"
          @current-change="fetchTopics"
        />
      </div>
    </section>

    <el-dialog v-model="dialogVisible" :title="currentTopic ? '编辑专题' : '创建专题'" width="600px">
      <el-form :model="formData" label-width="80px">
        <el-form-item label="专题名称" required>
          <el-input v-model="formData.name" placeholder="如：Vue 生态" />
        </el-form-item>
        <el-form-item label="Slug" required>
          <el-input v-model="formData.slug" placeholder="vue-ecosystem" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="formData.description" type="textarea" :rows="3" placeholder="专题简介" />
        </el-form-item>
        <el-form-item label="封面图">
          <el-input v-model="formData.cover_image" placeholder="封面图片 URL" />
        </el-form-item>
        <el-form-item label="精选">
          <el-switch v-model="formData.featured" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="mediaDialogVisible" title="专题文章管理" width="700px">
      <template v-if="currentTopic">
        <p>专题：{{ currentTopic.name }}</p>
        <el-divider />
        <p class="placeholder-text">从左侧选择文章添加到本专题</p>
      </template>
      <template #footer>
        <el-button @click="mediaDialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.page-stack {
  padding: 24px;
}

.panel-head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 24px;
}
.panel-head h2 { margin: 0 0 4px; }
.panel-head p { margin: 0; color: #6b7280; font-size: 14px; }

.topics-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 20px;
  min-height: 200px;
}

.topic-card {
  background: #f9fafb;
  border-radius: 12px;
  overflow: hidden;
  transition: box-shadow 0.2s;
}
.topic-card:hover {
  box-shadow: 0 4px 12px rgba(0,0,0,0.1);
}

.topic-cover {
  height: 140px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #e5e7eb;
}
.topic-cover img { width: 100%; height: 100%; object-fit: cover; }
.cover-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  color: #9ca3af;
}

.topic-info { padding: 16px; }
.topic-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}
.topic-header h3 { margin: 0; font-size: 16px; }
.topic-desc {
  color: #6b7280;
  font-size: 14px;
  margin: 0 0 12px;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.topic-meta {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: #9ca3af;
}
.topic-actions {
  padding: 12px 16px;
  border-top: 1px solid #e5e7eb;
  display: flex;
  gap: 8px;
}
.placeholder-text {
  text-align: center;
  color: #9ca3af;
  padding: 40px;
}

.pagination-wrapper {
  margin-top: 24px;
  display: flex;
  justify-content: center;
}
</style>
