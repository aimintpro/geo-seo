<template>
  <div class="space-y-6">
    <div class="card">
      <h3 class="text-lg font-semibold mb-4">SEO 全局设置</h3>
      <div class="space-y-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">站点名称</label>
          <input v-model="settings.site_name" type="text" class="input" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">站点描述</label>
          <textarea v-model="settings.site_description" class="input h-20"></textarea>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">站点 URL</label>
          <input v-model="settings.site_url" type="text" class="input" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">默认 SEO 标题</label>
          <input v-model="settings.default_seo_title" type="text" class="input" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">默认 SEO 描述</label>
          <textarea v-model="settings.default_seo_description" class="input h-20"></textarea>
        </div>
      </div>
    </div>
    
    <div class="card">
      <h3 class="text-lg font-semibold mb-4">GEO 设置</h3>
      <div class="space-y-4">
        <div class="flex items-center">
          <input v-model="settings.geo_enabled" type="checkbox" id="geo_enabled" class="w-4 h-4 text-primary-600 border-gray-300 rounded focus:ring-primary-500" />
          <label for="geo_enabled" class="ml-2 text-sm text-gray-700">
            启用 GEO (AI 优化) 功能
          </label>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">默认 AI 摘要长度</label>
          <input v-model="settings.ai_summary_length" type="number" class="input w-32" />
        </div>
      </div>
    </div>
    
    <div class="flex justify-end">
      <button @click="saveSettings" class="btn-primary">
        保存设置
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive } from 'vue';

const settings = reactive({
  site_name: 'AI Nav Site',
  site_description: 'Your AI Tools Navigation Hub',
  site_url: 'https://ai-nav-site.com',
  default_seo_title: 'AI Nav Site',
  default_seo_description: '探索最新的人工智能工具和资源',
  geo_enabled: true,
  ai_summary_length: 200,
});

function saveSettings() {
  console.log('Save settings:', settings);
}
</script>
