<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { api, errorMessage } from '../api/client'
import { ACCEPT_ALL, ACCEPT_IMAGE, isAllowedFile, pickFile, pickFiles, uploadAttachment, type UploadResult } from '../api/upload'
import { enhanceRenderedContent } from '../utils/content'
import AppIcon from './AppIcon.vue'

const props = defineProps<{ modelValue: string; placeholder?: string }>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
const message = useMessage()

const BT = String.fromCharCode(96)
const textarea = ref<HTMLTextAreaElement | null>(null)
const sideBySide = ref(true)
const mobilePane = ref<'edit' | 'preview'>('edit')
const isNarrow = ref(false)
const previewHTML = ref('')
const previewLoading = ref(false)
const previewEl = ref<HTMLElement | null>(null)
let timer = 0
let mediaQuery: MediaQueryList | null = null

const previewVisible = computed(() => (isNarrow.value ? mobilePane.value === 'preview' : sideBySide.value))

function onMediaChange(event: MediaQueryListEvent) {
  isNarrow.value = event.matches
}

onMounted(() => {
  mediaQuery = window.matchMedia('(max-width: 959px)')
  isNarrow.value = mediaQuery.matches
  mediaQuery.addEventListener('change', onMediaChange)
  if (previewVisible.value) void loadPreview()
})

onBeforeUnmount(() => {
  window.clearTimeout(timer)
  mediaQuery?.removeEventListener('change', onMediaChange)
})

function update(value: string) {
  emit('update:modelValue', value)
}

function applyEdit(next: string, selectionStart: number, selectionEnd = selectionStart) {
  update(next)
  void nextTick(() => {
    const el = textarea.value
    if (!el) return
    el.focus()
    el.setSelectionRange(selectionStart, selectionEnd)
  })
}

function wrap(before: string, after = before, fallback = '文本') {
  const el = textarea.value
  const value = props.modelValue
  const start = el ? el.selectionStart : value.length
  const end = el ? el.selectionEnd : value.length
  const selected = value.slice(start, end) || fallback
  const next = value.slice(0, start) + before + selected + after + value.slice(end)
  applyEdit(next, start + before.length, start + before.length + selected.length)
}

function insertAtCursor(text: string, position?: number) {
  const el = textarea.value
  const start = position ?? (el ? el.selectionStart : props.modelValue.length)
  const next = props.modelValue.slice(0, start) + text + props.modelValue.slice(start)
  applyEdit(next, start + text.length)
}

function insertLinePrefix(prefix: string) {
  const value = props.modelValue
  const el = textarea.value
  const pos = el ? el.selectionStart : value.length
  const lineStart = value.lastIndexOf('\n', Math.max(0, pos - 1)) + 1
  const next = value.slice(0, lineStart) + prefix + value.slice(lineStart)
  applyEdit(next, pos + prefix.length)
}

function escapeMarkdownText(value: string) {
  return value.replace(/([\\\[\]])/g, '\\$1')
}

function markdownSnippet(result: UploadResult, originalName: string): string {
  if (result.kind === 'image') {
    const alt = escapeMarkdownText(originalName.replace(/\.[^.]+$/, ''))
    return '![' + alt + '](' + result.url + ')'
  }
  if (result.kind === 'audio') {
    return '<audio controls src="' + result.url + '"></audio>'
  }
  if (result.kind === 'video') {
    return '<video controls preload="metadata" src="' + result.url + '"></video>'
  }
  return '[' + escapeMarkdownText(originalName) + '](' + result.url + ')'
}

async function insertFiles(files: File[], position?: number) {
  const snippets: string[] = []
  for (const file of files) {
    if (!isAllowedFile(file)) {
      message.error('不支持的文件类型：' + file.name)
      continue
    }
    try {
      const result = await uploadAttachment(file)
      snippets.push(markdownSnippet(result, file.name))
    } catch (error) {
      message.error(errorMessage(error, '附件上传失败'))
    }
  }
  if (snippets.length) insertAtCursor('\n\n' + snippets.join('\n\n') + '\n\n', position)
}

