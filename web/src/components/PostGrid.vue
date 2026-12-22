<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { api, errorMessage } from '../api/client'
import type { ListResult, PostSummary } from '../api/types'
import { useAuthStore } from '../stores/auth'
import PostCard from './PostCard.vue'
import AppIcon from './AppIcon.vue'

const props = withDefaults(defineProps<{
  params?: Record<string, string | undefined>
  limit?: number
  emptyText?: string
  emptyHint?: string
}>(), {
  emptyText: '这里还没有文章',
  emptyHint: '换个筛选条件，或者直接写一篇新的。',
})

const emit = defineEmits<{ total: [value: number | null] }>()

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
let resizeObserver: ResizeObserver | null = null
let autoTimer = 0
let rafId = 0
let requestSeq = 0

function layout() {
  const grid = gridEl.value
  if (!grid) return
  const styles = getComputedStyle(grid)
  const row = Number.parseFloat(styles.gridAutoRows) || 4
  const gap = Number.parseFloat(styles.rowGap) || 16
  const cards = Array.from(grid.querySelectorAll<HTMLElement>('.post-card:not(.skeleton-card)'))
  // .post-card 为 align-self: start，自身高度不受当前跨度影响，可直接测量并逐卡对比写入
  const heights = cards.map((card) => card.getBoundingClientRect().height)
  cards.forEach((card, index) => {
    const target = 'span ' + Math.max(1, Math.ceil((heights[index] + gap) / (row + gap)))
    if (card.style.gridRowEnd !== target) card.style.gridRowEnd = target
  })
}

function scheduleLayout() {
  if (rafId) return
  rafId = window.requestAnimationFrame(() => {
    rafId = 0
    layout()
  })
}

function nearBottom() {
  const el = sentinel.value
  if (!el) return false
  return el.getBoundingClientRect().top < window.innerHeight + 300
}

function scheduleAutoLoad(seq: number) {
  window.clearTimeout(autoTimer)
  autoTimer = window.setTimeout(() => {
    if (seq === requestSeq) void load()
  }, 120)
}

async function load(reset = false) {
  if (!auth.user) return
  if (!reset && (loading.value || done.value)) return
  const seq = reset ? ++requestSeq : requestSeq
  loading.value = true
  error.value = ''

  try {
    const query: Record<string, string | number> = { limit: props.limit ?? 6 }
    Object.entries(props.params ?? {}).forEach(([key, value]) => {
      if (value) query[key] = value
    })
    if (!reset && cursor.value) query.cursor = cursor.value

    const { data } = await api.get<ListResult>('/posts', { params: query })
    if (seq !== requestSeq) return
    if (reset) items.value = []
    items.value.push(...data.items)
    total.value = data.total
    emit('total', data.total)
    cursor.value = data.next_cursor
    done.value = !data.next_cursor
    await nextTick()
    if (seq !== requestSeq) return
    // nextTick 后同步测量并写跨度，浏览器绘制前就完成排版，避免卡片闪叠
    layout()
    if (!done.value && nearBottom()) scheduleAutoLoad(seq)
  } catch (err) {
    if (seq !== requestSeq) return
    error.value = errorMessage(err, '文章加载失败')
  } finally {
    if (seq === requestSeq) loading.value = false
  }
}

function reset() {
  window.clearTimeout(autoTimer)
  items.value = []
  cursor.value = ''
  done.value = false
  total.value = 0
  emit('total', null)
  void load(true)
}

watch(
  () => props.params,
  () => { reset() },
  { deep: true, immediate: true },
)

onMounted(() => {
  document.fonts?.ready.then(() => layout()).catch(() => undefined)

  if ('ResizeObserver' in window) {
    resizeObserver = new ResizeObserver(() => scheduleLayout())
    if (gridEl.value) resizeObserver.observe(gridEl.value)
  }

  if ('IntersectionObserver' in window && sentinel.value) {
    observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) void load()
      },
      { rootMargin: '300px 0px' },
    )
    observer.observe(sentinel.value)
  }
})

onBeforeUnmount(() => {
  requestSeq += 1
  observer?.disconnect()
  resizeObserver?.disconnect()
  window.clearTimeout(autoTimer)
  if (rafId) window.cancelAnimationFrame(rafId)
})
</script>

<template>
  <div>
    <div ref="gridEl" class="post-grid" @load.capture="scheduleLayout">
      <PostCard v-for="post in items" :key="post.id" :post="post" />

      <template v-if="loading && items.length === 0">
        <div v-for="i in 6" :key="'s' + i" class="post-card skeleton-card" aria-hidden="true">
          <div class="skel-cover skeleton-shimmer" />
          <div class="skel-body">
            <i class="skeleton-shimmer" style="width: 45%" />
            <i class="skeleton-shimmer" style="width: 88%" />
            <i class="skeleton-shimmer" style="width: 62%" />
          </div>
        </div>
      </template>
    </div>

    <div v-if="error" class="state-panel mt-5">
      <h3>文章加载失败</h3>
      <p>{{ error }}</p>
      <div class="empty-actions">
        <button type="button" class="btn btn-primary" @click="reset">重试</button>
      </div>
    </div>

    <div v-else-if="!loading && !items.length" class="empty-state mt-2">
      <div class="empty-icon"><AppIcon name="file" :size="20" /></div>
      <h3>{{ emptyText }}</h3>
      <p>{{ emptyHint }}</p>
      <div v-if="$slots['empty-action']" class="empty-actions">
        <slot name="empty-action" />
      </div>
    </div>

    <p v-if="loading && items.length > 0" class="mt-6 text-center text-[12px] text-muted">正在加载更多…</p>
    <div v-if="done && items.length > 0 && !error" class="end-mark">已经到底了</div>
    <div ref="sentinel" class="h-px w-full" aria-hidden="true" />
  </div>
</template>
