<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ArrowLeft, Upload, Picture, Plus, Delete, MagicStick } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { QuillEditor } from '@vueup/vue-quill'
import '@vueup/vue-quill/dist/vue-quill.snow.css'

const router = useRouter()
const loading = ref(false)
const geoLoading = ref(false)

const formData = reactive({
  title: '',
  slug: '',
  categoryId: '',
  tags: [] as string[],
  coverImage: '',
  excerpt: '',
  content: '',
  seoTitle: '',
  seoDescription: '',
  aiSummary: '',
  faqItems: [{ question: '', answer: '' }],
  status: 'draft'
})

const categories = [
  { value: 1, label: '教程' },
  { value: 2, label: '资源' },
  { value: 3, label: '笔记' },
  { value: 4, label: '专题' }
]

const tagInput = ref('')

const addTag = () => {
  if (tagInput.value && !formData.tags.includes(tagInput.value)) {
    formData.tags.push(tagInput.value)
    tagInput.value = ''
  }
}

const removeTag = (tag: string) => {
  const idx = formData.tags.indexOf(tag)
  if (idx > -1) formData.tags.splice(idx, 1)
}

const addFaq = () => {
  formData.faqItems.push({ question: '', answer: '' })
}

const removeFaq = (index: number) => {
  if (formData.faqItems.length > 1) {
    formData.faqItems.splice(index, 1)
  }
}

const handleSave = async (status: string) => {
  if (!formData.title) {
    ElMessage.warning('请输入文章标题')
    return
  }
  
  formData.status = status
  loading.value = true
  
  setTimeout(() => {
    loading.value = false
    ElMessage.success(status === 'draft' ? '保存草稿成功' : '发布成功')
    router.push('/articles')
  }, 1000)
}

const handleCancel = () => {
  router.push('/articles')
}

const generateAiSummary = async () => {
  if (!formData.content) {
    ElMessage.warning('请先输入文章内容')
    return
  }
  
  geoLoading.value = true
  try {
    await new Promise(resolve => setTimeout(resolve, 1500))
    formData.aiSummary = `本文深入探讨了${formData.title}的核心概念与实践方法。文章涵盖了关键技术点、实现细节以及常见问题的解决方案。通过系统性的分析，帮助读者快速掌握核心要领，提升专业能力。`
    ElMessage.success('AI 摘要生成成功')
  } catch (e) {
    ElMessage.error('生成失败，请重试')
  } finally {
    geoLoading.value = false
  }
}

const generateFAQ = async () => {
  if (!formData.content) {
    ElMessage.warning('请先输入文章内容')
    return
  }
  
  geoLoading.value = true
  try {
    await new Promise(resolve => setTimeout(resolve, 1500))
    formData.faqItems = [
      { question: `${formData.title}的核心优势是什么？`, answer: '本文将从多个维度深入分析其核心优势。' },
      { question: '如何快速上手实践？', answer: '建议按照文章步骤循序渐进，从基础开始逐步深入。' }
    ]
    ElMessage.success('FAQ 生成成功')
  } catch (e) {
    ElMessage.error('生成失败，请重试')
  } finally {
    geoLoading.value = false
  }
}

const editorOptions = {
  modules: {
    toolbar: [
      ['bold', 'italic', 'underline', 'strike'],
      ['blockquote', 'code-block'],
      [{ 'header': 1 }, { 'header': 2 }],
      [{ 'list': 'ordered' }, { 'list': 'bullet' }],
      [{ 'indent': '-1' }, { 'indent': '+1' }],
      ['link', 'image'],
      ['clean']
    ]
  },
  theme: 'snow',
  placeholder: '开始编写文章内容...'
}
</script>

