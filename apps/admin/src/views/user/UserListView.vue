<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { User, Edit, Delete } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api } from '../../api/client'
import type { User as UserType } from '../../api/client'

const loading = ref(false)
const users = ref<UserType[]>([])
const dialogVisible = ref(false)
const currentUser = ref<UserType | null>(null)
const pagination = ref({ page: 1, pageSize: 20, total: 0 })

const formData = ref({
  username: '',
  email: '',
  nickname: '',
  role: 'user',
  status: 'active'
})

const roles = [
  { label: '管理员', value: 'admin' },
  { label: '编辑', value: 'editor' },
  { label: '普通用户', value: 'user' }
]

const statuses = [
  { label: '正常', value: 'active' },
  { label: '禁用', value: 'inactive' }
]

const fetchUsers = async () => {
  loading.value = true
  try {
    const res = await api.user.list({ page: pagination.value.page, page_size: pagination.value.pageSize })
    if (res.code === 200 && res.data) {
      users.value = res.data.items
      pagination.value.total = res.data.total
    }
  } catch (e) {
    console.error('Failed to fetch users:', e)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchUsers()
})

const openDialog = (user?: UserType) => {
  if (user) {
    currentUser.value = user
    formData.value = {
      username: user.username,
      email: user.email,
      nickname: user.nickname,
      role: user.role,
      status: user.status
    }
  } else {
    currentUser.value = null
    formData.value = { username: '', email: '', nickname: '', role: 'user', status: 'active' }
  }
  dialogVisible.value = true
}

const handleSubmit = async () => {
  if (!formData.value.username || !formData.value.email) {
    ElMessage.warning('请填写用户名和邮箱')
    return
  }

  try {
    if (currentUser.value) {
      const res = await api.user.update(currentUser.value.id, formData.value)
      if (res.code === 200) {
        ElMessage.success('用户更新成功')
        await fetchUsers()
      }
    } else {
      ElMessage.warning('用户创建需要在后端注册接口实现')
      dialogVisible.value = false
      return
    }
    dialogVisible.value = false
  } catch (e) {
    console.error('Failed to submit user:', e)
  }
}

const handleDelete = async (user: UserType) => {
  try {
    await ElMessageBox.confirm(`确定要删除用户 ${user.username} 吗？`, '删除确认', { type: 'warning' })
    const res = await api.user.delete(user.id)
    if (res.code === 200) {
      ElMessage.success('删除成功')
      await fetchUsers()
    }
  } catch (e) {
    console.error('Failed to delete user:', e)
  }
}

const getRoleTagType = (role: string) => {
  const map: Record<string, string> = { admin: 'danger', editor: 'warning', user: 'info' }
  return map[role] || 'info'
}

const getStatusType = (status: string) => {
  return status === 'active' ? 'success' : 'info'
}
</script>

<template>
  <div class="page-stack">
    <section class="panel-card">
      <div class="panel-head">
        <div>
          <h2>用户管理</h2>
          <p>管理系统用户，支持角色分配和状态管理</p>
        </div>
        <el-button type="primary" :icon="User" @click="openDialog()">添加用户</el-button>
      </div>

      <el-table :data="users" stripe v-loading="loading">
        <el-table-column prop="username" label="用户名" min-width="120" />
        <el-table-column prop="email" label="邮箱" min-width="180" />
        <el-table-column prop="nickname" label="昵称" width="120" />
        <el-table-column prop="role" label="角色" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="getRoleTagType(row.role)">{{ row.role }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)" size="small">{{ row.status === 'active' ? '正常' : '禁用' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="注册时间" width="140" />
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" :icon="Edit" @click="openDialog(row)">编辑</el-button>
            <el-button link type="danger" :icon="Delete" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div v-if="pagination.total > 0" class="pagination-wrapper">
        <el-pagination
          v-model:current-page="pagination.page"
          :page-size="pagination.pageSize"
          :total="pagination.total"
          layout="prev, pager, next"
          @current-change="fetchUsers"
        />
      </div>
    </section>

    <el-dialog v-model="dialogVisible" :title="currentUser ? '编辑用户' : '添加用户'" width="500px">
      <el-form :model="formData" label-width="80px" :rules="currentUser ? {} : {
        username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
        email: [{ required: true, message: '请输入邮箱', trigger: 'blur' }, { type: 'email', message: '请输入有效邮箱', trigger: 'blur' }]
      }">
        <el-form-item label="用户名" required prop="username">
          <el-input v-model="formData.username" placeholder="用户名" :disabled="!!currentUser" />
        </el-form-item>
        <el-form-item label="邮箱" required prop="email">
          <el-input v-model="formData.email" placeholder="邮箱" type="email" />
        </el-form-item>
        <el-form-item label="昵称">
          <el-input v-model="formData.nickname" placeholder="昵称" />
        </el-form-item>
        <el-form-item label="角色">
          <el-select v-model="formData.role" style="width: 100%">
            <el-option v-for="r in roles" :key="r.value" :label="r.label" :value="r.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="formData.status" style="width: 100%">
            <el-option v-for="s in statuses" :key="s.value" :label="s.label" :value="s.value" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">确定</el-button>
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
  margin-bottom: 20px;
}
.panel-head h2 { margin: 0 0 4px; }
.panel-head p { margin: 0; color: #6b7280; font-size: 14px; }

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: center;
}
</style>
