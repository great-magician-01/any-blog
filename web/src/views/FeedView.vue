<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import AppHeader from '../components/AppHeader.vue'
import AppFooter from '../components/AppFooter.vue'
import AppIcon from '../components/AppIcon.vue'
import PostGrid from '../components/PostGrid.vue'
import { useMetaStore } from '../stores/meta'
import { categoryToneClass } from '../utils/category'

const route = useRoute()
const router = useRouter()
const meta = useMetaStore()
const total = ref<number | null>(null)

const slug = computed(() => (typeof route.params.slug === 'string' ? route.params.slug : ''))
const query = computed(() => (typeof route.query.q === 'string' ? route.query.q.trim() : ''))

const params = computed<Record<string, string | undefined>>(() => {
  if (route.name === 'category') return { category: slug.value }
  if (route.name === 'tag') return { tag: slug.value }
  if (route.name === 'search') return { q: query.value }
  return {}
})

const activeCategory = computed(() => {
  if (route.name !== 'category') return undefined
  return meta.categories.find((item) => item.slug === slug.value)
})
const activeTag = computed(() => {
  if (route.name !== 'tag') return undefined
  return meta.tags.find((item) => item.slug === slug.value)
})

const isHome = computed(() => route.name === 'home')
const isAllFilterActive = computed(() => isHome.value && !query.value)

const heading = computed(() => {
  if (route.name === 'category') return activeCategory.value?.name || slug.value || '分类'
  if (route.name === 'tag') return '#' + (activeTag.value?.name || slug.value || '标签')
  if (route.name === 'search') return query.value ? '搜索「' + query.value + '」' : '搜索'
  return '最新文章'
})

const subtitle = computed(() => {
  if (route.name === 'search' && !query.value) return '在搜索框输入关键词，支持 Ctrl K 快速聚焦'
  if (total.value === null) return '正在加载文章…'
  if (route.name === 'search') return '共找到 ' + total.value + ' 篇相关文章'
  return '共 ' + total.value + ' 篇 · 按发布时间排序'
})

const allCountText = computed(() => {
  const value = meta.totalPublished ?? (isHome.value ? total.value : null)
  return value === null ? '…' : String(value)
})

const tagNameForChip = computed(() => activeTag.value?.name || slug.value)
const hasActiveChip = computed(() => route.name === 'tag' || (route.name === 'search' && Boolean(query.value)))
const emptyText = computed(() => {
  if (route.name === 'search') return query.value ? '没有找到匹配的文章' : '输入关键词开始搜索'
  if (route.name === 'category') return '这个分类还没有文章'
  if (route.name === 'tag') return '这个标签下还没有文章'
  return '这里还没有文章'
})
const emptyHint = computed(() => {
  if (route.name !== 'home') return '换个关键词、清除当前筛选条件，或者直接写一篇新的。'
  return '写下第一篇，给这个角落开个头。'
})

watch(
  () => route.fullPath,
  () => { total.value = null },
)

onMounted(() => {
  meta.load().catch(() => undefined)
})

function onTotal(value: number | null) {
  total.value = value
}

function clearTag() {
  void router.push({ name: 'home' })
}

function clearSearch() {
  void router.push({ name: 'home' })
}

function clearAllFilters() {
  void router.push({ name: 'home' })
}
</script>

<template>
  <div class="min-h-dvh">
    <AppHeader />

    <main class="feed-layout">
      <aside class="rail-left">
        <div class="rail-desktop">
          <div class="rail-block">
            <p class="rail-head">分类<span class="num">{{ meta.categories.length }}</span></p>
            <nav class="cat-list" aria-label="文章分类">
              <RouterLink
                to="/"
                class="cat-item"
                :class="{ on: isHome }"
                :aria-current="isHome ? 'page' : undefined"
              >
                <span class="dot" style="--cat: var(--accent)" />
                <span>全部文章</span>
                <span class="cnt">{{ allCountText }}</span>
              </RouterLink>
              <RouterLink
                v-for="category in meta.categories"
                :key="category.id"
                :to="{ name: 'category', params: { slug: category.slug } }"
                class="cat-item"
                :class="[categoryToneClass(category.slug), { on: activeCategory?.id === category.id }]"
                :aria-current="activeCategory?.id === category.id ? 'page' : undefined"
              >
                <span class="dot" />
                <span>{{ category.name }}</span>
                <span class="cnt">{{ category.count }}</span>
              </RouterLink>
            </nav>
          </div>

          <div v-if="meta.tags.length" class="rail-block">
            <p class="rail-head">标签<span class="num">{{ meta.tags.length }}</span></p>
            <div class="tag-cloud">
              <RouterLink
                v-for="tag in meta.tags"
                :key="tag.id"
                :to="{ name: 'tag', params: { slug: tag.slug } }"
                class="chip-tag"
                :class="{ on: route.name === 'tag' && tag.slug === slug }"
                :aria-current="route.name === 'tag' && tag.slug === slug ? 'page' : undefined"
              >{{ tag.name }}</RouterLink>
            </div>
          </div>
        </div>

        <nav class="mobile-cats" aria-label="分类筛选">
          <RouterLink to="/" class="mf-pill" :class="{ on: isAllFilterActive }">全部</RouterLink>
          <RouterLink
            v-for="category in meta.categories"
            :key="category.id"
            :to="{ name: 'category', params: { slug: category.slug } }"
            class="mf-pill"
            :class="[categoryToneClass(category.slug), { on: activeCategory?.id === category.id }]"
          >
            <span class="dot" />
            {{ category.name }}
          </RouterLink>
        </nav>
      </aside>

      <section class="feed-main">
        <div class="feed-head">
          <div>
            <h1 class="feed-title">{{ heading }}</h1>
            <p class="feed-sub">{{ subtitle }}</p>
          </div>
          <div class="feed-tools">
            <RouterLink to="/editor" class="btn btn-primary btn-sm inline-publish" aria-label="写新文章">
              <AppIcon name="plus" :size="15" />
              <span class="pub-text">写新文章</span>
            </RouterLink>
          </div>
        </div>

        <div v-if="hasActiveChip" class="active-filters">
          <span v-if="route.name === 'tag'" class="filter-chip">
            <span>标签：{{ tagNameForChip }}</span>
            <button type="button" aria-label="移除标签筛选" @click="clearTag">
              <AppIcon name="x" :size="13" />
            </button>
          </span>
          <span v-if="route.name === 'search' && query" class="filter-chip">
            <span>关键词：{{ query }}</span>
            <button type="button" aria-label="清除搜索关键词" @click="clearSearch">
              <AppIcon name="x" :size="13" />
            </button>
          </span>
          <button type="button" class="clear-all" @click="clearAllFilters">清除筛选</button>
        </div>

        <PostGrid
          :params="params"
          :empty-text="emptyText"
          :empty-hint="emptyHint"
          @total="onTotal"
        >
          <template #empty-action>
            <button v-if="!isHome || query" type="button" class="btn" @click="clearAllFilters">清除筛选</button>
            <RouterLink to="/editor" class="btn btn-primary">写新文章</RouterLink>
          </template>
        </PostGrid>
      </section>
    </main>

    <AppFooter />
  </div>
</template>
