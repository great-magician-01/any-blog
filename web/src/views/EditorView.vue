<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { RouterLink, onBeforeRouteLeave, useRoute, useRouter } from 'vue-router'
import { NDynamicTags, NInput, NModal, NSelect, useDialog, useMessage } from 'naive-ui'
import AppIcon from '../components/AppIcon.vue'
import RichEditor from '../components/RichEditor.vue'
import MarkdownEditor from '../components/MarkdownEditor.vue'
import { api, errorMessage } from '../api/client'
import type { DisplayFormat, Post, PostInput, PostStatus } from '../api/types'
import { useMetaStore } from '../stores/meta'
import { enhanceRenderedContent } from '../utils/content'

const route = useRoute()
const router = useRouter()
const meta = useMetaStore()
const message = useMessage()
const dialog = useDialog()

const loading = ref(false)
const saving = ref(false)
const error = ref('')
const postId = ref<number | null>(null)
const tab = ref<DisplayFormat>('html')
const summaryOpen = ref(false)
const moreOpen = ref(false)
const moreRoot = ref<HTMLElement | null>(null)
const savedSnapshot = ref('')
const allowNextLeave = ref(false)
let skipSlugFor = ''
let loadSeq = 0

const form = reactive({
  title: '',
  content_md: '',
  content_html: '',
  display_format: 'html' as DisplayFormat,
  category_id: null as number | null,
  summary: '',
  tags: [] as string[],
  status: 'draft' as PostStatus,
})

const previewOpen = ref(false)
const previewHTML = ref('')
const previewLoading = ref(false)
const previewEl = ref<HTMLElement | null>(null)

const isEdit = computed(() => postId.value !== null)
const mdEmpty = computed(() => !form.content_md.trim())
const htmlEmpty = computed(() => !form.content_html.trim())
const categoryOptions = computed(() => meta.categories.map((item) => ({ label: item.name, value: item.id })))
const secondarySaveLabel = computed(() => (form.status === 'published' ? '保存修改' : '保存草稿'))
const primaryPublishLabel = computed(() => (form.status === 'published' ? '保存并查看' : '发布'))
const previewTitle = computed(() => '预览 · ' + (tab.value === 'md' ? 'Markdown' : '富文本'))
const previewTip = computed(() => {
  const currentName = tab.value === 'md' ? 'Markdown' : '富文本'
  const displayName = form.display_format === 'md' ? 'Markdown' : '富文本'
  if (tab.value === form.display_format) {
    return '正在预览当前编辑标签页「' + currentName + '」，与文章的页面展示格式一致。'
  }
  return '正在预览你当前编辑的「' + currentName + '」；文章的「页面展示格式」目前设为' + displayName + '。'
})

const plainCount = computed(() => {
  const source = tab.value === 'md' ? form.content_md : form.content_html
  const text = tab.value === 'html' ? source.replace(/<[^>]+>/g, ' ') : source
  const n = text.replace(/\s+/g, '').length
  const mins = n > 0 ? Math.max(1, Math.ceil(n / 400)) : 0
  return '正文约 ' + n + ' 字 · 预计阅读 ' + mins + ' 分钟'
})

function serializeForm() {
  return JSON.stringify({
    title: form.title.trim(),
    content_md: form.content_md,
    content_html: form.content_html,
    display_format: form.display_format,
    category_id: form.category_id,
    summary: form.summary,
    tags: form.tags,
    status: form.status,
  })
}

const isDirty = computed(() => serializeForm() !== savedSnapshot.value)

function markSaved() {
  savedSnapshot.value = serializeForm()
}

function resetForm() {
  postId.value = null
  form.title = ''
  form.content_md = ''
  form.content_html = ''
  form.display_format = 'html'
  form.category_id = null
  form.summary = ''
  form.tags = []
  form.status = 'draft'
  tab.value = 'html'
  summaryOpen.value = false
  markSaved()
}

