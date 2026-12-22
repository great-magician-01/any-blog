<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import AppHeader from '../components/AppHeader.vue'
import AppFooter from '../components/AppFooter.vue'
import AppIcon from '../components/AppIcon.vue'
import { api, errorMessage } from '../api/client'
import type { ListResult, PostSummary } from '../api/types'
import { formatDateTime } from '../utils/format'
import { categoryToneClass } from '../utils/category'

const router = useRouter()
const items = ref<PostSummary[]>([])
const total = ref(0)
const cursor = ref('')
const done = ref(false)
const loading = ref(true)
const error = ref('')

async function load(reset = false) {
  if (loading.value && !reset) return
  loading.value = true
  error.value = ''
  if (reset) {
    items.value = []
    cursor.value = ''
    done.value = false
  }
  try {
    const query: Record<string, string | number> = { status: 'draft', limit: 50 }
    if (!reset && cursor.value) query.cursor = cursor.value
    const { data } = await api.get<ListResult>('/posts', { params: query })
    items.value = reset ? data.items : items.value.concat(data.items)
    total.value = data.total
    cursor.value = data.next_cursor
    done.value = !data.next_cursor
  } catch (err) {
    error.value = errorMessage(err, '草稿加载失败')
  } finally {
    loading.value = false
  }
}

function goEdit(item: PostSummary) {
  void router.push({ name: 'editor', params: { slug: item.slug } })
}

function onRowKeydown(event: KeyboardEvent, item: PostSummary) {
  // 只处理行本身聚焦时的回车，避免吞掉内部「预览 / 编辑」控件的键盘激活
  if (event.target !== event.currentTarget) return
  event.preventDefault()
  goEdit(item)
}

onMounted(() => { void load(true) })
</script>

<template>
  <div class="min-h-dvh">
    <AppHeader />

    <main class="subpage-wrap">
      <div class="subpage-head">
        <div>
          <h1>草稿箱</h1>
          <p>共 {{ total }} 篇未发布 · 按最近修改排序</p>
        </div>
        <RouterLink to="/editor" class="btn btn-primary">
          <AppIcon name="plus" :size="15" />
          新建文章
        </RouterLink>
      </div>

      <div v-if="loading && items.length === 0" class="draft-list">
        <div v-for="i in 4" :key="i" class="draft-row skeleton-row">
          <div class="draft-main" style="width: 100%">
            <div class="skeleton-shimmer skel-bar" style="width: 36%; height: 14px" />
            <div class="skeleton-shimmer skel-bar" style="width: 68%; height: 11px; margin-top: 10px" />
          </div>
        </div>
      </div>

      <div v-else-if="error" class="state-panel">
        <h3>草稿加载失败</h3>
        <p>{{ error }}</p>
        <div class="empty-actions"><button type="button" class="btn btn-primary" @click="load(true)">重试</button></div>
      </div>

      <div v-else-if="!items.length" class="empty-state">
        <div class="empty-icon"><AppIcon name="file" :size="20" /></div>
        <h3>还没有草稿</h3>
        <p>写到一半的想法可以先存成草稿，随时回来接着写。</p>
        <div class="empty-actions"><RouterLink to="/editor" class="btn btn-primary">写一篇新文章</RouterLink></div>
      </div>

      <template v-else>
        <div class="draft-list">
          <div
            v-for="item in items"
            :key="item.id"
            class="draft-row"
            tabindex="0"
            role="link"
            :aria-label="'编辑草稿 ' + item.title"
            @click="goEdit(item)"
            @keydown.enter="onRowKeydown($event, item)"
          >
            <div class="draft-main">
              <h3>{{ item.title }}</h3>
              <p>{{ item.summary || '（暂无摘要，点击继续填写）' }}</p>
            </div>
            <div class="draft-side">
              <span v-if="item.category" class="cat-chip" :class="categoryToneClass(item.category.slug)">{{ item.category.name }}</span>
              <span class="draft-updated">更新于 {{ formatDateTime(item.updated_at) }}</span>
              <div class="draft-actions">
                <RouterLink
                  :to="{ name: 'post', params: { slug: item.slug } }"
                  class="btn btn-quiet btn-sm"
                  @click.stop
                >预览</RouterLink>
                <button type="button" class="btn btn-soft btn-sm" @click.stop="goEdit(item)">编辑</button>
              </div>
            </div>
          </div>
        </div>
        <div v-if="!done" class="mt-5 flex justify-center">
          <button type="button" class="btn" :disabled="loading" @click="load(false)">{{ loading ? '正在加载…' : '加载更多草稿' }}</button>
        </div>
        <div v-else class="end-mark">已显示全部草稿</div>
      </template>
    </main>

    <AppFooter size="sub">草稿仅自己可见</AppFooter>
  </div>
</template>
