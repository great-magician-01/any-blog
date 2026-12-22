<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { NButton, NDynamicTags, NInput, NModal, NPopconfirm, NSelect, useMessage } from 'naive-ui'
import AppHeader from '../components/AppHeader.vue'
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

const loading = ref(false)
const saving = ref(false)
const error = ref('')
const postId = ref<number | null>(null)
const tab = ref<DisplayFormat>('html')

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
const displayEmpty = computed(() => (form.display_format === 'md' ? mdEmpty.value : htmlEmpty.value))
const categoryOptions = computed(() => meta.categories.map((item) => ({ label: item.name, value: item.id })))

async function load() {
  const slug = typeof route.params.slug === 'string' ? route.params.slug : ''
  if (!slug) {
    postId.value = null
    loading.value = false
    return
  }
  loading.value = true
  error.value = ''
  try {
    const { data } = await api.get<Post>('/posts/' + encodeURIComponent(slug))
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
  } catch (err) {
    error.value = errorMessage(err, '文章加载失败')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  meta.load().catch(() => undefined)
})
watch(() => route.params.slug, load, { immediate: true })

function setFormat(value: DisplayFormat) {
  form.display_format = value
}

async function save(status: PostStatus) {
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
    let saved: Post
    if (postId.value) {
      saved = (await api.post<Post>('/posts/' + postId.value, payload)).data
    } else {
      saved = (await api.post<Post>('/posts', payload)).data
    }
    postId.value = saved.id
    form.status = saved.status
    message.success(status === 'published' ? '已发布' : '草稿已保存')

    if (status === 'published') {
      await router.push({ name: 'post', params: { slug: saved.slug } })
    } else if (!route.params.slug) {
      await router.replace({ name: 'editor', params: { slug: saved.slug } })
    }
  } catch (err) {
    message.error(errorMessage(err, '保存失败'))
  } finally {
    saving.value = false
  }
}

async function openPreview() {
  previewOpen.value = true
  previewLoading.value = true
  try {
    const content = form.display_format === 'md' ? form.content_md : form.content_html
    const { data } = await api.post<{ html: string }>('/preview', {
      format: form.display_format,
      content,
    })
    previewHTML.value = data.html
    await nextTick()
    enhanceRenderedContent(previewEl.value)
  } catch (err) {
    previewHTML.value = '<p>' + errorMessage(err, '预览失败') + '</p>'
  } finally {
    previewLoading.value = false
  }
}

async function remove() {
  if (!postId.value) return
  try {
    await api.post('/posts/' + postId.value + '/delete')
    message.success('已删除')
    await router.replace('/')
  } catch (err) {
    message.error(errorMessage(err, '删除失败'))
  }
}
</script>

