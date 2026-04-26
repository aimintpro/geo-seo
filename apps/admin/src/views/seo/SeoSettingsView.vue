<script setup lang="ts">
import { ref } from 'vue'
import { Search, Document, Setting } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

interface SeoConfig {
  id: number
  page: string
  pageName: string
  titleTemplate: string
  metaDescription: string
  keywords: string
  enableJsonLd: boolean
  enableAiSummary: boolean
  aiSummaryStrategy: string
  lastModified: string
}

const searchQuery = ref('')
const activeTab = ref('list')
const editingItem = ref<SeoConfig | null>(null)

const seoConfigs = ref<SeoConfig[]>([
  { id: 1, page: 'home', pageName: '首页', titleTemplate: '{{site_name}} - {{site_description}}', metaDescription: 'AI 博客平台首页', keywords: '博客,AI,技术文章', enableJsonLd: true, enableAiSummary: false, aiSummaryStrategy: 'none', lastModified: '2026-04-15' },
  { id: 2, page: 'article', pageName: '文章页', titleTemplate: '{{article_title}} - {{site_name}}', metaDescription: '{{article_summary}}', keywords: '{{tags}}', enableJsonLd: true, enableAiSummary: true, aiSummaryStrategy: 'summary+faq', lastModified: '2026-04-18' },
  { id: 3, page: 'category', pageName: '分类页', titleTemplate: '{{category_name}} - {{site_name}}', metaDescription: '{{category_description}}', keywords: '{{category_name}},博客', enableJsonLd: true, enableAiSummary: false, aiSummaryStrategy: 'none', lastModified: '2026-04-12' },
  { id: 4, page: 'tag', pageName: '标签页', titleTemplate: '标签: {{tag_name}} - {{site_name}}', metaDescription: '标签 {{tag_name}} 下的所有文章', keywords: '{{tag_name}}', enableJsonLd: true, enableAiSummary: false, aiSummaryStrategy: 'none', lastModified: '2026-04-10' },
  { id: 5, page: 'topic', pageName: '专题页', titleTemplate: '{{topic_name}} - {{site_name}}', metaDescription: '{{topic_description}}', keywords: '{{topic_name}},专题', enableJsonLd: true, enableAiSummary: true, aiSummaryStrategy: 'summary', lastModified: '2026-04-08' },
  { id: 6, page: 'user', pageName: '用户页', titleTemplate: '{{user_nickname}} 的个人主页', metaDescription: '{{user_nickname}} 的文章和资料', keywords: '{{user_nickname}},作者', enableJsonLd: false, enableAiSummary: false, aiSummaryStrategy: 'none', lastModified: '2026-04-05' }
])

const filteredConfigs = ref<SeoConfig[]>(seoConfigs.value)

const filterConfigs = () => {
  if (!searchQuery.value) {
    filteredConfigs.value = seoConfigs.value
  } else {
    filteredConfigs.value = seoConfigs.value.filter(
      config => config.pageName.includes(searchQuery.value) || config.page.includes(searchQuery.value)
    )
  }
}

const handleSearch = () => {
  filterConfigs()
}

const openEditDialog = (item: SeoConfig) => {
  editingItem.value = { ...item }
  activeTab.value = 'edit'
}

const handleSave = () => {
  if (!editingItem.value) return
  
  const index = seoConfigs.value.findIndex(s => s.id === editingItem.value!.id)
  if (index !== -1) {
    seoConfigs.value[index] = { ...editingItem.value, lastModified: new Date().toISOString().split('T')[0] }
    filteredConfigs.value = seoConfigs.value
  }
  
  ElMessage.success('SEO 配置已保存')
  activeTab.value = 'list'
  editingItem.value = null
}

const handleCancel = () => {
  activeTab.value = 'list'
  editingItem.value = null
}

const getPageTypeIcon = (page: string) => {
  const icons: Record<string, string> = {
    home: 'home',
    article: 'document',
    category: 'folder',
    tag: 'tag',
    topic: 'collection',
    user: 'user'
  }
  return icons[page] || 'setting'
}
</script>

