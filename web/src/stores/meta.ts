import { defineStore } from 'pinia'
import { ref } from 'vue'
import { api } from '../api/client'
import type { Category, ListResult, Tag } from '../api/types'

export const useMetaStore = defineStore('meta', () => {
  const categories = ref<Category[]>([])
  const tags = ref<Tag[]>([])
  const loaded = ref(false)
  const totalPublished = ref<number | null>(null)
  const draftCount = ref<number | null>(null)
  let inflight: Promise<void> | null = null

  async function refreshCounts() {
    const [pubRes, draftRes] = await Promise.all([
      api.get<ListResult>('/posts', { params: { limit: 1 } }).catch(() => null),
      api.get<ListResult>('/posts', { params: { limit: 1, status: 'draft' } }).catch(() => null),
    ])
    if (pubRes) totalPublished.value = pubRes.data.total
    if (draftRes) draftCount.value = draftRes.data.total
  }

  function load(force = false) {
    if (loaded.value && !force) return Promise.resolve()
    if (inflight && !force) return inflight
    inflight = (async () => {
      const [categoryRes, tagRes] = await Promise.all([
        api.get<Category[]>('/categories'),
        api.get<Tag[]>('/tags'),
      ])
      categories.value = categoryRes.data
      tags.value = tagRes.data
      loaded.value = true
      void refreshCounts()
    })().finally(() => {
      inflight = null
    })
    return inflight
  }

  return { categories, tags, loaded, totalPublished, draftCount, load, refreshCounts }
})
