import { defineStore } from 'pinia'
import { ref } from 'vue'
import { api } from '../api/client'
import type { Category, Tag } from '../api/types'

export const useMetaStore = defineStore('meta', () => {
  const categories = ref<Category[]>([])
  const tags = ref<Tag[]>([])
  const loaded = ref(false)

  async function load(force = false) {
    if (loaded.value && !force) return
    const [categoryRes, tagRes] = await Promise.all([
      api.get<Category[]>('/categories'),
      api.get<Tag[]>('/tags'),
    ])
    categories.value = categoryRes.data
    tags.value = tagRes.data
    loaded.value = true
  }

  return { categories, tags, loaded, load }
})
