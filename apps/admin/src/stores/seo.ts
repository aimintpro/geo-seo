import { defineStore } from 'pinia'
import { ref } from 'vue'

export interface SeoSettings {
  siteName: string
  siteDescription: string
  aiSummaryStrategy: 'summary+faq' | 'summary'
  sitemapAutoUpdate: boolean
  robotsTxtCustom: string
}

export const useSeoStore = defineStore('seo', () => {
  const settings = ref<SeoSettings>({
    siteName: 'AI Blog Platform',
    siteDescription: '一个支持 SEO、GEO、内容管理和数据分析的现代博客系统。',
    aiSummaryStrategy: 'summary+faq',
    sitemapAutoUpdate: true,
    robotsTxtCustom: ''
  })

  function updateSettings(updates: Partial<SeoSettings>) {
    settings.value = { ...settings.value, ...updates }
  }

  function resetSettings() {
    settings.value = {
      siteName: 'AI Blog Platform',
      siteDescription: '一个支持 SEO、GEO、内容管理和数据分析的现代博客系统。',
      aiSummaryStrategy: 'summary+faq',
      sitemapAutoUpdate: true,
      robotsTxtCustom: ''
    }
  }

  return {
    settings,
    updateSettings,
    resetSettings
  }
})