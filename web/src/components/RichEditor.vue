<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { EditorContent, Node, mergeAttributes, useEditor } from '@tiptap/vue-3'
import StarterKit from '@tiptap/starter-kit'
import Image from '@tiptap/extension-image'
import Placeholder from '@tiptap/extension-placeholder'
import TaskList from '@tiptap/extension-task-list'
import TaskItem from '@tiptap/extension-task-item'
import { Table, TableRow, TableHeader, TableCell } from '@tiptap/extension-table'
import { NButton, NInput, NModal, useMessage } from 'naive-ui'
import AppIcon from './AppIcon.vue'
import { errorMessage } from '../api/client'
import { ACCEPT_ALL, ACCEPT_IMAGE, isAllowedFile, pickFile, pickFiles, uploadAttachment, type UploadResult } from '../api/upload'

const props = defineProps<{ modelValue: string; placeholder?: string }>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
const message = useMessage()

const linkOpen = ref(false)
const linkUrl = ref('')
const videoOpen = ref(false)
const videoUrl = ref('')
const stateTick = ref(0)

const Iframe = Node.create({
  name: 'iframe',
  group: 'block',
  atom: true,
  addAttributes() {
    return {
      src: { default: null },
      width: { default: '100%' },
      height: { default: '360' },
    }
  },
  parseHTML() {
    return [{ tag: 'iframe' }]
  },
  renderHTML({ HTMLAttributes }) {
    return ['iframe', mergeAttributes(HTMLAttributes, { frameborder: '0', allowfullscreen: 'true' })]
  },
})

const Video = Node.create({
  name: 'video',
  group: 'block',
  atom: true,
  draggable: true,
  addAttributes() {
    return {
      src: { default: null },
      poster: { default: null },
      preload: { default: 'metadata' },
      width: { default: null },
      height: { default: null },
    }
  },
  parseHTML() {
    return [{ tag: 'video[src]' }]
  },
  renderHTML({ HTMLAttributes }) {
    return ['video', mergeAttributes({ controls: 'true', playsinline: 'true', preload: 'metadata' }, HTMLAttributes)]
  },
})

const Audio = Node.create({
  name: 'audio',
  group: 'block',
  atom: true,
  draggable: true,
  addAttributes() {
    return {
      src: { default: null },
      preload: { default: 'metadata' },
    }
  },
  parseHTML() {
    return [{ tag: 'audio[src]' }]
  },
  renderHTML({ HTMLAttributes }) {
    return ['audio', mergeAttributes({ controls: 'true', preload: 'metadata' }, HTMLAttributes)]
  },
})

const editor = useEditor({
  content: props.modelValue,
  extensions: [
    StarterKit.configure({
      heading: { levels: [1, 2, 3] },
      link: { openOnClick: false },
    }),
    Image.configure({ inline: false, allowBase64: false }),
    Placeholder.configure({ placeholder: props.placeholder || '开始写正文…' }),
    TaskList,
    TaskItem.configure({ nested: true }),
    Table.configure({ resizable: false }),
    TableRow,
    TableHeader,
    TableCell,
    Video,
    Audio,
    Iframe,
  ],
  onTransaction: () => { stateTick.value += 1 },
  onSelectionUpdate: () => { stateTick.value += 1 },
  editorProps: {
    attributes: { class: 'tiptap' },
    handleDrop(_view, event) {
      const files = Array.from(event.dataTransfer?.files ?? [])
      if (!files.length) return false
      event.preventDefault()
      void insertFiles(files)
      return true
    },
    handlePaste(_view, event) {
      const files = Array.from(event.clipboardData?.files ?? [])
      if (!files.length) return false
      event.preventDefault()
      void insertFiles(files)
      return true
    },
  },
  onUpdate: ({ editor: instance }) => {
    emit('update:modelValue', instance.getHTML())
  },
})

watch(
  () => props.modelValue,
  (value) => {
    if (!editor.value) return
    if (value === editor.value.getHTML()) return
    editor.value.commands.setContent(value || '')
  },
)

onBeforeUnmount(() => {
  editor.value?.destroy()
})

