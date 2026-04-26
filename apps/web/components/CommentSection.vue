<script setup lang="ts">
const { isLoggedIn, user } = useAuth()

defineProps<{
  articleSlug: string
}>()

type Comment = {
  id: number
  author: string
  avatar: string
  content: string
  createdAt: string
  likes: number
}

const comments = ref<Comment[]>([
  {
    id: 1,
    author: '技术小达人',
    avatar: '👨‍💻',
    content: '这篇文章讲解得很清晰，特别是关于SEO优化的部分，受益匪浅！',
    createdAt: '2024-01-15 14:30',
    likes: 12
  },
  {
    id: 2,
    author: '运营新手',
    avatar: '📈',
    content: '感谢分享，已经按照教程操作了，效果还不错！',
    createdAt: '2024-01-14 09:20',
    likes: 8
  },
  {
    id: 3,
    author: '跨境老王',
    avatar: '🌐',
    content: '希望作者能多更新一些关于AI在SEO中应用的实战技巧',
    createdAt: '2024-01-13 18:45',
    likes: 5
  }
])

const newComment = ref('')
const isSubmitting = ref(false)

const handleSubmit = async () => {
  if (!newComment.value.trim()) return
  
  isSubmitting.value = true
  
  setTimeout(() => {
    comments.value.unshift({
      id: Date.now(),
      author: user.value?.username || '当前用户',
      avatar: '👤',
      content: newComment.value,
      createdAt: new Date().toLocaleString('zh-CN'),
      likes: 0
    })
    newComment.value = ''
    isSubmitting.value = false
  }, 500)
}

const formatDate = (dateStr: string) => {
  const date = new Date(dateStr)
  const now = new Date()
  const diff = now.getTime() - date.getTime()
  const days = Math.floor(diff / (1000 * 60 * 60 * 24))
  
  if (days === 0) return '今天'
  if (days === 1) return '昨天'
  if (days < 7) return `${days}天前`
  return dateStr
}
</script>

<template>
  <section class="comments-section">
    <header class="comments-header">
      <h2>评论 <span class="comments-count">{{ comments.length }}</span></h2>
    </header>

    <div class="comment-form">
      <div v-if="!isLoggedIn" class="login-prompt">
        <div class="login-info">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"/>
            <circle cx="12" cy="7" r="4"/>
          </svg>
          <span>登录后参与评论讨论</span>
        </div>
        <div class="login-actions">
          <NuxtLink to="/login" class="login-btn">登录</NuxtLink>
          <NuxtLink to="/register" class="register-btn">注册</NuxtLink>
        </div>
      </div>
      <div v-else class="form-wrapper">
        <textarea
          v-model="newComment"
          class="comment-textarea"
          placeholder="写下你的评论..."
          rows="4"
        ></textarea>
        <div class="form-actions">
          <span class="char-count">{{ newComment.length }}/500</span>
          <button 
            class="submit-btn"
            :disabled="!newComment.trim() || isSubmitting"
            @click="handleSubmit"
          >
            {{ isSubmitting ? '发布中...' : '发表评论' }}
          </button>
        </div>
      </div>
    </div>

    <div class="comments-list">
      <article v-for="comment in comments" :key="comment.id" class="comment-item">
        <div class="comment-avatar">{{ comment.avatar }}</div>
        <div class="comment-body">
          <header class="comment-meta">
            <span class="comment-author">{{ comment.author }}</span>
            <span class="comment-time">{{ formatDate(comment.createdAt) }}</span>
          </header>
          <p class="comment-content">{{ comment.content }}</p>
          <div class="comment-actions">
            <button class="action-btn">
              <span>👍</span>
              <span>{{ comment.likes }}</span>
            </button>
            <button class="action-btn">回复</button>
          </div>
        </div>
      </article>
    </div>
  </section>
</template>

<style scoped>
.comments-section {
  margin-top: 48px;
  padding-top: 32px;
  border-top: 1px solid rgba(229, 231, 235, 0.8);
}

.comments-header {
  margin-bottom: 24px;
}

.comments-header h2 {
  margin: 0;
  font-size: 22px;
  color: #1f2937;
}

.comments-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 28px;
  height: 28px;
  padding: 0 10px;
  margin-left: 10px;
  border-radius: 999px;
  background: linear-gradient(135deg, #ff7a18 0%, #f35334 100%);
  color: white;
  font-size: 14px;
  font-weight: 600;
}

.comment-form {
  margin-bottom: 32px;
}

