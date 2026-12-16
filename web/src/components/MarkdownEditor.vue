<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { api, errorMessage } from '../api/client'
import { pickFile, uploadImage } from '../api/upload'
import { renderMath } from '../utils/katex'

const props = defineProps<{ modelValue: string; placeholder?: string }>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
const message = useMessage()

const textarea = ref<HTMLTextAreaElement | null>(null)
const previewing = ref(false)
const previewHTML = ref('')
const previewLoading = ref(false)
const previewEl = ref<HTMLElement | null>(null)
let timer = 0

function update(value: string) {
  emit('update:modelValue', value)
}

function wrap(before: string, after = before, fallback = '文本') {
  const el = textarea.value
  if (!el) return
  const value = props.modelValue
  const start = el.selectionStart
  const end = el.selectionEnd
  const selected = value.slice(start, end) || fallback
  const next = value.slice(0, start) + before + selected + after + value.slice(end)
  update(next)
  void nextTick(() => {
    el.focus()
    el.setSelectionRange(start + before.length, start + before.length + selected.length)
  })
}

function insertAtCursor(text: string, position?: number) {
  const el = textarea.value
  const start = position ?? (el ? el.selectionStart : props.modelValue.length)
  const next = props.modelValue.slice(0, start) + text + props.modelValue.slice(start)
  update(next)
}

async function insertImages(files: File[], position?: number) {
  const images: string[] = []
  for (const file of files) {
    try {
      const url = await uploadImage(file)
      images.push('![' + file.name.replace(/\.[^.]+$/, '') + '](' + url + ')')
    } catch (error) {
      message.error(errorMessage(error, '图片上传失败'))
    }
  }
  if (images.length) insertAtCursor(images.join('\n\n'), position)
}

async function chooseImage() {
  const file = await pickFile()
  if (!file) return
  await insertImages([file])
}

function handlePaste(event: ClipboardEvent) {
  const files = Array.from(event.clipboardData?.files ?? []).filter((file) => file.type.startsWith('image/'))
  if (!files.length) return
  event.preventDefault()
  const position = textarea.value?.selectionStart ?? props.modelValue.length
  void insertImages(files, position)
}

async function loadPreview() {
  previewLoading.value = true
  try {
    const { data } = await api.post<{ html: string }>('/preview', { format: 'md', content: props.modelValue })
    previewHTML.value = data.html
    await nextTick()
    renderMath(previewEl.value)
  } catch (error) {
    previewHTML.value = '<p>' + errorMessage(error, '预览失败') + '</p>'
  } finally {
    previewLoading.value = false
  }
}

function togglePreview() {
  previewing.value = !previewing.value
  if (previewing.value) void loadPreview()
}

watch(
  () => props.modelValue,
  () => {
    if (!previewing.value) return
    window.clearTimeout(timer)
    timer = window.setTimeout(() => { void loadPreview() }, 400)
  },
)
</script>

<template>
  <div class="overflow-hidden rounded-xl border border-line bg-surface">
    <div class="flex flex-wrap items-center gap-1 border-b border-line bg-surface-2 px-2 py-1.5">
      <button type="button" class="mb" @click="wrap('**')">B</button>
      <button type="button" class="mb italic" @click="wrap('*')">I</button>
      <button type="button" class="mb" @click="wrap('[', '](https://)', '链接文字')">链接</button>
      <button type="button" class="mb" @click="chooseImage()">图片</button>
      <button type="button" class="mb" @click="wrap('`')">行内代码</button>
      <button type="button" class="mb" @click="insertAtCursor('\n\n| 列 1 | 列 2 |\n| --- | --- |\n| 内容 | 内容 |\n')">表格</button>
      <button type="button" class="mb" @click="insertAtCursor('\n> 引用\n')">引用</button>
      <button type="button" class="mb" @click="insertAtCursor('\n~~~\n代码\n~~~\n')">代码块</button>
      <button type="button" class="mb ml-auto" :class="previewing && 'on'" @click="togglePreview">
        {{ previewing ? '继续编辑' : '预览' }}
      </button>
    </div>

    <div class="grid md:grid-cols-2">
      <textarea
        v-show="!previewing"
        ref="textarea"
        :value="modelValue"
        :placeholder="placeholder || '用 Markdown 写正文…'"
        spellcheck="false"
        class="min-h-[380px] w-full resize-y bg-transparent px-4 py-3 font-mono text-[13px] leading-7 text-ink outline-none placeholder:text-muted md:min-h-[440px]"
        @input="update(($event.target as HTMLTextAreaElement).value)"
        @paste="handlePaste"
      />
      <div v-show="previewing" class="max-h-[640px] overflow-y-auto px-4 py-3 md:border-l md:border-line">
        <p v-if="previewLoading" class="text-[11px] text-muted">正在渲染…</p>
        <div ref="previewEl" class="prose" v-html="previewHTML" />
      </div>
      <div v-show="!previewing" class="hidden border-l border-line px-4 py-3 md:block">
        <p class="mb-2 font-mono text-[9.5px] uppercase tracking-[.14em] text-muted">提示</p>
        <p class="text-[11px] leading-relaxed text-muted">
          支持表格、任务列表、代码块与 $公式$；图片会插入到光标位置。
          富文本与 Markdown 是两份独立内容，发布时以所选的展示格式为准。
        </p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.mb {
  padding: 2px 7px;
  border-radius: 5px;
  font-size: 11.5px;
  color: var(--ink-2);
  transition: background 0.16s, color 0.16s;
}
.mb:hover { background: var(--surface); color: var(--ink); }
.mb.on { background: var(--accent-soft); color: var(--accent); font-weight: 600; }
</style>