function insertUploaded(result: UploadResult, originalName: string) {
  const editorInstance = editor.value
  if (!editorInstance) return
  const chain = editorInstance.chain().focus()
  if (result.kind === 'image') {
    chain.setImage({ src: result.url }).run()
  } else if (result.kind === 'audio') {
    chain.insertContent({ type: 'audio', attrs: { src: result.url } }).run()
  } else if (result.kind === 'video') {
    chain.insertContent({ type: 'video', attrs: { src: result.url } }).run()
  } else {
    chain.insertContent({
      type: 'text',
      text: originalName,
      marks: [{ type: 'link', attrs: { href: result.url } }],
    }).run()
  }
}

async function insertFiles(files: File[]) {
  for (const file of files) {
    if (!isAllowedFile(file)) {
      message.error('不支持的文件类型：' + file.name)
      continue
    }
    try {
      const result = await uploadAttachment(file)
      insertUploaded(result, file.name)
    } catch (error) {
      message.error(errorMessage(error, '附件上传失败'))
    }
  }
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

function openLink() {
  linkUrl.value = editor.value?.getAttributes('link').href || ''
  linkOpen.value = true
}

function applyLink() {
  const href = linkUrl.value.trim()
  if (!href) {
    editor.value?.chain().focus().unsetLink().run()
  } else {
    editor.value?.chain().focus().extendMarkRange('link').setLink({ href }).run()
  }
  linkOpen.value = false
}

function applyVideo() {
  const src = videoUrl.value.trim()
  if (!src) {
    message.warning('请填写视频地址')
    return
  }
  editor.value?.chain().focus().insertContent({ type: 'iframe', attrs: { src } }).run()
  videoOpen.value = false
  videoUrl.value = ''
}

function isActive(name: string, attrs?: Record<string, unknown>) {
  void stateTick.value
  return editor.value?.isActive(name, attrs) ?? false
}

const currentBlock = computed(() => {
  void stateTick.value
  if (isActive('heading', { level: 1 })) return 'h1'
  if (isActive('heading', { level: 2 })) return 'h2'
  if (isActive('heading', { level: 3 })) return 'h3'
  return 'p'
})

function applyBlock(event: Event) {
  const value = (event.target as HTMLSelectElement).value
  const chain = editor.value?.chain().focus()
  if (!chain) return
  if (value === 'h1') chain.toggleHeading({ level: 1 }).run()
  else if (value === 'h2') chain.toggleHeading({ level: 2 }).run()
  else if (value === 'h3') chain.toggleHeading({ level: 3 }).run()
  else chain.setParagraph().run()
}

function insertTaskList() {
  editor.value?.chain().focus().toggleTaskList().run()
}
</script>

<template>
  <div class="editor-pane">
    <div class="fmt-toolbar rich-fmt-toolbar" role="toolbar" aria-label="富文本格式工具栏">
      <select class="block-select" :value="currentBlock" aria-label="段落样式" @change="applyBlock">
        <option value="p">正文</option>
        <option value="h1">标题 1</option>
        <option value="h2">标题 2</option>
        <option value="h3">标题 3</option>
      </select>
      <button type="button" class="tool-btn" :class="{ on: isActive('bold') }" title="加粗 (Ctrl+B)" aria-label="加粗" @mousedown.prevent @click="editor?.chain().focus().toggleBold().run()"><AppIcon name="bold" :size="16" /></button>
      <button type="button" class="tool-btn" :class="{ on: isActive('italic') }" title="斜体 (Ctrl+I)" aria-label="斜体" @mousedown.prevent @click="editor?.chain().focus().toggleItalic().run()"><AppIcon name="italic" :size="16" /></button>
      <button type="button" class="tool-btn" :class="{ on: isActive('strike') }" title="删除线" aria-label="删除线" @mousedown.prevent @click="editor?.chain().focus().toggleStrike().run()"><AppIcon name="strike" :size="16" /></button>
      <span class="tool-sep" />
      <button type="button" class="tool-btn" :class="{ on: isActive('bulletList') }" title="无序列表" aria-label="无序列表" @mousedown.prevent @click="editor?.chain().focus().toggleBulletList().run()"><AppIcon name="ul" :size="16" /></button>
      <button type="button" class="tool-btn" :class="{ on: isActive('orderedList') }" title="有序列表" aria-label="有序列表" @mousedown.prevent @click="editor?.chain().focus().toggleOrderedList().run()"><AppIcon name="ol" :size="16" /></button>
      <button type="button" class="tool-btn" :class="{ on: isActive('taskList') }" title="任务列表" aria-label="任务列表" @mousedown.prevent @click="insertTaskList()"><AppIcon name="task" :size="16" /></button>
      <span class="tool-sep" />
      <button type="button" class="tool-btn" :class="{ on: isActive('blockquote') }" title="引用" aria-label="引用" @mousedown.prevent @click="editor?.chain().focus().toggleBlockquote().run()"><AppIcon name="quote" :size="16" /></button>
      <button type="button" class="tool-btn" :class="{ on: isActive('codeBlock') }" title="代码块" aria-label="代码块" @mousedown.prevent @click="editor?.chain().focus().toggleCodeBlock().run()"><AppIcon name="code" :size="16" /></button>
      <button type="button" class="tool-btn" :class="{ on: isActive('link') }" title="链接" aria-label="链接" @mousedown.prevent @click="openLink()"><AppIcon name="link" :size="16" /></button>
      <span class="tool-sep" />
      <button type="button" class="tool-btn" title="插入图片" aria-label="插入图片" @mousedown.prevent @click="chooseImage()"><AppIcon name="image" :size="16" /></button>
      <button type="button" class="tool-btn" title="插入附件" aria-label="插入附件" @mousedown.prevent @click="chooseAttachment()"><AppIcon name="paperclip" :size="16" /></button>
      <button type="button" class="tool-btn" title="插入表格" aria-label="插入表格" @mousedown.prevent @click="editor?.chain().focus().insertTable({ rows: 3, cols: 3, withHeaderRow: true }).run()"><AppIcon name="table" :size="16" /></button>
      <button type="button" class="tool-btn" title="嵌入视频" aria-label="嵌入视频" @mousedown.prevent @click="videoOpen = true"><AppIcon name="film" :size="16" /></button>
      <span class="tool-sep" />
      <button type="button" class="tool-btn" title="撤销" aria-label="撤销" @mousedown.prevent @click="editor?.chain().focus().undo().run()"><AppIcon name="undo" :size="16" /></button>
      <button type="button" class="tool-btn" title="重做" aria-label="重做" @mousedown.prevent @click="editor?.chain().focus().redo().run()"><AppIcon name="redo" :size="16" /></button>
      <button type="button" class="tool-btn" title="分割线" aria-label="分割线" @mousedown.prevent @click="editor?.chain().focus().setHorizontalRule().run()"><AppIcon name="minus" :size="16" /></button>
    </div>

    <EditorContent v-if="editor" :editor="editor" />

    <NModal v-model:show="linkOpen" preset="card" title="插入链接" :style="{ width: '360px', maxWidth: '92vw' }">
      <NInput v-model:value="linkUrl" placeholder="https://…" @keyup.enter="applyLink" />
      <template #footer>
        <div class="flex justify-end gap-2">
          <NButton size="small" @click="linkOpen = false">取消</NButton>
          <NButton size="small" type="primary" @click="applyLink">确定</NButton>
        </div>
      </template>
    </NModal>

    <NModal v-model:show="videoOpen" preset="card" title="嵌入视频" :style="{ width: '400px', maxWidth: '92vw' }">
      <p class="mb-2 text-[12px] text-muted">支持 YouTube / Bilibili / Vimeo 的嵌入地址。</p>
      <NInput v-model:value="videoUrl" placeholder="https://player.bilibili.com/player.html?bvid=…" @keyup.enter="applyVideo" />
      <template #footer>
        <div class="flex justify-end gap-2">
          <NButton size="small" @click="videoOpen = false">取消</NButton>
          <NButton size="small" type="primary" @click="applyVideo">插入</NButton>
        </div>
      </template>
    </NModal>
  </div>
</template>
