<script setup lang="ts">
import { ref, computed } from 'vue'

definePageMeta({
  layout: false
})

useSeoMeta({
  title: '注册',
  description: '注册博客账号'
})

const config = useRuntimeConfig()
const router = useRouter()

const formData = ref({
  username: '',
  email: '',
  password: '',
  confirmPassword: ''
})
const loading = ref(false)
const errorMessage = ref('')
const successMessage = ref('')

const canSubmit = computed(() => {
  const { username, email, password, confirmPassword } = formData.value
  return username.trim() && email.trim() && password.trim() && confirmPassword.trim()
})

const validateForm = computed(() => {
  const { username, email, password, confirmPassword } = formData.value
  const errors: string[] = []
  
  if (username.length < 3) {
    errors.push('用户名至少需要3个字符')
  }
  
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) {
    errors.push('请输入有效的邮箱地址')
  }
  
  if (password.length < 6) {
    errors.push('密码至少需要6个字符')
  }
  
  if (password !== confirmPassword) {
    errors.push('两次输入的密码不一致')
  }
  
  return errors
})

const handleRegister = async () => {
  if (!canSubmit.value) return
  
  if (validateForm.value.length > 0) {
    errorMessage.value = validateForm.value[0]
    return
  }
  
  loading.value = true
  errorMessage.value = ''
  successMessage.value = ''

  try {
    const response = await $fetch<{
      code: number
      message: string
      data?: {
        userId: number
        username: string
        email: string
      }
    }>(`${config.public.apiBase}/auth/register`, {
      method: 'POST',
      body: {
        username: formData.value.username,
        email: formData.value.email,
        password: formData.value.password
      }
    })

    if (response.code === 200) {
      successMessage.value = '注册成功！即将跳转到登录页面...'
      setTimeout(() => {
        router.push('/login')
      }, 2000)
    } else {
      errorMessage.value = response.message || '注册失败'
    }
  } catch (error: any) {
    errorMessage.value = error.data?.message || '网络错误，请稍后重试'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="register-page">
    <div class="register-container">
      <div class="register-header">
        <h1>创建账号</h1>
        <p>加入 AI Blog Platform，开始你的内容之旅</p>
      </div>

      <form class="register-form" @submit.prevent="handleRegister">
        <div v-if="errorMessage" class="error-message">
          {{ errorMessage }}
        </div>
        
        <div v-if="successMessage" class="success-message">
          {{ successMessage }}
        </div>

        <div class="form-group">
          <label for="username">用户名</label>
          <input
            id="username"
            v-model="formData.username"
            type="text"
            placeholder="请输入用户名（至少3个字符）"
            autocomplete="username"
          />
        </div>

        <div class="form-group">
          <label for="email">邮箱</label>
          <input
            id="email"
            v-model="formData.email"
            type="email"
            placeholder="请输入邮箱地址"
            autocomplete="email"
          />
        </div>

        <div class="form-group">
          <label for="password">密码</label>
          <input
            id="password"
            v-model="formData.password"
            type="password"
            placeholder="请输入密码（至少6个字符）"
            autocomplete="new-password"
          />
        </div>

        <div class="form-group">
          <label for="confirmPassword">确认密码</label>
          <input
            id="confirmPassword"
            v-model="formData.confirmPassword"
            type="password"
            placeholder="请再次输入密码"
            autocomplete="new-password"
          />
        </div>

        <button type="submit" class="register-btn" :disabled="!canSubmit || loading">
          <span v-if="loading">注册中...</span>
          <span v-else>注册</span>
        </button>
      </form>

      <div class="register-divider">
        <span>或</span>
      </div>

      <div class="social-login">
        <button type="button" class="social-btn telegram-btn">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
            <path d="M11.944 0A12 12 0 0 0 0 12a12 12 0 0 0 12 12 12 12 0 0 0 12-12A12 12 0 0 0 12 0a12 12 0 0 0-.056 0zm4.962 7.224c.1-.002.321.023.465.14a.506.506 0 0 1 .171.325c.016.093.036.306.02.472-.18 1.898-.962 6.502-1.36 8.627-.168.9-.499 1.201-.82 1.23-.696.065-1.225-.46-1.9-.902-1.056-.693-1.653-1.124-2.678-1.8-1.185-.78-.417-1.21.258-1.91.177-.184 3.247-2.977 3.307-3.23.007-.032.014-.15-.056-.212s-.174-.041-.249-.024c-.106.024-1.793 1.14-5.061 3.345-.48.33-.913.49-1.302.48-.428-.008-1.252-.241-1.865-.44-.752-.245-1.349-.374-1.297-.789.027-.216.325-.437.893-.663 3.498-1.524 5.83-2.529 6.998-3.014 3.332-1.386 4.025-1.627 4.476-1.635z"/>
          </svg>
          <span>使用 Telegram 登录</span>
        </button>
        <button type="button" class="social-btn google-btn">
          <svg width="20" height="20" viewBox="0 0 24 24">
            <path fill="#4285F4" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z"/>
            <path fill="#34A853" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"/>
            <path fill="#FBBC05" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z"/>
            <path fill="#EA4335" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z"/>
          </svg>
          <span>使用 Google 登录</span>
        </button>
      </div>

      <div class="register-footer">
        <p>已有账号？ <NuxtLink to="/login">立即登录</NuxtLink></p>
      </div>
    </div>

    <div class="register-decoration">
      <div class="decoration-content">
        <h2>开启内容之旅</h2>
        <p>注册账号，获取专属内容推荐、参与社区讨论、享受个性化体验。</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.register-page {
  display: flex;
  min-height: 100vh;
}

.register-container {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 40px;
  max-width: 480px;
}

.register-header {
  margin-bottom: 40px;
}

.register-header h1 {
  font-size: 28px;
  font-weight: 600;
  color: #1f2937;
  margin: 0 0 8px;
}

.register-header p {
  color: #6b7280;
  margin: 0;
}

.register-form {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.error-message {
  padding: 12px 16px;
  background: #fef2f2;
  border: 1px solid #fecaca;
  border-radius: 8px;
  color: #dc2626;
  font-size: 14px;
}

.success-message {
  padding: 12px 16px;
  background: #f0fdf4;
  border: 1px solid #bbf7d0;
  border-radius: 8px;
  color: #16a34a;
  font-size: 14px;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.form-group label {
  font-size: 14px;
  font-weight: 500;
  color: #374151;
}

.form-group input {
  padding: 12px 16px;
  border: 1px solid #d1d5db;
  border-radius: 8px;
  font-size: 14px;
  transition: border-color 0.2s, box-shadow 0.2s;
}

.form-group input:focus {
  outline: none;
  border-color: #ff7a18;
  box-shadow: 0 0 0 3px rgba(255, 122, 24, 0.1);
}

.register-btn {
  padding: 14px 24px;
  background: linear-gradient(135deg, #ff7a18, #f35334);
  border: none;
  border-radius: 8px;
  color: white;
  font-size: 16px;
  font-weight: 600;
  cursor: pointer;
  transition: opacity 0.2s, transform 0.2s;
}

.register-btn:hover:not(:disabled) {
  opacity: 0.9;
  transform: scale(1.02);
}

.register-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.register-divider {
  display: flex;
  align-items: center;
  margin: 28px 0;
  color: #9ca3af;
  font-size: 14px;
}

.register-divider::before,
.register-divider::after {
  content: '';
  flex: 1;
  height: 1px;
  background: #e5e7eb;
}

.register-divider span {
  padding: 0 16px;
}

.social-login {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.social-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  padding: 12px 24px;
  border: 1px solid #d1d5db;
  border-radius: 8px;
  background: white;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
}

.social-btn:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
}

.telegram-btn {
  color: #0088cc;
}

.telegram-btn:hover {
  background: #e7f5ff;
  border-color: #0088cc;
}

.google-btn {
  color: #1f2937;
}

.google-btn:hover {
  background: #f9fafb;
  border-color: #9ca3af;
}

.register-footer {
  margin-top: 24px;
  text-align: center;
}

.register-footer p {
  color: #6b7280;
  font-size: 14px;
}

.register-footer a,
.register-footer nuxt-link {
  color: #ff7a18;
  text-decoration: none;
  font-weight: 500;
}

.register-footer a:hover,
.register-footer nuxt-link:hover {
  text-decoration: underline;
}

.register-decoration {
  flex: 1;
  background: linear-gradient(135deg, #172554 0%, #1e3a5f 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 60px;
}

.decoration-content {
  max-width: 400px;
  color: #dbe5f5;
}

.decoration-content h2 {
  font-size: 36px;
  margin: 0 0 16px;
}

.decoration-content p {
  font-size: 18px;
  opacity: 0.8;
  margin: 0;
  line-height: 1.6;
}

@media (max-width: 768px) {
  .register-page {
    flex-direction: column-reverse;
  }
  
  .register-decoration {
    padding: 40px;
    min-height: 200px;
  }
  
  .register-container {
    max-width: none;
    padding: 24px;
  }
}
</style>