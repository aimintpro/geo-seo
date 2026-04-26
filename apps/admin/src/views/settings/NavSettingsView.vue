<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api } from '@/api/client'
import type { NavItem } from '@/api/client'

const loading = ref(false)
const navItems = ref<NavItem[]>([
  { id: 1, label: '首页', to: '/', order: 1, status: 'active' },
  { id: 2, label: 'X导航', to: '/nav', order: 2, status: 'active' },
  { id: 3, label: 'X站源码', to: '/category/source', order: 3, status: 'active' },
  { id: 4, label: 'X站教程', to: '/category/tutorial', order: 4, status: 'active' },
  { id: 5, label: 'X站运营', to: '/category/operation', order: 5, status: 'active' },
  { id: 6, label: '专题列表', to: '/topic', order: 6, status: 'active' },
  { id: 7, label: '关于我们', to: '/about', order: 7, status: 'active' }
])

const fetchNavItems = async () => {
  loading.value = true
  try {
    const res = await api.nav.get()
    if (res.code === 200 && res.data) {
      navItems.value = res.data
    }
  } catch (error) {
    console.error('获取导航失败:', error)
  } finally {
    loading.value = false
  }
}

const handleSave = async () => {
  loading.value = true
  try {
    const res = await api.nav.update(navItems.value)
    if (res.code === 200) {
      ElMessage.success('保存成功')
    }
  } catch (error) {
    ElMessage.error('保存失败')
  } finally {
    loading.value = false
  }
}

const handleAdd = () => {
  navItems.value.push({
    id: Date.now(),
    label: '新导航项',
    to: '/new-page',
    order: navItems.value.length + 1,
    status: 'active'
  })
}

const handleRemove = (index: number) => {
  ElMessageBox.confirm('确定删除该导航项?', '提示', {
    confirmButtonText: '删除',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(() => {
    navItems.value.splice(index, 1)
  }).catch(() => {})
}

onMounted(() => {
  fetchNavItems()
})
</script>

<template>
  <div class="page-stack">
    <section class="panel-card">
      <div class="panel-head">
        <div>
          <h2>顶部导航配置</h2>
        </div>
        <el-button type="primary" @click="handleSave" :loading="loading">保存配置</el-button>
      </div>

      <el-table :data="navItems" stripe style="margin-top: 20px">
        <el-table-column label="排序" width="80" align="center">
          <template #default="{ $index }">
            <span class="order-num">{{ $index + 1 }}</span>
          </template>
        </el-table-column>
        <el-table-column label="名称">
          <template #default="{ row }">
            <el-input v-model="row.label" placeholder="导航名称" />
          </template>
        </el-table-column>
        <el-table-column label="链接">
          <template #default="{ row }">
            <el-input v-model="row.to" placeholder="/path" />
          </template>
        </el-table-column>
        <el-table-column label="状态" width="100" align="center">
          <template #default="{ row }">
            <el-switch v-model="row.status" active-value="active" inactive-value="inactive" />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="100" align="center">
          <template #default="{ $index }">
            <el-button link type="danger" @click="handleRemove($index)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div style="margin-top: 20px; text-align: center">
        <el-button type="primary" plain @click="handleAdd">+ 添加导航项</el-button>
      </div>
    </section>
  </div>
</template>

<style scoped>
.panel-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.order-num {
  font-weight: 600;
  color: #ff7a18;
}
</style>