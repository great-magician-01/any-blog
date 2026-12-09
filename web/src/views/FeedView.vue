<script setup lang="ts">
import { computed, ref } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import AppHeader from '../components/AppHeader.vue'
import PostGrid from '../components/PostGrid.vue'
import { useMetaStore } from '../stores/meta'

const route = useRoute()
const meta = useMetaStore()
const total = ref(0)

const slug = computed(() => (typeof route.params.slug === 'string' ? route.params.slug : ''))
const query = computed(() => (typeof route.query.q === 'string' ? route.query.q.trim() : ''))

const params = computed<Record<string, string | undefined>>(() => {
  if (route.name === 'category') return { category: slug.value }
  if (route.name === 'tag') return { tag: slug.value }
  if (route.name === 'search') return { q: query.value }
  return {}
})

const activeCategory = computed(() => {
  if (route.name === 'category') return meta.categories.find((item) => item.slug === slug.value)
  return undefined
})
const activeTag = computed(() => {
  if (route.name === 'tag') return meta.tags.find((item) => item.slug === slug.value)
  return undefined
})

const heading = computed(() => {
  if (route.name === 'category') return activeCategory.value?.name || '分类'
  if (route.name === 'tag') return activeTag.value ? '#' + activeTag.value.name : '标签'
  if (route.name === 'search') return query.value ? '搜索「' + query.value + '」' : '搜索'
  return '最新文章'
})

const subtitle = computed(() => {
  if (route.name === 'search' && !query.value) return '在顶部搜索框输入关键词'
  return '共 ' + total.value + ' 篇'
})

const emptyText = computed(() => {
  if (route.name === 'search') return query.value ? '没有匹配的文章' : '输入关键词开始搜索'
  if (route.name === 'category') return '这个分类还没有文章'
  if (route.name === 'tag') return '这个标签还没有文章'
  return '还没有发布文章'
})

const isHome = computed(() => route.name === 'home')
</script>

<template>
  <div class="min-h-dvh">
    <AppHeader />

    <main class="mx-auto grid max-w-[1280px] grid-cols-1 gap-6 px-5 pt-6 lg:grid-cols-[200px_minmax(0,1fr)_152px] lg:gap-7 lg:px-6">
      <aside class="lg:sticky lg:top-[88px] lg:block">
        <div class="hidden lg:block">
          <p class="mb-2 flex items-baseline justify-between px-2.5 font-mono text-[10px] uppercase tracking-[.14em] text-muted">
            分类
          </p>
          <nav class="flex flex-col gap-0.5">
            <RouterLink
              to="/"
              class="flex items-center gap-2.5 rounded-lg px-2.5 py-2 text-[13.2px] transition"
              :class="isHome ? 'bg-accent-soft font-semibold text-accent' : 'text-ink-2 hover:bg-surface-2 hover:text-ink'"
            >
              <span class="h-[5px] w-[5px] rounded-full bg-accent" />
              全部文章
              <span class="ml-auto font-mono text-[10px] text-muted">{{ total }}</span>
            </RouterLink>
            <RouterLink
              v-for="category in meta.categories"
              :key="category.id"
              :to="{ name: 'category', params: { slug: category.slug } }"
              class="flex items-center gap-2.5 rounded-lg px-2.5 py-2 text-[13.2px] transition"
              :class="activeCategory?.id === category.id ? 'bg-accent-soft font-semibold text-accent' : 'text-ink-2 hover:bg-surface-2 hover:text-ink'"
            >
              <span class="h-[5px] w-[5px] rounded-full" :style="{ background: category.color }" />
              {{ category.name }}
              <span class="ml-auto font-mono text-[10px] text-muted">{{ category.count }}</span>
            </RouterLink>
          </nav>
        </div>

        <div class="mt-6 hidden border-t border-line pt-5 lg:block">
          <p class="mb-2 px-2.5 font-mono text-[10px] uppercase tracking-[.14em] text-muted">标签</p>
          <div class="flex flex-wrap gap-1.5 px-1">
            <RouterLink
              v-for="tag in meta.tags"
              :key="tag.id"
              :to="{ name: 'tag', params: { slug: tag.slug } }"
              class="rounded-md border border-line px-2 py-1 text-[11.5px] text-ink-2 transition hover:border-line-2 hover:bg-surface hover:text-ink"
            >{{ tag.name }}</RouterLink>
          </div>
        </div>

        <div class="no-scrollbar flex gap-2 overflow-x-auto pb-1 lg:hidden">
          <RouterLink
            to="/"
            class="whitespace-nowrap rounded-full border px-3 py-1.5 text-[12.2px]"
            :class="isHome ? 'border-transparent bg-accent-soft font-semibold text-accent' : 'border-line bg-surface text-ink-2'"
          >全部</RouterLink>
          <RouterLink
            v-for="category in meta.categories"
            :key="category.id"
            :to="{ name: 'category', params: { slug: category.slug } }"
            class="whitespace-nowrap rounded-full border px-3 py-1.5 text-[12.2px]"
            :class="activeCategory?.id === category.id ? 'border-transparent bg-accent-soft font-semibold text-accent' : 'border-line bg-surface text-ink-2'"
          >{{ category.name }}</RouterLink>
        </div>
      </aside>

      <section class="min-w-0">
        <div class="mb-4 flex items-end justify-between gap-3 px-0.5">
          <div>
            <h1 class="text-xl font-semibold tracking-tight text-ink">{{ heading }}</h1>
            <p class="mt-1 text-[11.5px] text-muted">{{ subtitle }}</p>
          </div>
          <RouterLink
            to="/editor"
            class="inline-flex h-8 items-center gap-1.5 rounded-lg bg-accent px-3 text-[12px] font-semibold text-white lg:hidden"
          >＋ 发布</RouterLink>
        </div>

        <PostGrid :params="params" :empty-text="emptyText" @total="total = $event" />
      </section>

      <aside class="hidden lg:block lg:sticky lg:top-[88px]">
        <div class="rounded-[13px] border border-line bg-surface p-3.5">
          <p class="mb-2 font-mono text-[10px] uppercase tracking-[.14em] text-muted">创作</p>
          <RouterLink
            to="/editor"
            class="flex h-10 w-full items-center justify-center gap-1.5 rounded-lg bg-accent text-[13px] font-semibold text-white transition hover:brightness-105"
          >＋ 发布文章</RouterLink>
          <RouterLink to="/drafts" class="mt-2 block text-center text-[11px] text-muted hover:text-ink">草稿箱</RouterLink>
          <p class="mt-2 text-[10.5px] leading-relaxed text-muted">正文首图会自动作为封面。</p>
        </div>
      </aside>
    </main>

    <footer class="mx-auto mt-12 max-w-[1280px] border-t border-line px-6 py-6 text-[11px] text-muted">
      © 2026 随记
    </footer>
  </div>
</template>