async function load() {
  const slug = typeof route.params.slug === 'string' ? route.params.slug : ''
  const seq = ++loadSeq
  if (!slug) {
    resetForm()
    loading.value = false
    error.value = ''
    return
  }
  loading.value = true
  error.value = ''
  try {
    const { data } = await api.get<Post>('/posts/' + encodeURIComponent(slug))
    if (seq !== loadSeq) return
    postId.value = data.id
    form.title = data.title
    form.content_md = data.content_md
    form.content_html = data.content_html
    form.display_format = data.display_format
    form.category_id = data.category?.id ?? null
    form.summary = data.summary
    form.tags = data.tags.map((tag) => tag.name)
    form.status = data.status
    tab.value = data.display_format
    markSaved()
  } catch (err) {
    if (seq !== loadSeq) return
    error.value = errorMessage(err, '文章加载失败')
  } finally {
    if (seq === loadSeq) loading.value = false
  }
}

onMounted(() => {
  meta.load().catch(() => undefined)
  document.addEventListener('click', onDocumentClick)
  window.addEventListener('keydown', onKeydown)
  window.addEventListener('beforeunload', onBeforeUnload)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', onDocumentClick)
  window.removeEventListener('keydown', onKeydown)
  window.removeEventListener('beforeunload', onBeforeUnload)
})

watch(
  () => route.params.slug,
  (value) => {
    const s = typeof value === 'string' ? value : ''
    if (skipSlugFor && skipSlugFor === s) {
      skipSlugFor = ''
      return
    }
    void load()
  },
  { immediate: true },
)

function onDocumentClick(event: MouseEvent) {
  const target = event.target as Node | null
  if (target && moreRoot.value && !moreRoot.value.contains(target)) moreOpen.value = false
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') moreOpen.value = false
}

function onBeforeUnload(event: BeforeUnloadEvent) {
  if (!isDirty.value) return
  event.preventDefault()
  event.returnValue = ''
}

onBeforeRouteLeave((to) => {
  if (allowNextLeave.value || !isDirty.value || saving.value) return true
  dialog.warning({
    title: '有未保存的修改',
    content: '离开后未保存的内容会丢失。确定要离开编辑器吗？',
    positiveText: '放弃更改并离开',
    negativeText: '继续编辑',
    onPositiveClick: () => {
      allowNextLeave.value = true
      void router.push(to.fullPath)
    },
  })
  return false
})

function leaveNow() {
  allowNextLeave.value = true
  const back = window.history.state && (window.history.state as { back?: unknown }).back
  if (typeof back === 'string' && back.startsWith('/')) router.back()
  else void router.push({ name: 'home' })
}

function goBack() {
  if (!isDirty.value) {
    leaveNow()
    return
  }
  dialog.warning({
    title: '离开编辑器？',
    content: '当前有未保存的修改，离开后这些内容会丢失。',
    positiveText: '放弃更改并离开',
    negativeText: '继续编辑',
    onPositiveClick: leaveNow,
  })
}

async function save(status: PostStatus, options?: { stay?: boolean; messageText?: string }) {
  if (saving.value) return
  if (!form.title.trim()) {
    message.warning('请填写标题')
    return
  }
  if (status === 'published') {
    const content = form.display_format === 'md' ? form.content_md : form.content_html
    if (!content.trim()) {
      message.warning('展示格式对应的内容是空的，无法发布')
      return
    }
  }

  saving.value = true
  try {
    const payload: PostInput = {
      title: form.title.trim(),
      content_md: form.content_md,
      content_html: form.content_html,
      display_format: form.display_format,
      category_id: form.category_id,
      summary: form.summary,
      tags: form.tags,
      status,
    }
    const wasNew = postId.value === null
    let saved: Post
    if (postId.value) {
      saved = (await api.post<Post>('/posts/' + postId.value, payload)).data
    } else {
      saved = (await api.post<Post>('/posts', payload)).data
    }
    postId.value = saved.id
    form.status = saved.status
    form.title = saved.title
    form.summary = saved.summary
    markSaved()
    void meta.load(true)
    message.success(options?.messageText || (status === 'published' ? (options?.stay ? '更改已保存' : '已发布') : '草稿已保存'))

    if (status === 'published' && !options?.stay) {
      allowNextLeave.value = true
      await router.push({ name: 'post', params: { slug: saved.slug } })
    } else if (wasNew && !route.params.slug) {
      skipSlugFor = saved.slug
      await router.replace({ name: 'editor', params: { slug: saved.slug } })
    }
  } catch (err) {
    message.error(errorMessage(err, '保存失败'))
  } finally {
    saving.value = false
  }
}

