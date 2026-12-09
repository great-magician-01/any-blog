<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import AppHeader from '../components/AppHeader.vue'
import { api, errorMessage } from '../api/client'
import type { Post } from '../api/types'
import { formatDate } from '../utils/format'
import { renderMath } from '../utils/katex'

const route = useRoute()
const post = ref<Post | null>(null)
const loading = ref(true)
const error = ref('')
const contentEl = ref<HTMLElement | null>(null)

async function load() {
  const slug = String(route.params.slug || '')
  if (!slug) return
  loading.value = true
  error.value = ''
  try {
    const { data } = await api.get<Post>('/posts/' + encodeURIComponent(slug))
    post.value = data
    loading.value = false
    await nextTick()
    renderMath(contentEl.value)
  } catch (err) {
    error.value = errorMessage(err, '文章加载失败')
    post.value = null
  } finally {
    loading.value = false
  }
}

watch(() => route.params.slug, load, { immediate: true })
</script>

<template>
  <div class="min-h-dvh">
    <AppHeader />

    <main class="mx-auto max-w-[760px] px-5 py-8 lg:px-6 lg:py-10">
      <RouterLink to="/" class="text-[12px] text-muted transition hover:text-ink">← 返回首页</RouterLink>

      <p v-if="loading" class="mt-10 text-[13px] text-muted">正在加载…</p>
      <p v-else-if="error" class="mt-10 text-[13px] text-muted">{{ error }}</p>

      <article v-else-if="post" class="mt-6">
        <div class="flex flex-wrap items-center gap-2 text-[11px] text-muted">
          <RouterLink
            v-if="post.category"
            :to="{ name: 'category', params: { slug: post.category.slug } }"
            class="inline-flex items-center gap-1.5 rounded-full px-2 py-1"
            :style="{ color: post.category.color, background: 'color-mix(in srgb, ' + post.category.color + ' 10%, transparent)' }"
          >
            <span class="h-[5px] w-[5px] rounded-full" :style="{ background: post.category.color }" />
            {{ post.category.name }}
          </RouterLink>
          <span>{{ formatDate(post.published_at) }}</span>
          <span>·</span>
          <span>{{ post.reading_minutes }} 分钟</span>
          <span v-if="post.status === 'draft'" class="badge-draft">草稿</span>
        </div>

        <h1 class="mt-4 text-[28px] font-bold leading-snug tracking-tight text-ink lg:text-[32px]">{{ post.title }}</h1>

        <div class="mt-3 flex flex-wrap items-center gap-2">
          <RouterLink
            v-for="tag in post.tags"
            :key="tag.id"
            :to="{ name: 'tag', params: { slug: tag.slug } }"
            class="rounded-md border border-line px-2 py-0.5 text-[10.5px] text-ink-2 transition hover:border-line-2 hover:text-ink"
          >#{{ tag.name }}</RouterLink>
          <RouterLink
            :to="{ name: 'editor', params: { slug: post.slug } }"
            class="ml-auto text-[11px] text-muted underline underline-offset-2 hover:text-ink"
          >编辑</RouterLink>
        </div>

        <div ref="contentEl" class="prose mt-8" v-html="post.rendered_html" />
      </article>
    </main>

    <footer class="mx-auto mt-10 max-w-[760px] border-t border-line px-6 py-6 text-[11px] text-muted">
      © 2026 随记
    </footer>
  </div>
</template>
