<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h2 class="text-lg font-semibold">标签列表</h2>
      <button @click="showForm = true" class="btn-primary">
        添加标签
      </button>
    </div>
    
    <div class="card">
      <div class="flex flex-wrap gap-2">
        <div v-for="tag in tags" :key="tag.id" class="flex items-center bg-gray-100 rounded-full px-4 py-2">
          <span class="text-gray-700">{{ tag.name }}</span>
          <span class="ml-2 text-gray-400 text-sm">({{ tag.count }})</span>
          <button @click="editTag(tag)" class="ml-2 text-gray-400 hover:text-primary-600">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />
            </svg>
          </button>
          <button @click="deleteTag(tag.id)" class="ml-1 text-gray-400 hover:text-red-600">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>
      </div>
    </div>
    
    <div v-if="showForm" class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center">
      <div class="bg-white rounded-lg p-6 w-full max-w-md">
        <h3 class="text-lg font-semibold mb-4">{{ editingTag ? '编辑标签' : '添加标签' }}</h3>
        <form @submit.prevent="handleSubmit" class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">名称</label>
            <input v-model="form.name" type="text" class="input" required />
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">别名</label>
            <input v-model="form.slug" type="text" class="input" />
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
const editingTag = ref<any>(null);

const form = reactive({
  name: '',
  slug: '',
});

const tags = ref([
  { id: 1, name: 'Astro', slug: 'astro', count: 5 },
  { id: 2, name: 'Vue', slug: 'vue', count: 8 },
  { id: 3, name: 'Go', slug: 'golang', count: 6 },
  { id: 4, name: 'React', slug: 'react', count: 10 },
  { id: 5, name: 'SEO', slug: 'seo', count: 3 },
  { id: 6, name: 'TypeScript', slug: 'typescript', count: 7 },
]);

function editTag(tag: any) {
  editingTag.value = tag;
  form.name = tag.name;
  form.slug = tag.slug;
  showForm.value = true;
}

function closeForm() {
  showForm.value = false;
  editingTag.value = null;
  form.name = '';
  form.slug = '';
}

function handleSubmit() {
  console.log('Submit tag:', form, editingTag.value);
  closeForm();
}

function deleteTag(id: number) {
  if (confirm('确定要删除这个标签吗？')) {
    console.log('Delete tag:', id);
  }
}
</script>