function onSecondarySave() {
  if (form.status === 'published') void save('published', { stay: true })
  else void save('draft')
}

function onPrimaryPublish() {
  void save('published')
}

async function openPreview() {
  previewOpen.value = true
  previewLoading.value = true
  previewHTML.value = ''
  try {
    const format = tab.value
    const content = format === 'md' ? form.content_md : form.content_html
    const { data } = await api.post<{ html: string }>('/preview', { format, content })
    previewHTML.value = data.html
    await nextTick()
    enhanceRenderedContent(previewEl.value)
  } catch (err) {
    previewHTML.value = '<p>' + errorMessage(err, '预览失败') + '</p>'
  } finally {
    previewLoading.value = false
  }
}

function requestUnpublish() {
  moreOpen.value = false
  dialog.warning({
    title: '转为草稿并下线？',
    content: '转为草稿后，这篇文章会从列表、分类和标签筛选中下线。确认继续吗？',
    positiveText: '转为草稿并下线',
    negativeText: '取消',
    onPositiveClick: () => {
      void save('draft', { stay: true, messageText: '已转为草稿（已下线）' })
    },
  })
}

function requestDelete() {
  moreOpen.value = false
  dialog.warning({
    title: '删除这篇文章？',
    content: '此操作不可撤销，删除后无法恢复。确认删除当前文章吗？',
    positiveText: '确认删除',
    negativeText: '取消',
    positiveButtonProps: { type: 'error' },
    onPositiveClick: () => {
      void remove()
    },
  })
}

async function remove() {
  if (!postId.value || saving.value) return
  const wasDraft = form.status === 'draft'
  try {
    await api.post('/posts/' + postId.value + '/delete')
    markSaved()
    allowNextLeave.value = true
    void meta.load(true)
    message.success('已删除')
    await router.replace(wasDraft ? { name: 'drafts' } : { name: 'home' })
  } catch (err) {
    message.error(errorMessage(err, '删除失败'))
  }
}
</script>

