<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { api } from '@/api/client'
import type { FooterConfig } from '@/api/client'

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
    }
  } catch (error) {
    console.error('获取配置失败:', error)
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
          <p>配置底部Footer区域信息</p>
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
          <el-input v-model="footerConfig.brandDescription" type="textarea" :rows="2" placeholder="品牌描述" />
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
      </el-form>
    </section>
  </div>
</template>

<style scoped>
.panel-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>
