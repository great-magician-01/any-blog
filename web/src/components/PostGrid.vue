<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { api, errorMessage } from '../api/client'
import type { ListResult, PostSummary } from '../api/types'
import { useAuthStore } from '../stores/auth'
import PostCard from './PostCard.vue'

const props = defineProps<{
  params?: Record<string, string | undefined>
  limit?: number
  emptyText?: string
}>()

const emit = defineEmits<{ total: [value: number] }>()

const items = ref<PostSummary[]>([])
const total = ref(0)
const cursor = ref('')
const loading = ref(false)
const done = ref(false)
const error = ref('')
const gridEl = ref<HTMLElement | null>(null)
const sentinel = ref<HTMLElement | null>(null)
const auth = useAuthStore()
let observer: IntersectionObserver | null = null
let layoutTimer = 0

function layout() {
  const grid = gridEl.value
  if (!grid) return
  const styles = getComputedStyle(grid)
  const row = Number.parseFloat(styles.gridAutoRows) || 4
  const gap = Number.parseFloat(styles.rowGap) || 16
  const cards = Array.from(grid.querySelectorAll<HTMLElement>('.post-card'))
  cards.forEach((card) => { card.style.gridRowEnd = 'auto' })
  const heights = cards.map((card) => card.getBoundingClientRect().height)
  cards.forEach((card, index) => {
    const span = Math.max(1, Math.ceil((heights[index] + gap) / (row + gap)))
    card.style.gridRowEnd = 'span ' + span
  })
}

function scheduleLayout() {
  window.clearTimeout(layoutTimer)
  layoutTimer = window.setTimeout(() => requestAnimationFrame(layout), 30)
}

function nearBottom() {
  const el = sentinel.value
  if (!el) return false
  return el.getBoundingClientRect().top < window.innerHeight + 300
}

async function load(reset = false) {
  if (!auth.user) return
  if (loading.value || (done.value && !reset)) return
  loading.value = true
  error.value = ''
  try {
    const query: Record<string, string | number> = { limit: props.limit ?? 6 }
    Object.entries(props.params ?? {}).forEach(([key, value]) => {
      if (value) query[key] = value
    })
    if (!reset && cursor.value) query.cursor = cursor.value

    const { data } = await api.get<ListResult>('/posts', { params: query })
    if (reset) items.value = []
    items.value.push(...data.items)
    total.value = data.total
    emit('total', data.total)
    cursor.value = data.next_cursor
    done.value = !data.next_cursor
    await nextTick()
    scheduleLayout()
    if (!done.value && nearBottom()) {
      window.setTimeout(() => { void load() }, 160)
    }
  } catch (err) {
    error.value = errorMessage(err, '文章加载失败')
  } finally {
    loading.value = false
  }
}

function reset() {
  items.value = []
  cursor.value = ''
  done.value = false
  total.value = 0
  emit('total', 0)
  void load(true)
}

watch(
  () => props.params,
  () => { reset() },
  { deep: true, immediate: true },
)

onMounted(() => {
  window.addEventListener('resize', scheduleLayout)
  document.fonts?.ready.then(() => { layout() }).catch(() => undefined)

  if ('IntersectionObserver' in window) {
    observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) void load()
      },
      { rootMargin: '300px 0px' },
    )
    if (sentinel.value) observer.observe(sentinel.value)
  }
})

onBeforeUnmount(() => {
  observer?.disconnect()
  window.removeEventListener('resize', scheduleLayout)
  window.clearTimeout(layoutTimer)
})
</script>

<template>
  <div>
    <div ref="gridEl" class="post-grid">
      <PostCard v-for="post in items" :key="post.id" :post="post" />
      <template v-if="loading && items.length === 0">
        <div v-for="i in 6" :key="'s' + i" class="post-card">
          <div class="h-[168px] bg-surface-2" />
          <div class="space-y-2 p-4">
            <div class="h-2 w-2/5 rounded bg-surface-2" />
            <div class="h-2 w-11/12 rounded bg-surface-2" />
            <div class="h-2 w-2/3 rounded bg-surface-2" />
          </div>
        </div>
      </template>
    </div>

    <p v-if="error" class="mt-6 text-center text-[12px] text-muted">
      {{ error }}
      <button type="button" class="ml-2 underline" @click="reset">重试</button>
    </p>

    <p
      v-else-if="!loading && !items.length"
      class="mt-10 text-center text-[13px] text-muted"
    >{{ emptyText || '这里还没有文章' }}</p>

    <p v-if="loading && items.length > 0" class="mt-6 text-center text-[11px] text-muted">
      正在加载…
    </p>
    <p v-if="done && items.length > 0" class="mt-6 text-center font-mono text-[10px] tracking-[.14em] text-muted">
      已经到底了
    </p>

    <div ref="sentinel" class="h-px w-full" aria-hidden="true" />
  </div>
</template>