async function chooseImage() {
  const file = await pickFile(ACCEPT_IMAGE)
  if (!file) return
  await insertFiles([file])
}

async function chooseAttachment() {
  const files = await pickFiles(ACCEPT_ALL, true)
  if (!files.length) return
  await insertFiles(files)
}

function handlePaste(event: ClipboardEvent) {
  const files = Array.from(event.clipboardData?.files ?? [])
  if (!files.length) return
  event.preventDefault()
  const position = textarea.value?.selectionStart ?? props.modelValue.length
  void insertFiles(files, position)
}

async function loadPreview() {
  previewLoading.value = true
  try {
    const { data } = await api.post<{ html: string }>('/preview', { format: 'md', content: props.modelValue })
    previewHTML.value = data.html
    await nextTick()
    enhanceRenderedContent(previewEl.value)
  } catch (error) {
    previewHTML.value = '<p>' + errorMessage(error, '预览失败') + '</p>'
  } finally {
    previewLoading.value = false
  }
}

watch(
  () => props.modelValue,
  () => {
    if (!previewVisible.value) return
    window.clearTimeout(timer)
    timer = window.setTimeout(() => { void loadPreview() }, 350)
  },
)

watch(previewVisible, (visible) => {
  if (visible) void loadPreview()
})

function onKeydown(event: KeyboardEvent) {
  if (event.isComposing || event.keyCode === 229) return
  const el = textarea.value
  const mod = event.ctrlKey || event.metaKey
  if (mod) {
    const key = event.key.toLowerCase()
    if (key === 'b') { event.preventDefault(); wrap('**'); return }
    if (key === 'i') { event.preventDefault(); wrap('*'); return }
    if (key === 'k') { event.preventDefault(); wrap('[', '](https://)', '链接文字'); return }
    return
  }
  if (event.key === 'Tab') {
    event.preventDefault()
    const start = el ? el.selectionStart : props.modelValue.length
    const value = props.modelValue
    if (event.shiftKey) {
      const lineStart = value.lastIndexOf('\n', Math.max(0, start - 1)) + 1
      if (value.slice(lineStart, lineStart + 2) === '  ') {
        const next = value.slice(0, lineStart) + value.slice(lineStart + 2)
        applyEdit(next, Math.max(lineStart, start - 2))
      }
    } else {
      insertAtCursor('  ', start)
    }
    return
  }
  if (event.key === 'Enter' && !event.shiftKey && el) {
    const value = props.modelValue
    const pos = el.selectionStart
    const lineStart = value.lastIndexOf('\n', Math.max(0, pos - 1)) + 1
    const lineEndIndex = value.indexOf('\n', pos)
    const lineEnd = lineEndIndex === -1 ? value.length : lineEndIndex
    const fullLine = value.slice(lineStart, lineEnd)
    const m = fullLine.match(/^(\s*(?:[-*+] |\d+\. ))(\[[ xX]\] )?/)
    if (!m) return
    event.preventDefault()
    const emptyItem = fullLine.slice(m[0].length).trim() === ''
    if (emptyItem) {
      const next = value.slice(0, lineStart) + value.slice(lineEnd)
      applyEdit(next, lineStart)
      return
    }
    let bullet = m[1]
    const numMatch = bullet.match(/(\d+)\./)
    if (numMatch) bullet = bullet.replace(numMatch[0], String(Number(numMatch[1]) + 1) + '.')
    const insert = '\n' + bullet + (m[2] ? '[ ] ' : '')
    const next = value.slice(0, pos) + insert + value.slice(pos)
    applyEdit(next, pos + insert.length)
  }
}
</script>

