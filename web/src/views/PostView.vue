<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import AppHeader from '../components/AppHeader.vue'
import AppFooter from '../components/AppFooter.vue'
import AppIcon from '../components/AppIcon.vue'
import { api, errorMessage } from '../api/client'
import type { Post } from '../api/types'
import { formatDate } from '../utils/format'
import { enhanceRenderedContent } from '../utils/content'
import { categoryToneClass } from '../utils/category'

const route = useRoute()
const router = useRouter()
const post = ref<Post | null>(null)
const loading = ref(true)
const error = ref('')
const contentEl = ref<HTMLElement | null>(null)
const tocItems = ref<Array<{ id: string; text: string; level: string }>>([])
let loadSeq = 0

async function load() {
  const slug = String(route.params.slug || '')
  if (!slug) return
  const seq = ++loadSeq
  loading.value = true
  error.value = ''
  post.value = null
  tocItems.value = []
  try {
    const { data } = await api.get<Post>('/posts/' + encodeURIComponent(slug))
    if (seq !== loadSeq) return
    post.value = data
    document.title = data.title + ' · 随记'
    loading.value = false
    await nextTick()
    if (seq !== loadSeq) return
    enhanceRenderedContent(contentEl.value)
    collectToc()
  } catch (err) {
    if (seq !== loadSeq) return
    error.value = errorMessage(err, '文章加载失败')
    post.value = null
  } finally {
    if (seq === loadSeq) loading.value = false
  }
}

function collectToc() {
  if (!contentEl.value) return
  const headings = Array.from(contentEl.value.querySelectorAll('h2, h3')).slice(0, 12)
  tocItems.value = headings.map((node, index) => {
    if (!node.id) node.id = 'section-' + (index + 1)
    return { id: node.id, text: node.textContent || '', level: node.tagName.toLowerCase() }
  })
}

function scrollToHeading(id: string) {
  document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

function goBack() {
  const back = window.history.state && (window.history.state as { back?: unknown }).back
  if (typeof back === 'string' && back.startsWith('/')) {
    router.back()
    return
  }
  if (post.value?.category) {
    void router.push({ name: 'category', params: { slug: post.value.category.slug } })
  } else {
    void router.push({ name: 'home' })
  }
}

watch(() => route.params.slug, load, { immediate: true })
onBeforeUnmount(() => { loadSeq += 1 })
</script>

<template>
  <div class="min-h-dvh">
    <AppHeader />

    <main class="reading-wrap">
      <article v-if="post && !loading && !error" class="article-col">
        <div class="article-topline">
          <nav class="crumb" aria-label="面包屑">
            <a href="#" class="crumb-back" @click.prevent="goBack">← 返回列表</a>
            <span aria-hidden="true">/</span>
            <RouterLink
              v-if="post.category"
              :to="{ name: 'category', params: { slug: post.category.slug } }"
            >{{ post.category.name }}</RouterLink>
            <RouterLink v-else to="/">全部文章</RouterLink>
          </nav>
          <RouterLink :to="{ name: 'editor', params: { slug: post.slug } }" class="btn btn-sm">
            <AppIcon name="edit" :size="14" />
            编辑
          </RouterLink>
        </div>

        <div class="article-meta">
          <RouterLink
            v-if="post.category"
            :to="{ name: 'category', params: { slug: post.category.slug } }"
            :class="['cat-pill', categoryToneClass(post.category.slug)]"
          >{{ post.category.name }}</RouterLink>
          <time class="font-mono">{{ formatDate(post.published_at || post.updated_at) }}</time>
          <span class="meta-dot" aria-hidden="true" />
          <span>{{ post.reading_minutes }} 分钟</span>
          <span v-if="post.status === 'draft'" class="badge-draft">草稿预览</span>
        </div>

        <h1 class="article-title">{{ post.title }}</h1>

        <div v-if="post.tags.length" class="article-tags">
          <RouterLink
            v-for="tag in post.tags"
            :key="tag.id"
            :to="{ name: 'tag', params: { slug: tag.slug } }"
            class="chip-tag"
          >{{ tag.name }}</RouterLink>
        </div>

        <div class="article-divider" :class="{ 'has-toc-below': tocItems.length >= 3 }" />

        <details v-if="tocItems.length >= 3" class="toc" open>
          <summary>本文目录<span class="toc-hint">{{ tocItems.length }} 个小节</span></summary>
          <nav>
            <a
              v-for="item in tocItems"
              :key="item.id"
              :href="'#' + item.id"
              :style="item.level === 'h3' ? 'padding-left: 14px' : ''"
              @click.prevent="scrollToHeading(item.id)"
            >{{ item.text }}</a>
          </nav>
        </details>

        <div ref="contentEl" class="prose" v-html="post.rendered_html" />
      </article>

      <div v-else-if="loading" class="article-col article-skeleton" aria-label="正在加载文章">
        <div class="skeleton-shimmer skel-line" style="width: 34%; height: 14px" />
        <div class="skeleton-shimmer skel-line" style="width: 78%; height: 34px; margin-top: 26px" />
        <div class="skeleton-shimmer skel-line" style="width: 24%; height: 12px; margin: 18px 0 34px" />
        <div v-for="i in 6" :key="i" class="skeleton-shimmer skel-line" :style="{ width: i % 3 === 0 ? '82%' : '100%', height: '15px', marginBottom: '14px' }" />
      </div>

      <div v-else class="article-col state-panel" style="margin-top: 40px">
        <h3>{{ error || '文章不存在或已被删除' }}</h3>
        <p>可以重试加载，或者回到文章列表继续浏览。</p>
        <div class="empty-actions">
          <button type="button" class="btn btn-primary" @click="load">重试</button>
          <RouterLink to="/" class="btn">返回首页</RouterLink>
        </div>
      </div>
    </main>

    <AppFooter size="reading">慢慢读，不着急</AppFooter>
  </div>
</template>
