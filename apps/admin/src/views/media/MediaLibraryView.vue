<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Upload, Delete, Picture } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api } from '../../api/client'
import type { MediaFile } from '../../api/client'

const loading = ref(false)
const category = ref('')
const categories = ['全部', '图片', '封面', '头像', '附件']
const mediaList = ref<MediaFile[]>([])
const pagination = ref({ page: 1, pageSize: 20, total: 0 })

const uploadLoading = ref(false)
const dialogVisible = ref(false)
const previewUrl = ref('')
const uploadCategory = ref('图片')

const formatSize = (size: number) => {
  if (size < 1024) return size + ' B'
  if (size < 1024 * 1024) return (size / 1024).toFixed(1) + ' KB'
  return (size / 1024 / 1024).toFixed(1) + ' MB'
}

const getIcon = (mimeType: string) => {
  if (mimeType?.startsWith('image/')) return 'image'
  if (mimeType === 'application/pdf') return 'document'
  return 'file'
}

const fetchMedia = async () => {
  loading.value = true
  try {
    const res = await api.media.list({
      page: pagination.value.page,
      page_size: pagination.value.pageSize,
      category: category.value || undefined
    })
    if (res.code === 200 && res.data) {
      mediaList.value = res.data.items
      pagination.value.total = res.data.total
    }
  } catch (e) {
    console.error('Failed to fetch media:', e)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchMedia()
})

const handleUpload = async (file: any) => {
  uploadLoading.value = true
  try {
    const res = await api.media.upload(file.raw, uploadCategory.value)
    if (res.code === 200) {
      ElMessage.success('文件上传成功')
      await fetchMedia()
    }
  } catch (e) {
    console.error('Upload failed:', e)
  } finally {
    uploadLoading.value = false
  }
}

const handleDelete = async (file: MediaFile) => {
  try {
    await ElMessageBox.confirm('确定删除此文件？', '删除确认', { type: 'warning' })
    const res = await api.media.delete(file.id)
    if (res.code === 200) {
      ElMessage.success('删除成功')
      await fetchMedia()
    }
  } catch (e) {
    console.error('Failed to delete media:', e)
  }
}

const handlePreview = (file: MediaFile) => {
  if (file.mime_type?.startsWith('image/')) {
    previewUrl.value = file.url
    dialogVisible.value = true
  }
}

const copyUrl = (url: string) => {
  navigator.clipboard.writeText(url)
  ElMessage.success('链接已复制')
}
</script>

<template>
  <div class="page-stack">
    <section class="panel-card">
      <div class="panel-head">
        <div>
          <h2>媒体库</h2>
          <p>管理图片、封面、附件等文件资源</p>
        </div>
        <div class="upload-area">
          <el-select v-model="uploadCategory" style="width: 100px; margin-right: 8px">
            <el-option v-for="cat in categories.slice(1)" :key="cat" :label="cat" :value="cat" />
          </el-select>
          <el-upload
            :show-file-list="false"
            :http-request="handleUpload"
            :auto-upload="true"
            accept="image/*,.pdf"
          >
            <el-button type="primary" :loading="uploadLoading">上传文件</el-button>
          </el-upload>
        </div>
      </div>

      <div class="filter-bar">
        <el-select v-model="category" placeholder="分类筛选" clearable style="width: 160px" @change="fetchMedia">
          <el-option v-for="cat in categories" :key="cat" :label="cat" :value="cat === '全部' ? '' : cat" />
        </el-select>
      </div>

      <div v-loading="loading" class="media-grid">
        <article v-for="file in mediaList" :key="file.id" class="media-item" @click="handlePreview(file)">
          <div class="media-preview">
            <img v-if="file.mime_type?.startsWith('image/')" :src="file.url" :alt="file.original_name" />
            <div v-else class="file-placeholder">
              <el-icon :size="40"><Picture /></el-icon>
            </div>
          </div>
          <div class="media-info">
            <p class="media-name">{{ file.original_name }}</p>
            <span class="media-size">{{ formatSize(file.size) }}</span>
          </div>
          <div class="media-actions">
            <el-button link type="primary" @click.stop="copyUrl(file.url)">复制</el-button>
            <el-button link type="primary" @click.stop="handlePreview(file)">预览</el-button>
            <el-button link type="danger" :icon="Delete" @click.stop="handleDelete(file)">删除</el-button>
          </div>
        </article>

        <el-empty v-if="!loading && mediaList.length === 0" description="暂无文件" />
      </div>

      <div v-if="pagination.total > 0" class="pagination-wrapper">
        <el-pagination
          v-model:current-page="pagination.page"
          :page-size="pagination.pageSize"
          :total="pagination.total"
          layout="prev, pager, next"
          @current-change="fetchMedia"
        />
      </div>
    </section>

    <el-dialog v-model="dialogVisible" title="文件预览" width="800px">
      <img v-if="previewUrl" :src="previewUrl" style="max-width: 100%" />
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
  margin-bottom: 20px;
}
.panel-head h2 { margin: 0 0 4px; }
.panel-head p { margin: 0; color: #6b7280; font-size: 14px; }

.upload-area {
  display: flex;
  align-items: center;
}

.filter-bar { margin-bottom: 20px; }

.media-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(160px, 1fr));
  gap: 16px;
  min-height: 200px;
}

.media-item {
  background: #f9fafb;
  border-radius: 8px;
  overflow: hidden;
  cursor: pointer;
  transition: box-shadow 0.2s;
}
.media-item:hover { box-shadow: 0 2px 8px rgba(0,0,0,0.1); }

.media-preview {
  height: 120px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #e5e7eb;
}
.media-preview img { width: 100%; height: 100%; object-fit: cover; }
.file-placeholder { color: #9ca3af; }

.media-info { padding: 12px; }
.media-name {
  margin: 0 0 4px;
  font-size: 13px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.media-size { font-size: 12px; color: #9ca3af; }

.media-actions {
  padding: 8px 12px;
  border-top: 1px solid #e5e7eb;
  display: flex;
  justify-content: center;
  gap: 8px;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: center;
}
</style>
