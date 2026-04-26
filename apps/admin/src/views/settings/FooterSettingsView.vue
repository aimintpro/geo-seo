<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { api } from '@/api/client'
import type { FooterConfig, FooterColumn, FooterLink } from '@/api/client'

const loading = ref(false)
const footerConfig = ref<FooterConfig>({
  brandName: 'AI Blog Platform',
  brandDescription: '面向SEO/GEO的内容平台脚手架',
  columns: [],
  socialLinks: {},
  copyright: '© 2024 AI Blog Platform. All rights reserved.',
  icpNumber: ''
})

const fetchConfig = async () => {
  loading.value = true
  try {
    const res = await api.footer.get()
    if (res.code === 200 && res.data) {
      footerConfig.value = res.data
      if (!footerConfig.value.columns || footerConfig.value.columns.length === 0) {
        footerConfig.value.columns = [
          { title: '产品服务', links: [] },
          { title: '技术支持', links: [] },
          { title: '关于我们', links: [] }
        ]
      }
    }
  } catch (error) {
    console.error('获取Footer配置失败:', error)
  } finally {
    loading.value = false
  }
}

const handleSave = async () => {
  loading.value = true
  try {
    const res = await api.footer.update(footerConfig.value)
    if (res.code === 200) {
      ElMessage.success('保存成功')
    }
  } catch (error) {
    ElMessage.error('保存失败')
  } finally {
    loading.value = false
  }
}

const addColumn = () => {
  if (!footerConfig.value.columns) {
    footerConfig.value.columns = []
  }
  footerConfig.value.columns.push({
    title: '新栏目',
    links: []
  })
}

const removeColumn = (index: number) => {
  footerConfig.value.columns?.splice(index, 1)
}

const addLink = (columnIndex: number) => {
  if (!footerConfig.value.columns) return
  footerConfig.value.columns[columnIndex].links.push({
    label: '新链接',
    to: '/'
  })
}

const removeLink = (columnIndex: number, linkIndex: number) => {
  if (!footerConfig.value.columns) return
  footerConfig.value.columns[columnIndex].links.splice(linkIndex, 1)
}

onMounted(() => {
  fetchConfig()
})
</script>

<template>
  <div class="page-stack">
    <section class="panel-card">
      <div class="panel-head">
        <div>
          <h2>底部配置</h2>
          <p>配置底部Footer区域</p>
        </div>
        <el-button type="primary" @click="handleSave" :loading="loading">保存配置</el-button>
      </div>

      <el-form label-position="top" style="margin-top: 20px">
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="网站名称">
              <el-input v-model="footerConfig.brandName" placeholder="网站名称" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="备案号">
              <el-input v-model="footerConfig.icpNumber" placeholder="ICP备案号" />
            </el-form-item>
          </el-col>
        </el-row>

        <el-form-item label="品牌描述">
          <el-input v-model="footerConfig.brandDescription" type="textarea" :rows="2" placeholder="网站描述" />
        </el-form-item>

        <el-form-item label="版权信息">
          <el-input v-model="footerConfig.copyright" placeholder="© 2024 Company. All rights reserved." />
        </el-form-item>

        <el-divider content-position="left">社交链接</el-divider>

        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="Telegram">
              <el-input v-model="footerConfig.socialLinks.telegram" placeholder="https://t.me/xxx" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="邮箱">
              <el-input v-model="footerConfig.socialLinks.email" placeholder="contact@example.com" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="GitHub">
              <el-input v-model="footerConfig.socialLinks.github" placeholder="https://github.com/xxx" />
            </el-form-item>
          </el-col>
        </el-row>

        <el-divider content-position="left">Footer 栏目</el-divider>

        <div class="footer-columns">
          <div v-for="(column, colIndex) in footerConfig.columns" :key="colIndex" class="footer-column-card">
            <div class="column-header">
              <el-input v-model="column.title" placeholder="栏目名称" class="column-title-input" />
              <el-button type="danger" link @click="removeColumn(colIndex)">删除栏目</el-button>
            </div>
            
            <div class="column-links">
              <div v-for="(link, linkIndex) in column.links" :key="linkIndex" class="link-item">
                <el-input v-model="link.label" placeholder="链接名称" class="link-label-input" />
                <el-input v-model="link.to" placeholder="/path" class="link-path-input" />
                <el-button type="danger" link @click="removeLink(colIndex, linkIndex)">删除</el-button>
              </div>
              <el-button type="primary" link @click="addLink(colIndex)">+ 添加链接</el-button>
            </div>
          </div>
          
          <el-button type="primary" plain @click="addColumn" class="add-column-btn">
            + 添加栏目
          </el-button>
        </div>
      </el-form>
    </section>
  </div>
</template>

<style scoped>
.panel-head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
}

.footer-columns {
  display: flex;
  flex-wrap: wrap;
  gap: 20px;
}

.footer-column-card {
  width: calc(33% - 14px);
  min-width: 280px;
  padding: 16px;
  border: 1px solid #dcdfe6;
  border-radius: 8px;
  background: #fafafa;
}

.column-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.column-title-input {
  flex: 1;
  margin-right: 12px;
}

.column-links {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.link-item {
  display: flex;
  align-items: center;
  gap: 8px;
}

.link-label-input {
  width: 120px;
}

.link-path-input {
  flex: 1;
}

.add-column-btn {
  width: calc(33% - 14px);
  min-width: 280px;
  height: 100px;
  border: 2px dashed #dcdfe6;
  background: transparent;
}

@media (max-width: 768px) {
  .footer-column-card,
  .add-column-btn {
    width: 100%;
  }
}
</style>