<template>
  <div class="min-h-dvh">
    <AppHeader />

    <main class="mx-auto max-w-[1080px] px-5 py-6 lg:px-6">
      <div class="flex flex-wrap items-center gap-3">
        <RouterLink to="/" class="text-[12px] text-muted hover:text-ink">← 返回</RouterLink>
        <h1 class="text-[18px] font-semibold text-ink">{{ isEdit ? '编辑文章' : '新建文章' }}</h1>
        <span
          class="rounded px-1.5 py-0.5 text-[10px]"
          :class="form.status === 'published' ? 'bg-accent-soft text-accent' : 'border border-line text-muted'"
        >{{ form.status === 'published' ? '已发布' : '草稿' }}</span>

        <div class="ml-auto flex flex-wrap items-center gap-2">
          <NButton size="small" @click="openPreview">预览</NButton>
          <NButton size="small" :loading="saving" @click="save('draft')">保存草稿</NButton>
          <NButton size="small" type="primary" :loading="saving" @click="save('published')">发布</NButton>
          <NPopconfirm v-if="isEdit" @positive-click="remove">
            <template #trigger>
              <NButton size="small" quaternary>{{ '删除' }}</NButton>
            </template>
            删除这篇文章？此操作不可撤销。
          </NPopconfirm>
        </div>
      </div>

      <p v-if="loading" class="mt-10 text-[13px] text-muted">正在加载…</p>
      <p v-else-if="error" class="mt-10 text-[13px] text-muted">{{ error }}</p>

      <template v-else>
        <input
          v-model="form.title"
          placeholder="标题"
          class="mt-6 w-full border-0 bg-transparent text-[26px] font-bold leading-snug tracking-tight text-ink outline-none placeholder:text-muted"
        >

        <div class="mt-5 grid gap-3 md:grid-cols-[200px_minmax(0,1fr)]">
          <div>
            <p class="mb-1.5 font-mono text-[9.5px] uppercase tracking-[.14em] text-muted">分类</p>
            <NSelect v-model:value="form.category_id" :options="categoryOptions" placeholder="选择分类" clearable size="medium" />
          </div>
          <div>
            <p class="mb-1.5 font-mono text-[9.5px] uppercase tracking-[.14em] text-muted">标签</p>
            <NDynamicTags v-model:value="form.tags" />
          </div>
        </div>

        <div class="mt-4">
          <p class="mb-1.5 font-mono text-[9.5px] uppercase tracking-[.14em] text-muted">摘要</p>
          <NInput
            v-model:value="form.summary"
            type="textarea"
            :autosize="{ minRows: 2, maxRows: 4 }"
            placeholder="留空则自动取正文前 120 字"
          />
        </div>

        <div class="mt-5 rounded-xl border border-line bg-surface p-3.5">
          <div class="flex flex-wrap items-center gap-2">
            <span class="font-mono text-[9.5px] uppercase tracking-[.14em] text-muted">展示格式</span>
            <button
              type="button"
              class="rounded-lg border px-3 py-1.5 text-[12px] transition"
              :class="form.display_format === 'html' ? 'border-accent bg-accent-soft font-semibold text-accent' : 'border-line text-ink-2'"
              @click="setFormat('html')"
            >富文本</button>
            <button
              type="button"
              class="rounded-lg border px-3 py-1.5 text-[12px] transition"
              :class="form.display_format === 'md' ? 'border-accent bg-accent-soft font-semibold text-accent' : 'border-line text-ink-2'"
              @click="setFormat('md')"
            >Markdown</button>
            <span class="text-[10.5px] text-muted">发布后按这一份展示</span>
          </div>
          <p v-if="displayEmpty" class="mt-2 text-[10.5px] text-[#a3786a]">
            当前展示格式对应的内容还是空的，发布前请补全或切换格式。
          </p>
        </div>

        <div class="mt-4 overflow-hidden rounded-xl border border-line bg-surface">
          <div class="flex items-center gap-1 border-b border-line px-3 py-2">
            <button
              type="button"
              class="rounded-md px-3 py-1 text-[12px]"
              :class="tab === 'html' ? 'bg-accent-soft font-semibold text-accent' : 'text-ink-2'"
              @click="tab = 'html'"
            >富文本<span v-if="htmlEmpty" class="ml-1 text-[9px] text-muted">空</span></button>
            <button
              type="button"
              class="rounded-md px-3 py-1 text-[12px]"
              :class="tab === 'md' ? 'bg-accent-soft font-semibold text-accent' : 'text-ink-2'"
              @click="tab = 'md'"
            >Markdown<span v-if="mdEmpty" class="ml-1 text-[9px] text-muted">空</span></button>
            <span class="ml-auto hidden text-[10px] text-muted md:block">两份内容独立保存，切换不会互相转换</span>
          </div>

          <div v-show="tab === 'html'" class="p-2">
            <RichEditor v-model="form.content_html" placeholder="用富文本写正文，支持表格、任务列表、音视频、附件与图片…" />
          </div>
          <div v-show="tab === 'md'" class="p-2">
            <MarkdownEditor v-model="form.content_md" placeholder="用 Markdown 写正文，支持表格、任务列表、公式、图片与附件…" />
          </div>
        </div>
      </template>
    </main>

    <NModal
      v-model:show="previewOpen"
      preset="card"
      title="预览"
      :style="{ width: '760px', maxWidth: '94vw' }"
      @after-enter="enhanceRenderedContent(previewEl)"
    >
      <p v-if="previewLoading" class="text-[12px] text-muted">正在渲染…</p>
      <div ref="previewEl" class="prose max-h-[70vh] overflow-y-auto" v-html="previewHTML" />
      <p v-if="!previewLoading && !previewHTML" class="text-[12px] text-muted">这一份内容还是空的。</p>
    </NModal>
  </div>
</template>
