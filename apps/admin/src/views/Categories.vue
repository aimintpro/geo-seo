<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h2 class="text-lg font-semibold">分类列表</h2>
      <button @click="showForm = true" class="btn-primary">
        添加分类
      </button>
    </div>
    
    <div class="card">
      <div class="overflow-x-auto">
        <table class="w-full">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">名称</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">别名</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">描述</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">排序</th>
              <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">操作</th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr v-for="category in categories" :key="category.id">
              <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">{{ category.name }}</td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">{{ category.slug }}</td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">{{ category.description }}</td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">{{ category.order }}</td>
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                <button @click="editCategory(category)" class="text-primary-600 hover:text-primary-900 mr-3">编辑</button>
                <button @click="deleteCategory(category.id)" class="text-red-600 hover:text-red-900">删除</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
    
    <div v-if="showForm" class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center">
      <div class="bg-white rounded-lg p-6 w-full max-w-md">
        <h3 class="text-lg font-semibold mb-4">{{ editingCategory ? '编辑分类' : '添加分类' }}</h3>
        <form @submit.prevent="handleSubmit" class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">名称</label>
            <input v-model="form.name" type="text" class="input" required />
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">别名</label>
            <input v-model="form.slug" type="text" class="input" />
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">描述</label>
            <textarea v-model="form.description" class="input h-20"></textarea>
          </div>
          <div class="flex space-x-2">
            <button type="submit" class="btn-primary flex-1">保存</button>
            <button type="button" @click="closeForm" class="btn-secondary flex-1">取消</button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue';

const showForm = ref(false);
const editingCategory = ref<any>(null);

const form = reactive({
  name: '',
  slug: '',
  description: '',
});

const categories = ref([
  { id: 1, name: '前端开发', slug: 'frontend', description: '前端技术文章', order: 1 },
  { id: 2, name: '后端开发', slug: 'backend', description: '后端技术文章', order: 2 },
  { id: 3, name: 'AI', slug: 'ai', description: '人工智能相关文章', order: 3 },
  { id: 4, name: 'SEO', slug: 'seo', description: 'SEO 优化相关文章', order: 4 },
]);

function editCategory(category: any) {
  editingCategory.value = category;
  form.name = category.name;
  form.slug = category.slug;
  form.description = category.description;
  showForm.value = true;
}

function closeForm() {
  showForm.value = false;
  editingCategory.value = null;
  form.name = '';
  form.slug = '';
  form.description = '';
}

function handleSubmit() {
  console.log('Submit category:', form, editingCategory.value);
  closeForm();
}

function deleteCategory(id: number) {
  if (confirm('确定要删除这个分类吗？')) {
    console.log('Delete category:', id);
  }
}
</script>
