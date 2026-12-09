<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import AppHeader from '../components/AppHeader.vue'
import { api, errorMessage } from '../api/client'
import type { ListResult, PostSummary } from '../api/types'
import { formatDateTime } from '../utils/format'

const items = ref<PostSummary[]>([])
const loading = ref(true)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    const { data } = await api.get<ListResult>('/posts', { params: { status: 'draft', limit: 50 } })
    items.value = data.items
  } catch (err) {
    error.value = errorMessage(err, '草稿加载失败')
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="min-h-dvh">
    <AppHeader />

    <main class="mx-auto max-w-[760px] px-5 py-8 lg:px-6">
      <div class="flex items-end justify-between">
        <div>
          <h1 class="text-xl font-semibold tracking-tight text-ink">草稿箱</h1>
          <p class="mt-1 text-[11.5px] text-muted">共 {{ items.length }} 篇未发布</p>
        </div>
        <RouterLink to="/editor" class="inline-flex h-9 items-center rounded-lg bg-accent px-3.5 text-[12.5px] font-semibold text-white">＋ 新建文章</RouterLink>
      </div>

      <p v-if="loading" class="mt-10 text-[13px] text-muted">正在加载…</p>
      <p v-else-if="error" class="mt-10 text-[13px] text-muted">{{ error }}</p>
      <p v-else-if="!items.length" class="mt-10 text-[13px] text-muted">还没有草稿。</p>

      <ul v-else class="mt-6 divide-y divide-line rounded-xl border border-line bg-surface">
        <li v-for="item in items" :key="item.id" class="flex items-center gap-3 px-4 py-3.5">
          <div class="min-w-0 flex-1">
            <p class="truncate text-[13.5px] font-medium text-ink">{{ item.title }}</p>
            <p class="mt-0.5 text-[10.5px] text-muted">更新于 {{ formatDateTime(item.updated_at) }}</p>
          </div>
          <RouterLink
            :to="{ name: 'editor', params: { slug: item.slug } }"
            class="text-[11.5px] text-accent"
          >继续编辑</RouterLink>
        </li>
      </ul>
    </main>
  </div>
</template>