<template>
  <div class="page-stack">
    <div class="editor-header">
      <el-button :icon="ArrowLeft" text @click="handleCancel">返回列表</el-button>
      <div class="editor-actions">
        <el-button @click="handleSave('draft')" :loading="loading && formData.status === 'draft'">保存草稿</el-button>
        <el-button type="primary" @click="handleSave('published')" :loading="loading && formData.status === 'published'">发布文章</el-button>
      </div>
    </div>

    <div class="editor-layout">
      <div class="editor-main">
        <section class="panel-card">
          <h2>文章内容</h2>
          
          <el-form-item label="文章标题" required>
            <el-input v-model="formData.title" placeholder="输入文章标题" size="large" />
          </el-form-item>

          <el-form-item label="Slug" required>
            <el-input v-model="formData.slug" placeholder="url-slug-format">
              <template #prepend>/article/</template>
            </el-input>
          </el-form-item>

          <el-form-item label="文章摘要">
            <el-input
              v-model="formData.excerpt"
              type="textarea"
              :rows="3"
              placeholder="简短描述，出现在列表页和 SEO"
            />
          </el-form-item>

          <el-form-item label="正文内容">
            <div class="quill-editor-wrapper">
              <QuillEditor
                v-model:content="formData.content"
                contentType="html"
                :options="editorOptions"
                theme="snow"
              />
            </div>
          </el-form-item>
        </section>

        <section class="panel-card">
          <h2>SEO / GEO 设置</h2>
          
          <el-form-item label="SEO 标题">
            <el-input v-model="formData.seoTitle" placeholder="自定义浏览器标题" />
          </el-form-item>

          <el-form-item label="SEO 描述">
            <el-input
              v-model="formData.seoDescription"
              type="textarea"
              :rows="2"
              placeholder="meta description，建议 120-160 字符"
            />
          </el-form-item>

          <el-form-item label="AI 摘要">
            <div class="ai-tools">
              <el-input
                v-model="formData.aiSummary"
                type="textarea"
                :rows="3"
                placeholder="AI 搜索友好的内容摘要，120-200 字"
              />
              <el-button
                :icon="MagicStick"
                :loading="geoLoading"
                @click="generateAiSummary"
                class="ai-btn"
              >
                AI 生成
              </el-button>
            </div>
          </el-form-item>

          <el-form-item label="FAQ 设置">
            <div class="faq-list">
              <div v-for="(faq, index) in formData.faqItems" :key="index" class="faq-item">
                <el-input v-model="faq.question" placeholder="问题" />
                <el-input v-model="faq.answer" placeholder="答案" />
                <el-button
                  :icon="Delete"
                  text
                  type="danger"
                  @click="removeFaq(index)"
                />
              </div>
              <div class="faq-actions">
                <el-button :icon="Plus" text @click="addFaq">添加 FAQ</el-button>
                <el-button :icon="MagicStick" text @click="generateFAQ" :loading="geoLoading">AI 生成 FAQ</el-button>
              </div>
            </div>
          </el-form-item>
        </section>
      </div>

      <aside class="editor-sidebar">
        <section class="panel-card">
          <h3>基本设置</h3>
          
          <el-form-item label="分类">
            <el-select v-model="formData.categoryId" placeholder="选择分类" style="width: 100%">
              <el-option
                v-for="cat in categories"
                :key="cat.value"
                :label="cat.label"
                :value="cat.value"
              />
            </el-select>
          </el-form-item>

          <el-form-item label="标签">
            <div class="tag-input-wrapper">
              <el-input
                v-model="tagInput"
                placeholder="输入标签后回车"
                @keyup.enter="addTag"
              />
              <el-button :icon="Plus" @click="addTag" />
            </div>
            <div class="tag-list" v-if="formData.tags.length">
              <el-tag
                v-for="tag in formData.tags"
                :key="tag"
                closable
                @close="removeTag(tag)"
              >
                {{ tag }}
              </el-tag>
            </div>
          </el-form-item>
        </section>

        <section class="panel-card">
          <h3>封面图片</h3>
          
          <el-form-item>
            <div class="cover-upload" v-if="!formData.coverImage">
              <el-icon><Picture /></el-icon>
              <span>点击上传封面图</span>
              <el-button :icon="Upload">选择图片</el-button>
            </div>
            <div class="cover-preview" v-else>
              <img :src="formData.coverImage" alt="封面" />
              <el-button :icon="Delete" text @click="formData.coverImage = ''">移除</el-button>
            </div>
          </el-form-item>
        </section>
      </aside>
    </div>
  </div>
</template>

<style scoped>
.page-stack {
  padding: 24px;
  background: #f5f7fa;
  min-height: 100vh;
}

.editor-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 24px;
  background: #fff;
  border-radius: 12px;
  margin-bottom: 20px;
}

.editor-actions {
  display: flex;
  gap: 12px;
}

.editor-layout {
  display: grid;
  grid-template-columns: 1fr 320px;
  gap: 20px;
}

.editor-main {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.editor-sidebar {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.panel-card {
  background: #fff;
  border-radius: 12px;
  padding: 24px;
}

.panel-card h2 {
  font-size: 16px;
  margin: 0 0 20px;
  color: #1f2937;
  font-weight: 600;
}

.panel-card h3 {
  font-size: 14px;
  margin: 0 0 16px;
  color: #1f2937;
  font-weight: 600;
}

.quill-editor-wrapper {
  border: 1px solid #d1d5db;
  border-radius: 8px;
  overflow: hidden;
}

.quill-editor-wrapper :deep(.ql-toolbar) {
  border: none;
  border-bottom: 1px solid #e5e7eb;
  padding: 8px 12px;
}

.quill-editor-wrapper :deep(.ql-container) {
  border: none;
  font-size: 15px;
}

.quill-editor-wrapper :deep(.ql-editor) {
  min-height: 300px;
  padding: 16px;
}

.quill-editor-wrapper :deep(.ql-editor.ql-blank::before) {
  color: #9ca3af;
  font-style: normal;
}

.ai-tools {
  display: flex;
  gap: 12px;
  align-items: flex-start;
}

.ai-tools :deep(.el-textarea) {
  flex: 1;
}

.ai-btn {
  margin-top: 4px;
}

.faq-list {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.faq-item {
  display: grid;
  grid-template-columns: 1fr 1fr auto;
  gap: 8px;
  align-items: center;
}

.faq-actions {
  display: flex;
  gap: 12px;
}

.tag-input-wrapper {
  display: flex;
  gap: 8px;
}

.tag-list {
  margin-top: 12px;
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.cover-upload {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  padding: 40px;
  border: 2px dashed #d1d5db;
  border-radius: 8px;
  color: #9ca3af;
  cursor: pointer;
  transition: all 0.3s;
}

.cover-upload:hover {
  border-color: #409eff;
  color: #409eff;
}

.cover-preview {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
}

.cover-preview img {
  max-width: 100%;
  border-radius: 8px;
}

@media (max-width: 1024px) {
  .editor-layout {
    grid-template-columns: 1fr;
  }
  
  .editor-sidebar {
    order: -1;
    flex-direction: row;
    flex-wrap: wrap;
  }
  
  .editor-sidebar .panel-card {
    flex: 1;
    min-width: 280px;
  }
}
</style>
