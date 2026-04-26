<script setup lang="ts">
const route = useRoute()
const mobileMenuOpen = ref(false)
const config = useRuntimeConfig()

type NavItem = {
  id: number
  label: string
  to: string
  icon?: string
  children?: Array<{ id: number; label: string; to: string }>
}

type FooterLink = {
  label: string
  to: string
}

type FooterColumn = {
  title: string
  links: FooterLink[]
}

type SocialLinks = {
  telegram?: string
  email?: string
  github?: string
}

type FooterConfig = {
  brandName: string
  brandDescription: string
  columns: FooterColumn[]
  socialLinks: SocialLinks
  copyright: string
  icpNumber: string
  policeNumber?: string
}

const { data: navData } = await useFetch('/api/public/nav', {
  key: 'nav-config'
})

const { data: footerData } = await useFetch('/api/public/footer', {
  key: 'footer-config'
})

const navItems = computed<NavItem[]>(() => {
  if (navData.value?.data) {
    return navData.value.data
  }
  return [
    { id: 1, label: '首页', to: '/' },
    { id: 2, label: 'X导航', to: '/nav' },
    { id: 3, label: 'X站源码', to: '/category/source' },
    { id: 4, label: 'X站教程', to: '/category/tutorial' },
    { id: 5, label: 'X站运营', to: '/category/operation' },
    { id: 6, label: '专题列表', to: '/topic' },
    { id: 7, label: '关于我们', to: '/about' }
  ]
})

const footerConfig = computed<FooterConfig>(() => {
  if (footerData.value?.data) {
    return footerData.value.data
  }
  return {
    brandName: 'AI Blog Platform',
    brandDescription: '面向SEO/GEO的内容平台脚手架',
    columns: [],
    socialLinks: {},
    copyright: '© 2024 AI Blog Platform. All rights reserved.',
    icpNumber: ''
  }
})

const siteUrl = config.public.siteUrl || 'http://localhost:3000'
const siteName = config.public.siteName || 'AI Blog Platform'

const websiteJsonLd = {
  '@context': 'https://schema.org',
  '@type': 'WebSite',
  name: siteName,
  url: siteUrl,
  description: '面向SEO/GEO的内容平台脚手架，精选优质工具导航，助力高效运营',
  potentialAction: {
    '@type': 'SearchAction',
    target: {
      '@type': 'EntryPoint',
      urlTemplate: `${siteUrl}/search?q={search_term_string}`
    },
    'query-input': 'required name=search_term_string'
  },
  publisher: {
    '@type': 'Organization',
    name: 'AI Blog Platform',
    url: siteUrl
  }
}

useHead({
  script: [
    {
      type: 'application/ld+json',
      children: JSON.stringify(websiteJsonLd)
    }
  ]
})

const isActive = (item: NavItem) => route.path === item.to || route.path.startsWith(`${item.to}/`)

const toggleMobileMenu = () => {
  mobileMenuOpen.value = !mobileMenuOpen.value
  if (mobileMenuOpen.value) {
    document.body.style.overflow = 'hidden'
  } else {
    document.body.style.overflow = ''
  }
}

const closeMobileMenu = () => {
  mobileMenuOpen.value = false
  document.body.style.overflow = ''
}

watch(() => route.path, () => {
  closeMobileMenu()
})
</script>

