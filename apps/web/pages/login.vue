<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'

definePageMeta({
  layout: false
})

useSeoMeta({
  title: '登录',
  description: '登录博客后台与用户中心。'
})

const config = useRuntimeConfig()
const router = useRouter()
const route = useRoute()
const { loginWithPassword, loginWithGoogle, loginWithTelegram, initAuth, handleOAuthCallback, user } = useAuth()

const formData = ref({
  username: '',
  password: ''
})
const loading = ref(false)
const oauthLoading = ref(false)
const errorMessage = ref('')
const successMessage = ref('')

const canSubmit = computed(() => {
  return formData.value.username.trim() && formData.value.password.trim()
})

onMounted(async () => {
  initAuth()
  
  if (user.value) {
    router.push('/')
    return
  }
  
  const oauthProvider = route.query.provider as string
  if (oauthProvider && route.query.code) {
    oauthLoading.value = true
    const result = await handleOAuthCallback(oauthProvider as 'google' | 'telegram')
    
    if (result.success) {
      successMessage.value = '登录成功！正在跳转...'
      setTimeout(() => {
        router.push('/')
      }, 1500)
    } else {
      errorMessage.value = result.message || 'OAuth登录失败'
    }
    oauthLoading.value = false
  }
})

const handleLogin = async () => {
  if (!canSubmit.value) return
  
  loading.value = true
  errorMessage.value = ''

  const result = await loginWithPassword(formData.value.username, formData.value.password)
  
  if (result.success) {
    successMessage.value = '登录成功！正在跳转...'
    setTimeout(() => {
      router.push('/')
    }, 1000)
  } else {
    errorMessage.value = result.message || '登录失败'
  }
  
  loading.value = false
}

const handleGoogleLogin = () => {
  window.location.href = '/api/auth/google'
}

const handleTelegramLogin = () => {
  const botUsername = 'YourTelegramBot'
  const authUrl = `https://t.me/${botUsername}?start=auth_${Date.now()}`
  window.open(authUrl, '_blank', 'noopener,noreferrer')
}
</script>

<template>
  <div class="login-page">
    <div class="login-container">
      <div class="login-header">
        <h1>AI Blog Platform</h1>
        <p>登录到博客后台与用户中心</p>
      </div>

      <div v-if="oauthLoading" class="loading-overlay">
        <div class="loading-spinner"></div>
        <p>正在处理授权登录...</p>
      </div>

      <form v-else class="login-form" @submit.prevent="handleLogin">
        <div v-if="errorMessage" class="error-message">
          {{ errorMessage }}
        </div>
        
        <div v-if="successMessage" class="success-message">
          {{ successMessage }}
        </div>

        <div class="form-group">
          <label for="username">用户名 / 邮箱</label>
          <input
            id="username"
            v-model="formData.username"
            type="text"
            placeholder="请输入用户名或邮箱"
            autocomplete="username"
          />
        </div>

        <div class="form-group">
          <label for="password">密码</label>
          <input
            id="password"
            v-model="formData.password"
            type="password"
            placeholder="请输入密码"
            autocomplete="current-password"
          />
        </div>

        <div class="form-options">
          <label class="remember-me">
            <input type="checkbox" />
            <span>记住我</span>
          </label>
          <a href="#" class="forgot-password">忘记密码？</a>
        </div>

        <button type="submit" class="login-btn" :disabled="!canSubmit || loading">
          <span v-if="loading">登录中...</span>
          <span v-else>登录</span>
        </button>
      </form>

      <div class="login-divider">
        <span>或</span>
      </div>

      <div class="social-login">
        <button type="button" class="social-btn telegram-btn" @click="handleTelegramLogin">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
            <path d="M11.944 0A12 12 0 0 0 0 12a12 12 0 0 0 12 12 12 12 0 0 0 12-12A12 12 0 0 0 12 0a12 12 0 0 0-.056 0zm4.962 7.224c.1-.002.321.023.465.14a.506.506 0 0 1 .171.325c.016.093.036.306.02.472-.18 1.898-.962 6.502-1.36 8.627-.168.9-.499 1.201-.82 1.23-.696.065-1.225-.46-1.9-.902-1.056-.693-1.653-1.124-2.678-1.8-1.185-.78-.417-1.21.258-1.91.177-.184 3.247-2.977 3.307-3.23.007-.032.014-.15-.056-.212s-.174-.041-.249-.024c-.106.024-1.793 1.14-5.061 3.345-.48.33-.913.49-1.302.48-.428-.008-1.252-.241-1.865-.44-.752-.245-1.349-.374-1.297-.789.027-.216.325-.437.893-.663 3.498-1.524 5.83-2.529 6.998-3.014 3.332-1.386 4.025-1.627 4.476-1.635z"/>
          </svg>
          <span>使用 Telegram 登录</span>
        </button>
        <button type="button" class="social-btn google-btn" @click="handleGoogleLogin">
          <svg width="20" height="20" viewBox="0 0 24 24">
            <path fill="#4285F4" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z"/>
            <path fill="#34A853" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"/>
            <path fill="#FBBC05" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z"/>
            <path fill="#EA4335" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z"/>
          </svg>
          <span>使用 Google 登录</span>
        </button>
      </div>

      <div class="login-footer">
        <p>还没有账号？ <NuxtLink to="/register">立即注册</NuxtLink></p>
      </div>
    </div>

    <div class="login-decoration">
      <div class="decoration-content">
        <h2>欢迎回来</h2>
        <p>管理你的内容，优化 SEO，提升 GEO 表现。</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.login-page {
  display: flex;
  min-height: 100vh;
}

.login-container {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 40px;
  max-width: 480px;
}

.login-header {
  margin-bottom: 40px;
}

.login-header h1 {
  font-size: 28px;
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

.loading-overlay {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 60px 20px;
  text-align: center;
}

.loading-spinner {
  width: 48px;
  height: 48px;
  border: 4px solid #f3f3f3;
  border-top: 4px solid #ff7a18;
  border-radius: 50%;
  animation: spin 1s linear infinite;
  margin-bottom: 16px;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

.loading-overlay p {
  color: #6b7280;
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

.form-options {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.remember-me {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  color: #6b7280;
  cursor: pointer;
}

.remember-me input {
  width: 16px;
  height: 16px;
}

.forgot-password {
  font-size: 14px;
  color: #ff7a18;
  text-decoration: none;
}

.forgot-password:hover {
  text-decoration: underline;
}

.login-btn {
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

.login-btn:hover:not(:disabled) {
  opacity: 0.9;
  transform: scale(1.02);
}

.login-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.login-divider {
  display: flex;
  align-items: center;
  margin: 24px 0;
  color: #9ca3af;
  font-size: 14px;
}

.login-divider::before,
.login-divider::after {
  content: '';
  flex: 1;
  height: 1px;
  background: #e5e7eb;
}

.login-divider span {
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

.login-footer {
  margin-top: 24px;
  text-align: center;
}

.login-footer p {
  color: #6b7280;
  font-size: 14px;
}

.login-footer a,
.login-footer nuxt-link {
  color: #ff7a18;
  text-decoration: none;
  font-weight: 500;
}

.login-footer a:hover,
.login-footer nuxt-link:hover {
  text-decoration: underline;
}

.login-decoration {
  flex: 1;
  background: linear-gradient(135deg, #111827 0%, #172554 100%);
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
  .login-page {
    flex-direction: column-reverse;
  }
  
  .login-decoration {
    padding: 40px;
    min-height: 200px;
  }
  
  .login-container {
    max-width: none;
    padding: 24px;
  }
}
</style>