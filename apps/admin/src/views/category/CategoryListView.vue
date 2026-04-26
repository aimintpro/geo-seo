<script setup lang="ts">
import { ref } from 'vue'
import { Plus, Edit, Delete } from '@element-plus/icons-vue'
import type { FormInstance } from 'element-plus'

const tableData = ref([
  { id: 1, name: '教程', slug: 'tutorial', count: 45, sort: 1, createdAt: '2024-01-15' },
  { id: 2, name: '资源', slug: 'resource', count: 32, sort: 2, createdAt: '2024-01-20' },
  { id: 3, name: '笔记', slug: 'note', count: 28, sort: 3, createdAt: '2024-02-01' },
  { id: 4, name: '专题', slug: 'topic', count: 15, sort: 4, createdAt: '2024-02-10' }
])

const dialogVisible = ref(false)
const formRef = ref<FormInstance>()
const formData = ref({
  id: 0,
  name: '',
  slug: '',
  sort: 0
})
const isEdit = ref(false)

const openAddDialog = () => {
  isEdit.value = false
  formData.value = { id: 0, name: '', slug: '', sort: 0 }
  dialogVisible.value = true
}

const openEditDialog = (row: typeof tableData.value[0]) => {
  isEdit.value = true
  formData.value = { ...row }
  dialogVisible.value = true
}

const handleSubmit = async () => {
  if (!formRef.value) return
  await formRef.value.validate((valid) => {
    if (valid) {
      if (isEdit.value) {
        const idx = tableData.value.findIndex(item => item.id === formData.value.id)
        if (idx > -1) tableData.value[idx] = { ...formData.value, createdAt: tableData.value[idx].createdAt }
      } else {
        tableData.value.push({
          ...formData.value,
          id: Date.now(),
          count: 0,
          createdAt: new Date().toISOString().split('T')[0]
        })
      }
      dialogVisible.value = false
    }
  })
}

const handleDelete = (row: typeof tableData.value[0]) => {
  const idx = tableData.value.findIndex(item => item.id === row.id)
  if (idx > -1) tableData.value.splice(idx, 1)
}
</script>

<template>
  <div class="page-stack">
    <section class="panel-card">
      <div class="panel-head">
        <div>
          <h2>分类管理</h2>
          <p>管理内容分类，支持树形层级结构。</p>
        </div>
        <el-button type="primary" :icon="Plus" @click="openAddDialog">新建分类</el-button>
      </div>

      <el-table :data="tableData" stripe style="width: 100%">
        <el-table-column prop="name" label="分类名称" min-width="160" />
        <el-table-column prop="slug" label="Slug" width="160">
          <template #default="{ row }">
            <code class="slug-tag">{{ row.slug }}</code>
          </template>
        </el-table-column>
        <el-table-column prop="count" label="文章数" width="100" align="center" />
        <el-table-column prop="sort" label="排序" width="80" align="center" />
        <el-table-column prop="createdAt" label="创建时间" width="140" />
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" :icon="Edit" @click="openEditDialog(row)">编辑</el-button>
            <el-button link type="danger" :icon="Delete" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </section>

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑分类' : '新建分类'" width="500px">
      <el-form ref="formRef" :model="formData" label-width="80px">
        <el-form-item label="分类名称" prop="name" required>
          <el-input v-model="formData.name" placeholder="请输入分类名称" />
        </el-form-item>
        <el-form-item label="Slug" prop="slug" required>
          <el-input v-model="formData.slug" placeholder="URL 标识，如 tutorial" />
        </el-form-item>
        <el-form-item label="排序" prop="sort">
          <el-input-number v-model="formData.sort" :min="0" :max="999" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.slug-tag {
  padding: 2px 8px;
  border-radius: 4px;
  background: #f1f5f9;
  font-size: 13px;
  color: #64748b;
}
</style>