<template>
  <div class="page-stack">
    <section class="panel-card">
      <div class="panel-head">
        <div>
          <h2>SEO / GEO 设置</h2>
          <p>管理各页面的搜索引擎优化和生成式引擎优化配置</p>
        </div>
      </div>

      <div v-if="activeTab === 'list'" class="seo-list-container">
        <div class="filter-bar">
          <el-input
            v-model="searchQuery"
            placeholder="搜索页面..."
            :prefix-icon="Search as any"
            clearable
            style="width: 300px"
            @clear="handleSearch"
            @keyup.enter="handleSearch"
          />
        </div>

        <el-table :data="filteredConfigs" stripe class="seo-table">
          <el-table-column label="页面" min-width="120">
            <template #default="{ row }">
              <div class="page-name-cell">
                <el-tag :type="row.enableAiSummary ? 'success' : 'info'" size="small">
                  {{ row.pageName }}
                </el-tag>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="页面标识" prop="page" width="120" />
          <el-table-column label="标题模板" min-width="200">
            <template #default="{ row }">
              <span class="template-text">{{ row.titleTemplate }}</span>
            </template>
          </el-table-column>
          <el-table-column label="JSON-LD" width="100" align="center">
            <template #default="{ row }">
              <el-tag :type="row.enableJsonLd ? 'success' : 'info'" size="small">
                {{ row.enableJsonLd ? '已启用' : '未启用' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="AI 摘要" width="100" align="center">
            <template #default="{ row }">
              <el-tag :type="row.enableAiSummary ? 'warning' : 'info'" size="small">
                {{ row.enableAiSummary ? row.aiSummaryStrategy : '未启用' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="更新时间" prop="lastModified" width="120" />
          <el-table-column label="操作" width="120" fixed="right">
            <template #default="{ row }">
              <el-button link type="primary" @click="openEditDialog(row)">编辑</el-button>
            </template>
          </el-table-column>
        </el-table>

        <div class="seo-tips">
          <h4>SEO / GEO 配置说明</h4>
          <ul>
            <li><strong>JSON-LD</strong>：启用结构化数据，帮助搜索引擎理解页面内容</li>
            <li><strong>AI 摘要</strong>：启用后会自动生成 FAQ 和摘要，改善 AI 摘要和 GEO 效果</li>
            <li><strong>标题模板</strong>：支持变量占位符，如 site_name、article_title</li>
          </ul>
        </div>
      </div>

      <div v-if="activeTab === 'edit' && editingItem" class="seo-edit-form">
        <div class="edit-header">
          <h3>编辑 {{ editingItem.pageName }} SEO 配置</h3>
          <el-button text @click="handleCancel">返回列表</el-button>
        </div>

        <el-form label-position="top" class="settings-form">
          <el-form-item label="页面名称">
            <el-input v-model="editingItem.pageName" />
          </el-form-item>

          <el-form-item label="页面标识">
            <el-input v-model="editingItem.page" disabled />
          </el-form-item>

          <el-form-item label="标题模板">
            <el-input v-model="editingItem.titleTemplate" placeholder="如: site_name - page_description" />
            <span class="form-tip">支持变量: site_name, page_title, page_description</span>
          </el-form-item>

          <el-form-item label="Meta 描述">
            <el-input v-model="editingItem.metaDescription" type="textarea" :rows="3" placeholder="页面描述" />
          </el-form-item>

          <el-form-item label="关键词">
            <el-input v-model="editingItem.keywords" placeholder="关键词，用逗号分隔" />
          </el-form-item>

          <el-divider />

          <el-form-item label="启用 JSON-LD 结构化数据">
            <el-switch v-model="editingItem.enableJsonLd" />
            <span class="form-tip">为页面添加结构化数据，帮助搜索引擎理解页面内容</span>
          </el-form-item>

          <el-form-item label="启用 AI 摘要生成">
            <el-switch v-model="editingItem.enableAiSummary" />
            <span class="form-tip">自动生成 FAQ 和摘要，改善 AI 摘要和 GEO 效果</span>
          </el-form-item>

          <el-form-item v-if="editingItem.enableAiSummary" label="AI 摘要策略">
            <el-select v-model="editingItem.aiSummaryStrategy" style="width: 100%">
              <el-option label="摘要 + FAQ（推荐）" value="summary+faq" />
              <el-option label="仅摘要" value="summary" />
              <el-option label="仅 FAQ" value="faq" />
            </el-select>
          </el-form-item>

          <div class="form-actions">
            <el-button @click="handleCancel">取消</el-button>
            <el-button type="primary" @click="handleSave">保存配置</el-button>
          </div>
        </el-form>
      </div>
    </section>
  </div>
</template>

<style scoped>
.seo-list-container {
  padding: 0 0 20px;
}

.filter-bar {
  margin-bottom: 20px;
}

.seo-table {
  margin-bottom: 24px;
}

.page-name-cell {
  display: flex;
  align-items: center;
  gap: 8px;
}

.template-text {
  font-size: 12px;
  color: #666;
  max-width: 200px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  display: inline-block;
}

.seo-tips {
  background: #f9fafb;
  padding: 16px 20px;
  border-radius: 8px;
  margin-top: 20px;
}

.seo-tips h4 {
  margin: 0 0 12px;
  font-size: 14px;
  color: #374151;
}

.seo-tips ul {
  margin: 0;
  padding-left: 20px;
  color: #6b7280;
  font-size: 13px;
  line-height: 1.8;
}

.seo-tips li strong {
  color: #374151;
}

.seo-edit-form {
  padding: 0;
}

.edit-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
  padding-bottom: 16px;
  border-bottom: 1px solid #e5e7eb;
}

.edit-header h3 {
  margin: 0;
  font-size: 18px;
  color: #111827;
}

.form-tip {
  display: block;
  margin-top: 4px;
  font-size: 12px;
  color: #9ca3af;
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  margin-top: 24px;
  padding-top: 16px;
  border-top: 1px solid #e5e7eb;
}
</style>