.login-prompt {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20px 24px;
  background: #fff;
  border: 1px solid rgba(229, 231, 235, 0.9);
  border-radius: 16px;
  box-shadow: 0 12px 40px rgba(15, 23, 42, 0.06);
}

.login-info {
  display: flex;
  align-items: center;
  gap: 10px;
  color: #6b7280;
  font-size: 15px;
}

.login-info svg {
  color: #f35334;
}

.login-actions {
  display: flex;
  gap: 12px;
}

.login-btn {
  padding: 10px 24px;
  background: linear-gradient(135deg, #ff7a18 0%, #f35334 100%);
  color: white;
  border-radius: 12px;
  font-size: 14px;
  font-weight: 500;
  text-decoration: none;
  transition: all 0.2s ease;
}

.login-btn:hover {
  transform: scale(1.05);
  box-shadow: 0 4px 12px rgba(255, 122, 24, 0.3);
}

.register-btn {
  padding: 10px 24px;
  background: white;
  color: #f35334;
  border: 1px solid #f35334;
  border-radius: 12px;
  font-size: 14px;
  font-weight: 500;
  text-decoration: none;
  transition: all 0.2s ease;
}

.register-btn:hover {
  background: #fef2f2;
  transform: scale(1.05);
}

.form-wrapper {
  background: #fff;
  border: 1px solid rgba(229, 231, 235, 0.9);
  border-radius: 16px;
  padding: 20px;
  box-shadow: 0 12px 40px rgba(15, 23, 42, 0.06);
}

.comment-textarea {
  width: 100%;
  min-height: 120px;
  padding: 14px;
  border: 1px solid var(--border);
  border-radius: 12px;
  font-size: 15px;
  line-height: 1.6;
  resize: vertical;
  font-family: inherit;
  transition: all 0.2s;
}

.comment-textarea:focus {
  outline: none;
  border-color: #ff7a18;
  box-shadow: 0 0 0 3px rgba(255, 122, 24, 0.1);
}

.form-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 12px;
}

.char-count {
  font-size: 13px;
  color: #9ca3af;
}

.submit-btn {
  padding: 10px 24px;
  background: linear-gradient(135deg, #ff7a18 0%, #f35334 100%);
  color: white;
  border: none;
  border-radius: 12px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s ease;
}

.submit-btn:hover:not(:disabled) {
  transform: scale(1.05);
  box-shadow: 0 4px 12px rgba(255, 122, 24, 0.3);
}

.submit-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.comments-list {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.comment-item {
  display: flex;
  gap: 16px;
  padding: 20px;
  background: #fff;
  border: 1px solid rgba(229, 231, 235, 0.9);
  border-radius: 16px;
  box-shadow: 0 12px 40px rgba(15, 23, 42, 0.06);
  transition: all 0.2s ease;
}

.comment-item:hover {
  border-color: #fed7aa;
  box-shadow: 0 16px 48px rgba(15, 23, 42, 0.08);
}

.comment-avatar {
  flex-shrink: 0;
  width: 48px;
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24px;
  background: linear-gradient(135deg, #ff7a18 0%, #f35334 100%);
  border-radius: 12px;
}

.comment-body {
  flex: 1;
  min-width: 0;
}

.comment-meta {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 10px;
}

.comment-author {
  font-weight: 600;
  color: #1f2937;
  font-size: 15px;
}

.comment-time {
  font-size: 13px;
  color: #9ca3af;
}

.comment-content {
  margin: 0 0 12px;
  font-size: 15px;
  line-height: 1.6;
  color: #374151;
}

.comment-actions {
  display: flex;
  gap: 16px;
}

.action-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  border: 1px solid var(--border);
  background: transparent;
  border-radius: 8px;
  font-size: 13px;
  color: #6b7280;
  cursor: pointer;
  transition: all 0.2s;
}

.action-btn:hover {
  border-color: #ff7a18;
  color: #ff7a18;
  background: rgba(255, 122, 24, 0.05);
}

@media (max-width: 640px) {
  .login-prompt {
    flex-direction: column;
    gap: 16px;
    text-align: center;
  }
  
  .login-info {
    flex-direction: column;
  }
  
  .login-actions {
    width: 100%;
    justify-content: center;
  }
  
  .comment-item {
    flex-direction: column;
    gap: 12px;
  }

  .comment-avatar {
    width: 40px;
    height: 40px;
    font-size: 20px;
  }
}
</style>