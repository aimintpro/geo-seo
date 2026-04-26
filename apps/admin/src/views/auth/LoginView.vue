<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import { ElMessage } from 'element-plus'

defineOptions({
  name: 'AdminLoginView'
})

const router = useRouter()
const authStore = useAuthStore()

const formData = ref({
  username: '',
  password: ''
})
const loading = ref(false)
const rememberMe = ref(false)

const canSubmit = computed(() => {
  return formData.value.username.trim() && formData.value.password.trim()
})

const handleLogin = async () => {
  if (!canSubmit.value) return

  loading.value = true

  try {
    const success = await authStore.login(
      formData.value.username,
      formData.value.password
    )

    if (success) {
      ElMessage.success('登录成功')
      router.push('/')
    } else {
      ElMessage.error('用户名或密码错误')
    }
  } catch {
    ElMessage.error('登录失败，请稍后重试')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="login-page">
    <div class="login-container">
      <div class="login-header">
        <span class="login-brand">AI</span>
        <h1>Blog Admin</h1>
        <p>内容运营后台</p>
      </div>

      <el-form
        class="login-form"
        :model="formData"
        @submit.prevent="handleLogin"
      >
        <el-form-item>
          <el-input
            v-model="formData.username"
            placeholder="用户名"
            size="large"
            prefix-icon="User"
          />
        </el-form-item>

        <el-form-item>
          <el-input
            v-model="formData.password"
            type="password"
            placeholder="密码"
            size="large"
            prefix-icon="Lock"
            show-password
          />
        </el-form-item>

        <el-form-item>
          <el-checkbox v-model="rememberMe">记住我</el-checkbox>
        </el-form-item>

        <el-button
          type="primary"
          size="large"
          :loading="loading"
          :disabled="!canSubmit"
          native-type="submit"
          class="login-btn"
        >
          登录
        </el-button>
      </el-form>

      <div class="login-footer">
        <a href="#">忘记密码？</a>
      </div>
    </div>
  </div>
</template>

<script lang="ts">
const rememberMe = ref(false)
export default { name: 'AdminLoginView' }
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #111827 0%, #172554 100%);
  padding: 20px;
}

.login-container {
  width: 100%;
  max-width: 400px;
  padding: 40px;
  background: white;
  border-radius: 16px;
  box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.25);
}

.login-header {
  text-align: center;
  margin-bottom: 32px;
}

.login-brand {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 56px;
  height: 56px;
  border-radius: 16px;
  background: linear-gradient(135deg, #ff7a18, #f35334);
  color: white;
  font-size: 24px;
  font-weight: 800;
  margin-bottom: 16px;
}

.login-header h1 {
  font-size: 24px;
  font-weight: 600;
  color: #1f2937;
  margin: 0 0 8px;
}

.login-header p {
  color: #6b7280;
  margin: 0;
}

.login-form {
  display: flex;
  flex-direction: column;
}

.login-btn {
  width: 100%;
  height: 48px;
  font-size: 16px;
  background: linear-gradient(135deg, #ff7a18, #f35334);
  border: none;
}

.login-btn:hover {
  background: linear-gradient(135deg, #ff8c3a, #f45545);
}

.login-footer {
  margin-top: 24px;
  text-align: center;
}

.login-footer a {
  color: #3b82f6;
  font-size: 14px;
  text-decoration: none;
}

.login-footer a:hover {
  text-decoration: underline;
}
</style>