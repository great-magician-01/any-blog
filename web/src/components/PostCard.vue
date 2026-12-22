<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import type { PostSummary } from '../api/types'
import { formatDate } from '../utils/format'
import { categoryToneClass } from '../utils/category'

const props = defineProps<{ post: PostSummary }>()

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
      <div v-if="post.cover_url" class="cover-img">
        <img :src="post.cover_url" :alt="post.title" loading="lazy">
      </div>
      <div v-else class="cover-text">
        <span v-if="post.category" class="chip">{{ post.category.name }}</span>
        <h3>{{ post.title }}</h3>
        <span class="cover-foot">READ · {{ post.reading_minutes }} MIN</span>
      </div>

      <div class="post-body">
        <template v-if="post.cover_url">
          <span v-if="post.category" class="chip">{{ post.category.name }}</span>
          <h3>{{ post.title }}</h3>
        </template>
        <p class="excerpt">{{ post.summary }}</p>
        <div class="post-meta">
          <span v-if="post.status === 'draft'" class="badge-draft">草稿</span>
          <span>{{ dateText }}</span>
          <span>·</span>
          <span>{{ post.reading_minutes }} 分钟</span>
        </div>
      </div>
    </RouterLink>
  </article>
</template>
