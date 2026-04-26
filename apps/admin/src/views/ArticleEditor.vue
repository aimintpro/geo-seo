<template>
  <div class="space-y-6">
    <form @submit.prevent="handleSubmit" class="grid grid-cols-3 gap-6">
      <div class="col-span-2 space-y-6">
        <div class="card">
          <h3 class="text-lg font-semibold mb-4">文章内容</h3>
          
          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">标题</label>
              <input v-model="form.title" type="text" class="input" placeholder="输入文章标题" required />
            </div>
            
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">别名 (Slug)</label>
              <input v-model="form.slug" type="text" class="input" placeholder="article-slug" />
            </div>
            
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">摘要</label>
              <textarea v-model="form.excerpt" class="input h-24" placeholder="文章摘要"></textarea>
            </div>
            
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">内容</label>
              <textarea v-model="form.content" class="input h-96" placeholder="文章内容（支持 Markdown）"></textarea>
            </div>
          </div>
        </div>
        
        <div class="card">
          <h3 class="text-lg font-semibold mb-4">SEO 设置</h3>
          
          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">SEO 标题</label>
              <input v-model="form.seo_title" type="text" class="input" placeholder="SEO 标题" />
            </div>
            
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">SEO 描述</label>
              <textarea v-model="form.seo_description" class="input h-24" placeholder="SEO 描述（150-160字符）"></textarea>
            </div>
          </div>
        </div>
        
        <div class="card">
          <h3 class="text-lg font-semibold mb-4">GEO 设置 (AI 优化)</h3>
          
          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">AI 摘要</label>
              <textarea v-model="form.ai_summary" class="input h-24" placeholder="AI 生成的内容摘要"></textarea>
            </div>
            
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">关键要点</label>
              <input v-model="form.key_takeaways" type="text" class="input" placeholder="要点1, 要点2, 要点3" />
            </div>
            
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">FAQ 项目</label>
              <div class="space-y-2">
                <div v-for="(faq, index) in form.faq_items" :key="index" class="flex gap-2">
                  <input v-model="faq.question" type="text" class="input flex-1" placeholder="问题" />
                  <input v-model="faq.answer" type="text" class="input flex-1" placeholder="答案" />
                  <button @click="removeFaq(index)" type="button" class="btn-secondary px-3">删除</button>
                </div>
                <button @click="addFaq" type="button" class="btn-secondary">添加 FAQ</button>
              </div>
            </div>
          </div>
        </div>
      </div>
      
      <div class="space-y-6">
        <div class="card">
          <h3 class="text-lg font-semibold mb-4">发布设置</h3>
          
          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">状态</label>
              <select v-model="form.status" class="input">
                <option value="draft">草稿</option>
                <option value="published">已发布</option>
              </select>
            </div>
            
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">分类</label>
              <select v-model="form.category_id" class="input">
                <option value="">选择分类</option>
                <option v-for="cat in categories" :key="cat.id" :value="cat.id">
                  {{ cat.name }}
                </option>
              </select>
            </div>
            
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">标签</label>
              <select v-model="form.tag_ids" multiple class="input h-24">
                <option v-for="tag in tags" :key="tag.id" :value="tag.id">
                  {{ tag.name }}
                </option>
              </select>
            </div>
          </div>
        </div>
        
        <div class="card">
          <h3 class="text-lg font-semibold mb-4">封面图片</h3>
          <input type="text" v-model="form.cover_image" class="input mb-2" placeholder="图片 URL" />
          <div v-if="form.cover_image" class="mt-2">
            <img :src="form.cover_image" class="w-full h-40 object-cover rounded" />
          </div>
        </div>
        
        <div class="flex space-x-2">
          <button type="submit" class="btn-primary flex-1">
            {{ isEditing ? '保存修改' : '创建文章' }}
          </button>
          <button type="button" @click="$router.back()" class="btn-secondary">
            取消
          </button>
        </div>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue';
import { useRoute, useRouter } from 'vue-router';

const route = useRoute();
const router = useRouter();

const isEditing = computed(() => !!route.params.id);

const form = reactive({
  title: '',
  slug: '',
  excerpt: '',
  content: '',
  status: 'draft',
  category_id: '',
  tag_ids: [] as number[],
  cover_image: '',
  seo_title: '',
  seo_description: '',
  ai_summary: '',
  key_takeaways: '',
  faq_items: [] as { question: string; answer: string }[],
});

const categories = ref([
  { id: 1, name: '前端开发' },
  { id: 2, name: '后端开发' },
  { id: 3, name: 'AI' },
  { id: 4, name: 'SEO' },
]);

const tags = ref([
  { id: 1, name: 'Astro' },
  { id: 2, name: 'Vue' },
  { id: 3, name: 'Go' },
  { id: 4, name: 'React' },
]);

function addFaq() {
  form.faq_items.push({ question: '', answer: '' });
}

function removeFaq(index: number) {
  form.faq_items.splice(index, 1);
}

function handleSubmit() {
  console.log('Submit article:', form);
  router.push('/articles');
}
</script>
