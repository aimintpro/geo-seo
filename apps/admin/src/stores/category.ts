import { defineStore } from 'pinia'
import { ref } from 'vue'

export interface Category {
  id: number
  name: string
  slug: string
  count: number
  sort: number
  createdAt: string
}

export const useCategoryStore = defineStore('category', () => {
  const categories = ref<Category[]>([])
  const loading = ref(false)

  function setCategories(list: Category[]) {
    categories.value = list
  }

  function addCategory(category: Category) {
    categories.value.push(category)
  }

  function updateCategory(id: number, updates: Partial<Category>) {
    const idx = categories.value.findIndex(c => c.id === id)
    if (idx > -1) {
      categories.value[idx] = { ...categories.value[idx], ...updates }
    }
  }

  function deleteCategory(id: number) {
    const idx = categories.value.findIndex(c => c.id === id)
    if (idx > -1) {
      categories.value.splice(idx, 1)
    }
  }

  function setLoading(value: boolean) {
    loading.value = value
  }

  return {
    categories,
    loading,
    setCategories,
    addCategory,
    updateCategory,
    deleteCategory,
    setLoading
  }
})