<template>
  <div class="space-y-6">
    <div class="card">
      <h3 class="text-lg font-semibold mb-4">品牌信息</h3>
      <div class="grid grid-cols-2 gap-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">品牌名称</label>
          <input v-model="footer.brand_name" type="text" class="input" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">品牌 Logo</label>
          <input v-model="footer.brand_logo" type="text" class="input" placeholder="Logo URL" />
        </div>
        <div class="col-span-2">
          <label class="block text-sm font-medium text-gray-700 mb-2">品牌描述</label>
          <textarea v-model="footer.brand_desc" class="input h-20"></textarea>
        </div>
        <div class="col-span-2">
          <label class="block text-sm font-medium text-gray-700 mb-2">版权信息</label>
          <input v-model="footer.copyright" type="text" class="input" placeholder="© 2024 AI Nav Site. All rights reserved." />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">ICP 备案号</label>
          <input v-model="footer.icp_number" type="text" class="input" />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">公安备案号</label>
          <input v-model="footer.police_number" type="text" class="input" />
        </div>
      </div>
    </div>
    
    <div class="card">
      <div class="flex items-center justify-between mb-4">
        <h3 class="text-lg font-semibold">Footer 列</h3>
        <button @click="addColumn" class="btn-secondary">添加列</button>
      </div>
      
      <div class="space-y-4">
        <div v-for="(column, index) in footer.columns" :key="index" class="border rounded-lg p-4">
          <div class="flex items-center justify-between mb-4">
            <input v-model="column.title" type="text" class="input flex-1" placeholder="列标题" />
            <button @click="removeColumn(index)" class="text-red-600 hover:text-red-900 ml-4">删除</button>
          </div>
          
          <div class="space-y-2">
            <div v-for="(link, linkIndex) in column.links" :key="linkIndex" class="flex gap-2">
              <input v-model="link.title" type="text" class="input flex-1" placeholder="链接标题" />
              <input v-model="link.url" type="text" class="input flex-1" placeholder="链接 URL" />
              <button @click="removeLink(column, linkIndex)" class="text-red-600 hover:text-red-900">删除</button>
            </div>
            <button @click="addLink(column)" class="text-sm text-primary-600 hover:text-primary-700">
              + 添加链接
            </button>
          </div>
        </div>
      </div>
    </div>
    
    <div class="card">
      <h3 class="text-lg font-semibold mb-4">社交链接</h3>
      <div class="space-y-4">
        <div v-for="(link, index) in footer.social_links" :key="index" class="flex gap-2">
          <input v-model="link.name" type="text" class="input flex-1" placeholder="名称" />
          <input v-model="link.url" type="text" class="input flex-1" placeholder="URL" />
          <button @click="removeSocialLink(index)" class="text-red-600 hover:text-red-900">删除</button>
        </div>
        <button @click="addSocialLink" class="text-sm text-primary-600 hover:text-primary-700">
          + 添加社交链接
        </button>
      </div>
    </div>
    
    <div class="flex justify-end">
      <button @click="saveFooter" class="btn-primary">
        保存更改
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive } from 'vue';

const footer = reactive({
  brand_name: 'AI Nav Site',
  brand_logo: '',
  brand_desc: 'Your AI Tools Navigation Hub',
  copyright: '© 2024 AI Nav Site. All rights reserved.',
  icp_number: '',
  police_number: '',
  columns: [
    {
      title: '导航',
      links: [
        { title: '首页', url: '/' },
        { title: '博客', url: '/blog' },
        { title: '关于', url: '/about' },
      ],
    },
    {
      title: '资源',
      links: [
        { title: 'RSS 订阅', url: '/rss.xml' },
        { title: '站点地图', url: '/sitemap.xml' },
      ],
    },
  ],
  social_links: [
    { name: 'GitHub', url: 'https://github.com' },
    { name: 'Twitter', url: 'https://twitter.com' },
  ],
});

function addColumn() {
  footer.columns.push({ title: '', links: [] });
}

function removeColumn(index: number) {
  footer.columns.splice(index, 1);
}

function addLink(column: any) {
  column.links.push({ title: '', url: '' });
}

function removeLink(column: any, index: number) {
  column.links.splice(index, 1);
}

function addSocialLink() {
  footer.social_links.push({ name: '', url: '' });
}

function removeSocialLink(index: number) {
  footer.social_links.splice(index, 1);
}

function saveFooter() {
  console.log('Save footer:', footer);
}
</script>
