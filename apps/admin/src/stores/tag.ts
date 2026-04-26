import { defineStore } from 'pinia'
import { ref } from 'vue'

export interface Tag {
  id: number
  name: string
  slug: string
  count: number
}

export const useTagStore = defineStore('tag', () => {
  const tags = ref<Tag[]>([])
  const loading = ref(false)

  function setTags(list: Tag[]) {
    tags.value = list
  }

  function addTag(tag: Tag) {
    tags.value.push(tag)
  }

  function updateTag(id: number, updates: Partial<Tag>) {
    const idx = tags.value.findIndex(t => t.id === id)
    if (idx > -1) {
      tags.value[idx] = { ...tags.value[idx], ...updates }
    }
  }

  function deleteTag(id: number) {
    const idx = tags.value.findIndex(t => t.id === id)
    if (idx > -1) {
      tags.value.splice(idx, 1)
    }
  }

  function setLoading(value: boolean) {
    loading.value = value
  }

  return {
    tags,
    loading,
    setTags,
    addTag,
    updateTag,
    deleteTag,
    setLoading
  }
})