<template>
  <div class="min-h-dvh editor-page">
    <header class="work-head">
      <div class="work-inner">
        <div class="work-left">
          <button type="button" class="btn btn-quiet btn-sm work-back" @click="goBack">
            <AppIcon name="arrow-left" :size="15" />
            返回
          </button>
          <span class="work-title">{{ isEdit ? '编辑文章' : '新建文章' }}</span>
          <span class="badge-status" :class="{ neutral: form.status !== 'published' }">{{ form.status === 'published' ? '已发布' : '草稿' }}</span>
          <span class="save-hint" :class="{ dirty: isDirty }">
            <i />
            <span>{{ isDirty ? '有未保存更改' : (postId ? '所有更改已保存' : '新草稿尚未保存') }}</span>
          </span>
        </div>

        <div class="work-actions">
          <button type="button" class="btn" :disabled="saving || loading" @click="openPreview">
            <AppIcon name="eye" :size="15" />
            预览
          </button>
          <button type="button" class="btn" :disabled="saving || loading" @click="onSecondarySave">{{ secondarySaveLabel }}</button>
          <button type="button" class="btn btn-primary" :disabled="saving || loading" @click="onPrimaryPublish">{{ saving ? '保存中…' : primaryPublishLabel }}</button>
          <div ref="moreRoot" class="more-wrap">
            <button type="button" class="icon-btn" aria-label="更多文章操作" :aria-expanded="moreOpen" @click.stop="moreOpen = !moreOpen">
              <AppIcon name="more" :size="17" />
            </button>
            <div v-if="moreOpen" class="menu-pop more-menu">
              <template v-if="form.status === 'published'">
                <button type="button" @click="requestUnpublish">
                  <AppIcon name="file" :size="15" />
                  转为草稿（下线）
                </button>
              </template>
              <template v-if="isEdit">
                <div v-if="form.status === 'published'" class="mp-sep" />
                <button type="button" class="danger" @click="requestDelete">
                  <AppIcon name="trash" :size="15" />
                  删除文章
                </button>
              </template>
              <p v-if="form.status !== 'published' && !isEdit" class="menu-hint">保存草稿后可在这里管理文章</p>
            </div>
          </div>
        </div>
      </div>
    </header>

    <main class="editor-wrap">
      <div v-if="loading" class="article-skeleton">
        <div class="skeleton-shimmer skel-line" style="width: 62%; height: 32px" />
        <div class="skeleton-shimmer skel-line" style="width: 100%; height: 380px; margin-top: 30px; border-radius: 12px" />
      </div>

      <div v-else-if="error" class="state-panel" style="margin-top: 24px">
        <h3>文章加载失败</h3>
        <p>{{ error }}</p>
        <div class="empty-actions">
          <button type="button" class="btn btn-primary" @click="load">重试</button>
          <RouterLink to="/" class="btn">返回首页</RouterLink>
        </div>
      </div>

      <template v-else>
        <input
          v-model="form.title"
          class="title-input"
          placeholder="给文章起个标题…"
          aria-label="文章标题"
          maxlength="120"
        >

        <div class="meta-grid">
          <div role="group" aria-label="文章分类">
            <span class="field-label">分类</span>
            <NSelect v-model:value="form.category_id" :options="categoryOptions" placeholder="选择分类" clearable size="medium" />
          </div>
          <div role="group" aria-label="文章标签">
            <span class="field-label">标签</span>
            <NDynamicTags v-model:value="form.tags" />
          </div>
        </div>

        <div class="summary-bar">
          <button type="button" class="summary-toggle" :aria-expanded="summaryOpen" aria-controls="summary-editor-box" @click="summaryOpen = !summaryOpen">
            <span class="st-label">摘要</span>
            <span class="st-preview">{{ form.summary.trim() || '留空则自动提取正文第一段（点击展开编辑）' }}</span>
            <AppIcon name="chevron-down" :size="14" />
          </button>
          <div v-if="summaryOpen" id="summary-editor-box" class="summary-editor">
            <NInput
              v-model:value="form.summary"
              type="textarea"
              :autosize="{ minRows: 2, maxRows: 5 }"
              placeholder="留空则自动取正文前 120 字"
              maxlength="200"
              show-count
            />
          </div>
        </div>

        <div class="editor-shell">
          <div class="editor-tabbar">
            <div class="editor-tabs" role="tablist" aria-label="切换编辑内容">
              <button type="button" role="tab" class="editor-tab" :class="{ on: tab === 'html' }" :aria-selected="tab === 'html'" @click="tab = 'html'">
                富文本<span v-if="htmlEmpty" class="tab-empty">空</span>
              </button>
              <button type="button" role="tab" class="editor-tab" :class="{ on: tab === 'md' }" :aria-selected="tab === 'md'" @click="tab = 'md'">
                Markdown<span v-if="mdEmpty" class="tab-empty">空</span>
              </button>
            </div>

            <div class="display-picker">
              <span v-if="tab !== form.display_format" class="diff-pill">非当前展示格式</span>
              <label for="display-format-select" class="dp-label">页面展示格式</label>
              <select id="display-format-select" v-model="form.display_format" class="display-select">
                <option value="html">富文本</option>
                <option value="md">Markdown</option>
              </select>
            </div>
          </div>

          <RichEditor v-show="tab === 'html'" v-model="form.content_html" placeholder="用富文本写正文，支持表格、任务列表、音视频、附件与图片…" />
          <MarkdownEditor v-show="tab === 'md'" v-model="form.content_md" placeholder="用 Markdown 写正文，支持表格、任务列表、公式、图片与附件…" />

          <div class="editor-statusbar">
            <span>两份内容独立保存，切换不会互相转换</span>
            <span>{{ plainCount }}</span>
          </div>
        </div>
      </template>
    </main>

    <NModal
      v-model:show="previewOpen"
      preset="card"
      :title="previewTitle"
      :style="{ width: '800px', maxWidth: '94vw' }"
      @after-enter="enhanceRenderedContent(previewEl)"
    >
      <p class="preview-tip">{{ previewTip }}</p>
      <p v-if="previewLoading" class="text-[12px] text-muted">正在渲染…</p>
      <div class="preview-scroll">
        <div ref="previewEl" class="prose" v-html="previewHTML" />
      </div>
    </NModal>
  </div>
</template>
