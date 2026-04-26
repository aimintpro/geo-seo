<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h2 class="text-lg font-semibold">导航设置</h2>
      <button @click="showForm = true" class="btn-primary">
        添加导航项
      </button>
    </div>
    
    <div class="card">
      <div class="space-y-4">
        <div v-for="(item, index) in navItems" :key="item.id" class="flex items-center gap-4 p-4 border rounded-lg">
          <div class="flex items-center justify-center w-8 h-8 bg-gray-100 rounded">
            {{ index + 1 }}
          </div>
          <div class="flex-1 grid grid-cols-4 gap-4">
            <input v-model="item.label" type="text" class="input" placeholder="标签" />
            <input v-model="item.path" type="text" class="input" placeholder="路径" />
            <input v-model="item.icon" type="text" class="input" placeholder="图标" />
            <select v-model="item.type" class="input">
              <option value="link">链接</option>
              <option value="category">分类</option>
              <option value="page">页面</option>
            </select>
          </div>
          <div class="flex items-center space-x-2">
            <button @click="toggleStatus(item)" class="text-gray-400 hover:text-primary-600">
              <svg v-if="item.status === 'active'" class="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
                <path fill-rule="evenodd" d="M10 9a3 3 0 100-6 3 3 0 000 6zm-7 9a7 7 0 1114 0H3z" clip-rule="evenodd" />
              </svg>
              <svg v-else class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13.875 18.825A10.05 10.05 0 0112 19c-4.478 0-8.268-2.943-9.543-7a9.97 9.97 0 011.563-3.029m5.858.908a3 3 0 114.243 4.243M9.878 9.878l4.242 4.242M9.88 9.88l-3.29-3.29m7.532 7.532l3.29 3.29M3 3l3.59 3.59m0 0A9.953 9.953 0 0112 5c4.478 0 8.268 2.943 9.543 7a10.025 10.025 0 01-4.132 5.411m0 0L21 21" />
              </svg>
            </button>
            <button @click="deleteNav(item.id)" class="text-gray-400 hover:text-red-600">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
              </svg>
            </button>
          </div>
        </div>
      </div>
      
      <div v-if="navItems.length > 0" class="mt-4 flex justify-end">
        <button @click="saveNav" class="btn-primary">
          保存更改
        </button>
      </div>
    </div>
    
    <div v-if="showForm" class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center">
      <div class="bg-white rounded-lg p-6 w-full max-w-md">
        <h3 class="text-lg font-semibold mb-4">添加导航项</h3>
        <form @submit.prevent="handleAdd" class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">标签</label>
            <input v-model="form.label" type="text" class="input" required />
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">路径</label>
            <input v-model="form.path" type="text" class="input" required />
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">类型</label>
            <select v-model="form.type" class="input">
              <option value="link">链接</option>
              <option value="category">分类</option>
              <option value="page">页面</option>
            </select>
          </div>
          <div class="flex space-x-2">
            <button type="submit" class="btn-primary flex-1">添加</button>
            <button type="button" @click="showForm = false" class="btn-secondary flex-1">取消</button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue';

const showForm = ref(false);

const navItems = ref([
  { id: 1, label: '首页', path: '/', icon: 'home', type: 'link', status: 'active', order: 1 },
  { id: 2, label: '博客', path: '/blog', icon: 'blog', type: 'link', status: 'active', order: 2 },
  { id: 3, label: '导航', path: '/nav', icon: 'compass', type: 'link', status: 'active', order: 3 },
  { id: 4, label: '关于', path: '/about', icon: 'user', type: 'page', status: 'active', order: 4 },
]);

const form = reactive({
  label: '',
  path: '',
  type: 'link',
});

function toggleStatus(item: any) {
  item.status = item.status === 'active' ? 'inactive' : 'active';
}

function deleteNav(id: number) {
  if (confirm('确定要删除这个导航项吗？')) {
    navItems.value = navItems.value.filter(item => item.id !== id);
  }
}

function handleAdd() {
  console.log('Add nav:', form);
  showForm.value = false;
  form.label = '';
  form.path = '';
  form.type = 'link';
}

function saveNav() {
  console.log('Save nav:', navItems.value);
}
</script>
