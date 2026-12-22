<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import type { PostSummary } from '../api/types'
import { formatDate } from '../utils/format'
import { categoryToneClass } from '../utils/category'

const props = defineProps<{ post: PostSummary }>()

const coverFailed = ref(false)
watch(
  () => props.post.cover_url,
  () => { coverFailed.value = false },
)
const showCover = computed(() => Boolean(props.post.cover_url) && !coverFailed.value)

const cardStyle = computed<Record<string, string> | undefined>(() =>
  props.post.category && !categoryToneClass(props.post.category.slug)
    ? { '--cat': props.post.category.color }
    : undefined,
)
const dateText = computed(() => formatDate(props.post.published_at || props.post.updated_at))
</script>

<template>
  <article class="post-card" :class="categoryToneClass(post.category?.slug)" :style="cardStyle">
    <RouterLink :to="{ name: 'post', params: { slug: post.slug } }">
      <div v-if="showCover" class="cover-img">
        <img :src="post.cover_url" :alt="post.title" loading="lazy" decoding="async" @error="coverFailed = true">
      </div>
      <div v-else class="cover-text">
        <span v-if="post.category" class="cat-chip">{{ post.category.name }}</span>
        <span v-else class="cat-chip" style="color: var(--muted)">未分类</span>
        <h3>{{ post.title }}</h3>
      </div>

      <div class="post-body">
        <template v-if="showCover">
          <span v-if="post.category" class="cat-chip">{{ post.category.name }}</span>
          <h3 :class="{ 'mt-0': !post.category }">{{ post.title }}</h3>
        </template>
        <p v-if="post.summary" class="excerpt">{{ post.summary }}</p>
        <div class="post-meta">
          <span v-if="post.status === 'draft'" class="badge-draft">草稿</span>
          <time class="font-mono text-[11px]">{{ dateText }}</time>
          <span class="meta-dot" aria-hidden="true" />
          <span>{{ post.reading_minutes }} 分钟</span>
        </div>
      </div>
    </RouterLink>
  </article>
</template>
