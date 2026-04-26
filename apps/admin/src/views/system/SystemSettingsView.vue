<script setup lang="ts">
import { ref } from 'vue'
import { Setting, Link } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

interface SystemConfig {
  id: string
  category: string
  name: string
  value: string
  type: 'input' | 'textarea' | 'switch' | 'select'
  options?: string[]
  description: string
  enabled: boolean
}

const activeCategory = ref('site')
const editingItem = ref<SystemConfig | null>(null)
const showEditDialog = ref(false)

const categories = [
  { key: 'site', label: '站点设置' },
  { key: 'api', label: 'API配置' },
  { key: 'storage', label: '存储配置' },
  { key: 'notifications', label: '通知设置' },
  { key: 'thirdParty', label: '第三方服务' }
]

const systemConfigs = ref<SystemConfig[]>([
  { id: 'site_name', category: 'site', name: '站点名称', value: 'AI Blog Platform', type: 'input', description: '网站前台显示的名称', enabled: true },
  { id: 'site_url', category: 'site', name: '站点URL', value: 'https://blog.example.com', type: 'input', description: '网站完整地址', enabled: true },
  { id: 'site_logo', category: 'site', name: '站点Logo', value: '/logo.png', type: 'input', description: 'Logo图片URL', enabled: true },
  { id: 'site_description', category: 'site', name: '站点描述', value: '一个支持 SEO、GEO 的现代博客系统', type: 'textarea', description: '网站SEO描述', enabled: true },
  { id: 'site_keywords', category: 'site', name: '站点关键词', value: '博客,AI,技术文章', type: 'input', description: '网站SEO关键词', enabled: true },
  { id: 'maintenance_mode', category: 'site', name: '维护模式', value: 'false', type: 'switch', description: '开启后网站显示维护公告', enabled: false },
  
  { id: 'api_version', category: 'api', name: 'API版本', value: 'v1', type: 'select', options: ['v1', 'v2'], description: '后端API版本', enabled: true },
  { id: 'api_timeout', category: 'api', name: '请求超时', value: '30', type: 'input', description: 'API请求超时时间（秒）', enabled: true },
  { id: 'api_rate_limit', category: 'api', name: '速率限制', value: '100', type: 'input', description: '每分钟最大请求数', enabled: true },
  { id: 'api_debug', category: 'api', name: '调试模式', value: 'false', type: 'switch', description: '开启后显示详细错误信息', enabled: false },
  
  { id: 'storage_type', category: 'storage', name: '存储类型', value: 'minio', type: 'select', options: ['minio', 's3', 'local'], description: '文件存储后端', enabled: true },
  { id: 'storage_bucket', category: 'storage', name: '存储桶', value: 'blog-media', type: 'input', description: '对象存储桶名称', enabled: true },
  { id: 'storage_endpoint', category: 'storage', name: '访问端点', value: 'http://localhost:9000', type: 'input', description: '存储服务访问地址', enabled: true },
  { id: 'storage_cdn', category: 'storage', name: 'CDN域名', value: '', type: 'input', description: 'CDN加速域名（可选）', enabled: false },
  
  { id: 'email_enabled', category: 'notifications', name: '邮件通知', value: 'true', type: 'switch', description: '启用邮件通知功能', enabled: true },
  { id: 'email_host', category: 'notifications', name: 'SMTP服务器', value: 'smtp.example.com', type: 'input', description: '邮件发送服务器', enabled: true },
  { id: 'email_port', category: 'notifications', name: 'SMTP端口', value: '587', type: 'input', description: '邮件服务端口', enabled: true },
  { id: 'email_from', category: 'notifications', name: '发件人地址', value: 'noreply@example.com', type: 'input', description: '系统发件邮箱', enabled: true },
  
  { id: 'ai_provider', category: 'thirdParty', name: 'AI服务商', value: 'openai', type: 'select', options: ['openai', 'anthropic', 'azure'], description: 'AI内容生成服务商', enabled: true },
  { id: 'ai_api_key', category: 'thirdParty', name: 'AI API Key', value: 'sk-***', type: 'input', description: 'AI服务商API密钥', enabled: true },
  { id: 'search_enabled', category: 'thirdParty', name: '搜索服务', value: 'meilisearch', type: 'select', options: ['meilisearch', 'algolia', 'basic'], description: '全文搜索服务', enabled: true },
  { id: 'search_url', category: 'thirdParty', name: '搜索端点', value: 'http://localhost:7700', type: 'input', description: '搜索服务地址', enabled: true }
])

const filteredConfigs = ref<SystemConfig[]>([])

const getConfigsByCategory = (category: string) => {
  return systemConfigs.value.filter(c => c.category === category)
}

const openEditDialog = (item: SystemConfig) => {
  editingItem.value = { ...item }
  showEditDialog.value = true
}

const handleSave = () => {
  if (!editingItem.value) return
  
  const index = systemConfigs.value.findIndex(c => c.id === editingItem.value!.id)
  if (index !== -1) {
    systemConfigs.value[index] = { ...editingItem.value }
  }
  
  ElMessage.success('配置已保存')
  showEditDialog.value = false
  editingItem.value = null
}