<template>
  <div class="editor-pane">
    <div class="fmt-toolbar" role="toolbar" aria-label="Markdown 格式工具栏">
      <button type="button" class="tool-btn" title="加粗 (Ctrl+B)" aria-label="加粗" @mousedown.prevent @click="wrap('**')"><AppIcon name="bold" :size="16" /></button>
      <button type="button" class="tool-btn" title="斜体 (Ctrl+I)" aria-label="斜体" @mousedown.prevent @click="wrap('*')"><AppIcon name="italic" :size="16" /></button>
      <button type="button" class="tool-btn tool-text" title="标题 2" aria-label="标题 2" @mousedown.prevent @click="insertLinePrefix('## ')">H2</button>
      <button type="button" class="tool-btn tool-text" title="标题 3" aria-label="标题 3" @mousedown.prevent @click="insertLinePrefix('### ')">H3</button>
      <span class="tool-sep" />
      <button type="button" class="tool-btn" title="无序列表" aria-label="无序列表" @mousedown.prevent @click="insertLinePrefix('- ')"><AppIcon name="ul" :size="16" /></button>
      <button type="button" class="tool-btn" title="有序列表" aria-label="有序列表" @mousedown.prevent @click="insertLinePrefix('1. ')"><AppIcon name="ol" :size="16" /></button>
      <button type="button" class="tool-btn" title="任务列表" aria-label="任务列表" @mousedown.prevent @click="insertLinePrefix('- [ ] ')"><AppIcon name="task" :size="16" /></button>
      <span class="tool-sep" />
      <button type="button" class="tool-btn" title="引用" aria-label="引用" @mousedown.prevent @click="insertLinePrefix('> ')"><AppIcon name="quote" :size="16" /></button>
      <button type="button" class="tool-btn" title="行内代码" aria-label="行内代码" @mousedown.prevent @click="wrap(BT)"><AppIcon name="code" :size="16" /></button>
      <button type="button" class="tool-btn" title="链接 (Ctrl+K)" aria-label="链接" @mousedown.prevent @click="wrap('[', '](https://)', '链接文字')"><AppIcon name="link" :size="16" /></button>
      <button type="button" class="tool-btn" title="代码块" aria-label="代码块" @mousedown.prevent @click="insertAtCursor('\n\n' + BT + BT + BT + '\n代码\n' + BT + BT + BT + '\n')"><AppIcon name="file" :size="16" /></button>
      <span class="tool-sep" />
      <button type="button" class="tool-btn" title="图片" aria-label="图片" @click="chooseImage()"><AppIcon name="image" :size="16" /></button>
      <button type="button" class="tool-btn" title="附件" aria-label="附件" @click="chooseAttachment()"><AppIcon name="paperclip" :size="16" /></button>
      <button type="button" class="tool-btn" title="表格" aria-label="表格" @mousedown.prevent @click="insertAtCursor('\n\n| 列 1 | 列 2 |\n| --- | --- |\n| 内容 | 内容 |\n')"><AppIcon name="table" :size="16" /></button>

      <div class="toolbar-right">
        <button type="button" class="live-toggle side-toggle" :class="{ on: sideBySide }" :aria-pressed="sideBySide" @click="sideBySide = !sideBySide">
          <AppIcon name="eye" :size="14" />
          <span>{{ sideBySide ? '并排预览' : '开启预览' }}</span>
        </button>
        <div class="mobile-pane-tabs">
          <button type="button" class="mp-tab" :class="{ on: mobilePane === 'edit' }" @click="mobilePane = 'edit'">编辑</button>
          <button type="button" class="mp-tab" :class="{ on: mobilePane === 'preview' }" @click="mobilePane = 'preview'">预览</button>
        </div>
      </div>
    </div>

    <div class="md-split" :class="{ 'side-on': sideBySide, 'mobile-preview': mobilePane === 'preview' }">
      <div class="md-source-col">
        <textarea
          ref="textarea"
          :value="modelValue"
          :placeholder="placeholder || '用 Markdown 写正文…'"
          spellcheck="false"
          aria-label="Markdown 正文"
          class="md-textarea"
          @input="update(($event.target as HTMLTextAreaElement).value)"
          @paste="handlePaste"
          @keydown="onKeydown"
        />
      </div>
      <div class="md-preview-col">
        <div class="md-pane-head"><span>实时预览</span><span v-if="previewLoading">渲染中…</span><span v-else>与发布页一致</span></div>
        <div ref="previewEl" class="prose md-preview-body" v-html="previewHTML" />
      </div>
    </div>
  </div>
</template>