<template>
  <div class="site-shell">
    <header class="site-header">
      <div class="container header-inner">
        <NuxtLink to="/" class="brand">
          <span class="brand-mark">AI</span>
          <span class="brand-text">Blog Platform</span>
        </NuxtLink>

        <button class="mobile-nav-toggle" @click="toggleMobileMenu" aria-label="菜单">
          <span v-if="!mobileMenuOpen">☰</span>
          <span v-else>✕</span>
        </button>

        <nav class="main-nav" :class="{ active: mobileMenuOpen }">
          <div class="mobile-nav-header">
            <span class="mobile-nav-title">菜单</span>
            <button class="mobile-nav-close" @click="closeMobileMenu" aria-label="关闭菜单">✕</button>
          </div>
          <div
            v-for="item in navItems"
            :key="item.id"
            class="nav-item"
            :class="{ 'has-dropdown': item.children?.length }"
          >
            <NuxtLink
              :to="item.to"
              class="nav-link"
              :class="{ active: isActive(item) }"
              @click="closeMobileMenu"
            >
              {{ item.label }}
              <span v-if="item.children?.length" class="nav-arrow">▼</span>
            </NuxtLink>
            <div v-if="item.children?.length" class="nav-dropdown-wrapper">
              <div class="nav-dropdown">
                <NuxtLink
                  v-for="child in item.children"
                  :key="child.id"
                  :to="child.to"
                  class="nav-dropdown-link"
                  @click="closeMobileMenu"
                >
                  {{ child.label }}
                </NuxtLink>
              </div>
            </div>
          </div>
        </nav>

        <div v-if="mobileMenuOpen" class="mobile-nav-overlay" @click="closeMobileMenu"></div>

        <div class="header-actions">
          <NuxtLink to="/login" class="text-link">登录</NuxtLink>
          <NuxtLink to="/register" class="cta-link">注册</NuxtLink>
        </div>
      </div>
    </header>

    <main class="site-main">
      <div class="container">
        <slot />
      </div>
    </main>

    <footer class="site-footer">
      <div class="container">
        <div class="footer-main">
          <div class="footer-brand">
            <h3>{{ footerConfig.brandName }}</h3>
            <p>{{ footerConfig.brandDescription }}</p>
            <div class="footer-social">
              <a v-if="footerConfig.socialLinks?.telegram" :href="footerConfig.socialLinks.telegram" target="_blank" rel="noopener noreferrer" class="social-btn" title="Telegram">
                <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
                  <path d="M11.944 0A12 12 0 0 0 0 12a12 12 0 0 0 12 12 12 12 0 0 0 12-12A12 12 0 0 0 12 0a12 12 0 0 0-.056 0zm4.962 7.224c.1-.002.321.023.465.14a.506.506 0 0 1 .171.325c.016.093.036.306.02.472-.18 1.898-.962 6.502-1.36 8.627-.168.9-.499 1.201-.82 1.23-.696.065-1.225-.46-1.9-.902-1.056-.693-1.653-1.124-2.678-1.8-1.185-.78-.417-1.21.258-1.91.177-.184 3.247-2.977 3.307-3.23.007-.032.014-.15-.056-.212s-.174-.041-.249-.024c-.106.024-1.793 1.14-5.061 3.345-.48.33-.913.49-1.302.48-.428-.008-1.252-.241-1.865-.44-.752-.245-1.349-.374-1.297-.789.027-.216.325-.437.893-.663 3.498-1.524 5.83-2.529 6.998-3.014 3.332-1.386 4.025-1.627 4.476-1.635z"/>
                </svg>
                <span>Telegram</span>
              </a>
              <a v-if="footerConfig.socialLinks?.email" :href="`mailto:${footerConfig.socialLinks.email}`" class="social-btn" title="邮箱">
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <rect width="20" height="16" x="2" y="4" rx="2"/>
                  <path d="m22 7-8.97 5.7a1.94 1.94 0 0 1-2.06 0L2 7"/>
                </svg>
                <span>邮箱</span>
              </a>
              <a v-if="footerConfig.socialLinks?.github" :href="footerConfig.socialLinks.github" target="_blank" rel="noopener noreferrer" class="social-btn" title="GitHub">
                <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
                  <path d="M12 0C5.37 0 0 5.37 0 12c0 5.31 3.435 9.795 8.205 11.385.6.105.825-.255.825-.57 0-.285-.015-1.23-.015-2.235-3.015.555-3.795-.735-4.035-1.41-.135-.345-.72-1.41-1.23-1.695-.42-.225-1.02-.78-.015-.795.945-.015 1.62.87 1.845 1.23 1.08 1.815 2.805 1.305 3.495.99.105-.78.42-1.305.765-1.605-2.67-.3-5.46-1.335-5.46-5.925 0-1.305.465-2.385 1.23-3.225-.12-.3-.54-1.53.12-3.18 0 0 1.005-.315 3.3 1.23.96-.27 1.98-.405 3-.405s2.055.135 3 .405c2.295-1.56 3.3-1.23 3.3-1.23.66 1.65.24 2.88.12 3.18.765.84 1.23 1.905 1.23 3.225 0 4.605-2.805 5.625-5.475 5.925.435.375.81 1.095.81 2.22 0 1.605-.015 2.895-.015 3.3 0 .315.225.69.825.57A12.02 12.02 0 0 0 24 12c0-6.63-5.37-12-12-12z"/>
                </svg>
                <span>GitHub</span>
              </a>
            </div>
          </div>

          <div class="footer-links">
            <div v-for="column in footerConfig.columns" :key="column.title" class="footer-column">
              <h4>{{ column.title }}</h4>
              <ul>
                <li v-for="link in column.links" :key="link.to">
                  <NuxtLink :to="link.to">{{ link.label }}</NuxtLink>
                </li>
              </ul>
            </div>
          </div>
        </div>

        <div class="footer-bottom">
          <p>{{ footerConfig.copyright }}</p>
          <p v-if="footerConfig.icpNumber" class="footer-beian">备案号：{{ footerConfig.icpNumber }}</p>
        </div>
      </div>
    </footer>
  </div>
</template>