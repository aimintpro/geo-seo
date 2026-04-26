<script setup lang="ts">
import { useSeoMeta } from '#imports'

useSeoMeta({
  title: '用户中心',
  description: '用户中心页面'
})

const activeTab = ref('profile')

const profile = reactive({
  username: 'guest',
  email: 'guest@example.com',
  nickname: '访客用户',
  avatar: ''
})

const passwordForm = reactive({
  oldPassword: '',
  newPassword: '',
  confirmPassword: ''
})

const handleUpdateProfile = () => {
  alert('资料更新成功')
}

const handleChangePassword = () => {
  if (passwordForm.newPassword !== passwordForm.confirmPassword) {
    alert('两次密码输入不一致')
    return
  }
  alert('密码修改成功')
  passwordForm.oldPassword = ''
  passwordForm.newPassword = ''
  passwordForm.confirmPassword = ''
}
</script>

<template>
  <div class="user-center">
    <nav class="user-nav">
      <NuxtLink to="/" class="nav-back">返回首页</NuxtLink>
      <button :class="{ active: activeTab === 'profile' }" @click="activeTab = 'profile'">个人资料</button>
      <button :class="{ active: activeTab === 'password' }" @click="activeTab = 'password'">修改密码</button>
      <button :class="{ active: activeTab === 'articles' }" @click="activeTab = 'articles'">我的文章</button>
    </nav>

    <div class="user-content">
      <section v-if="activeTab === 'profile'" class="profile-section">
        <h2>个人资料</h2>
        <form @submit.prevent="handleUpdateProfile">
          <div class="form-group">
            <label>用户名</label>
            <input v-model="profile.username" type="text" />
          </div>
          <div class="form-group">
            <label>邮箱</label>
            <input v-model="profile.email" type="email" />
          </div>
          <div class="form-group">
            <label>昵称</label>
            <input v-model="profile.nickname" type="text" />
          </div>
          <div class="form-group">
            <button type="submit" class="btn-primary">保存修改</button>
          </div>
        </form>
      </section>

      <section v-if="activeTab === 'password'" class="password-section">
        <h2>修改密码</h2>
        <form @submit.prevent="handleChangePassword">
          <div class="form-group">
            <label>旧密码</label>
            <input v-model="passwordForm.oldPassword" type="password" />
          </div>
          <div class="form-group">
            <label>新密码</label>
            <input v-model="passwordForm.newPassword" type="password" />
          </div>
          <div class="form-group">
            <label>确认密码</label>
            <input v-model="passwordForm.confirmPassword" type="password" />
          </div>
          <div class="form-group">
            <button type="submit" class="btn-primary">修改密码</button>
          </div>
        </form>
      </section>

      <section v-if="activeTab === 'articles'" class="articles-section">
        <h2>我的文章</h2>
        <div class="placeholder">
          <p>文章列表开发中...</p>
        </div>
      </section>
    </div>
  </div>
</template>

<style scoped>
.user-center {
  max-width: 800px;
  margin: 40px auto;
  padding: 0 24px;
}

.user-nav {
  display: flex;
  gap: 16px;
  margin-bottom: 32px;
  border-bottom: 1px solid #e5e7eb;
  padding-bottom: 16px;
}

.user-nav button,
.user-nav .nav-back {
  padding: 8px 16px;
  border: none;
  background: none;
  color: #6b7280;
  cursor: pointer;
  text-decoration: none;
  border-radius: 6px;
  transition: all 0.2s;
}

.user-nav button:hover,
.user-nav .nav-back:hover {
  background: #f3f4f6;
  color: #111827;
}

.user-nav button.active {
  background: #667eea;
  color: white;
}

.user-content h2 {
  font-size: 24px;
  margin-bottom: 24px;
  color: #111827;
}

.form-group {
  margin-bottom: 20px;
}

.form-group label {
  display: block;
  margin-bottom: 8px;
  font-weight: 500;
  color: #374151;
}

.form-group input {
  width: 100%;
  padding: 10px 12px;
  border: 1px solid #d1d5db;
  border-radius: 6px;
  font-size: 14px;
}

.form-group input:focus {
  outline: none;
  border-color: #667eea;
  box-shadow: 0 0 0 3px rgba(102, 126, 234, 0.1);
}

.btn-primary {
  background: #667eea;
  color: white;
  border: none;
  padding: 10px 24px;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
}

.btn-primary:hover {
  background: #5a67d8;
}

.placeholder {
  text-align: center;
  padding: 48px;
  color: #9ca3af;
  background: #f9fafb;
  border-radius: 8px;
}
</style>