const handleCancel = () => {
  showEditDialog.value = false
  editingItem.value = null
}
</script>

<template>
  <div class="page-stack">
    <section class="panel-card">
      <div class="panel-head">
        <div>
          <h2>系统设置</h2>
          <p>配置网站基本参数、API设置、存储和第三方服务</p>
        </div>
      </div>

      <div class="settings-container">
        <el-radio-group
          v-model="activeCategory"
          class="settings-nav"
        >
          <el-radio-button
            v-for="cat in categories"
            :key="cat.key"
            :value="cat.key"
          >
            {{ cat.label }}
          </el-radio-button>
        </el-radio-group>

        <div class="settings-content">
          <div class="content-header">
            <h3>{{ categories.find(c => c.key === activeCategory)?.label }}</h3>
            <span class="config-count">{{ getConfigsByCategory(activeCategory).length }} 项配置</span>
          </div>

          <el-table :data="getConfigsByCategory(activeCategory)" stripe class="settings-table">
            <el-table-column label="配置项" min-width="180">
              <template #default="{ row }">
                <div class="config-name">
                  <span class="name">{{ row.name }}</span>
                  <span class="desc">{{ row.description }}</span>
                </div>
              </template>
            </el-table-column>
            <el-table-column label="当前值" min-width="200">
              <template #default="{ row }">
                <span v-if="row.type === 'switch'" :class="['switch-value', row.value === 'true' ? 'enabled' : 'disabled']">
                  {{ row.value === 'true' ? '已启用' : '已禁用' }}
                </span>
                <span v-else class="config-value">{{ row.value }}</span>
              </template>
            </el-table-column>
            <el-table-column label="状态" width="100" align="center">
              <template #default="{ row }">
                <el-tag :type="row.enabled ? 'success' : 'info'" size="small">
                  {{ row.enabled ? '启用' : '禁用' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="100" fixed="right">
              <template #default="{ row }">
                <el-button link type="primary" @click="openEditDialog(row)">编辑</el-button>
              </template>
            </el-table-column>
          </el-table>

          <div class="settings-tip">
            <el-icon><Setting /></el-icon>
            <span>修改配置后需要重启服务才能生效。部分敏感配置已脱敏显示。</span>
          </div>
        </div>
      </div>
    </section>

    <el-dialog
      v-model="showEditDialog"
      :title="editingItem ? `编辑配置: ${editingItem.name}` : '编辑配置'"
      width="500px"
    >
      <el-form v-if="editingItem" label-position="top">
        <el-form-item label="配置名称">
          <el-input v-model="editingItem.name" disabled />
        </el-form-item>
        
        <el-form-item label="配置值">
          <el-input
            v-if="editingItem.type === 'input'"
            v-model="editingItem.value"
            :placeholder="editingItem.description"
          />
          <el-input
            v-else-if="editingItem.type === 'textarea'"
            v-model="editingItem.value"
            type="textarea"
            :rows="3"
            :placeholder="editingItem.description"
          />
          <el-select v-else-if="editingItem.type === 'select'" v-model="editingItem.value" style="width: 100%">
            <el-option v-for="opt in editingItem.options" :key="opt" :label="opt" :value="opt" />
          </el-select>
          <el-switch v-else-if="editingItem.type === 'switch'" v-model="editingItem.value" true-value="true" false-value="false" />
        </el-form-item>

        <el-form-item label="描述">
          <span class="field-desc">{{ editingItem.description }}</span>
        </el-form-item>

        <el-form-item label="启用此配置">
          <el-switch v-model="editingItem.enabled" />
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="handleCancel">取消</el-button>
        <el-button type="primary" @click="handleSave">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.settings-container {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.settings-nav {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  padding-bottom: 16px;
  border-bottom: 1px solid #e5e7eb;
}

.settings-content {
  flex: 1;
  min-width: 0;
}

.content-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
}

.content-header h3 {
  margin: 0;
  font-size: 16px;
  color: #111827;
}

.config-count {
  color: #9ca3af;
  font-size: 13px;
}

.settings-table {
  margin-bottom: 16px;
}

.config-name {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.config-name .name {
  font-weight: 500;
  color: #374151;
}

.config-name .desc {
  font-size: 12px;
  color: #9ca3af;
}

.config-value {
  color: #6b7280;
  font-size: 13px;
}

.switch-value {
  font-size: 13px;
  padding: 2px 8px;
  border-radius: 4px;
}

.switch-value.enabled {
  color: #10b981;
  background: rgba(16, 185, 129, 0.1);
}

.switch-value.disabled {
  color: #9ca3af;
  background: #f3f4f6;
}

.settings-tip {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 16px;
  background: #f9fafb;
  border-radius: 8px;
  color: #6b7280;
  font-size: 13px;
}

.field-desc {
  color: #9ca3af;
  font-size: 13px;
}
</style>