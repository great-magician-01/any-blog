<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { EditorContent, Node, mergeAttributes, useEditor } from '@tiptap/vue-3'
import StarterKit from '@tiptap/starter-kit'
import Image from '@tiptap/extension-image'
import Placeholder from '@tiptap/extension-placeholder'
import TaskList from '@tiptap/extension-task-list'
import TaskItem from '@tiptap/extension-task-item'
import { Table, TableRow, TableHeader, TableCell } from '@tiptap/extension-table'
import { NButton, NInput, NModal, useMessage } from 'naive-ui'
import { errorMessage } from '../api/client'
import { ACCEPT_ALL, ACCEPT_IMAGE, isAllowedFile, pickFile, pickFiles, uploadAttachment, type UploadResult } from '../api/upload'

const props = defineProps<{ modelValue: string; placeholder?: string }>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
const message = useMessage()

const linkOpen = ref(false)
const linkUrl = ref('')
const videoOpen = ref(false)
const videoUrl = ref('')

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

// 上传的音视频以原生播放器节点保存，保证重新打开与发布后都不丢失。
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

function isActive(name: string) {
  return editor.value?.isActive(name) ?? false
}
</script>

<template>
  <div class="overflow-hidden rounded-xl border border-line bg-surface">
    <div class="flex flex-wrap items-center gap-1 border-b border-line bg-surface-2 px-2 py-1.5">
      <button type="button" class="tb" :class="isActive('bold') && 'on'" @click="editor?.chain().focus().toggleBold().run()">B</button>
      <button type="button" class="tb italic" :class="isActive('italic') && 'on'" @click="editor?.chain().focus().toggleItalic().run()">I</button>
      <button type="button" class="tb line-through" :class="isActive('strike') && 'on'" @click="editor?.chain().focus().toggleStrike().run()">S</button>
      <span class="tb-sep" />
      <button type="button" class="tb" :class="isActive('heading') && 'on'" @click="editor?.chain().focus().toggleHeading({ level: 2 }).run()">H2</button>
      <button type="button" class="tb" @click="editor?.chain().focus().toggleHeading({ level: 3 }).run()">H3</button>
      <button type="button" class="tb" :class="isActive('bulletList') && 'on'" @click="editor?.chain().focus().toggleBulletList().run()">• 列表</button>
      <button type="button" class="tb" :class="isActive('orderedList') && 'on'" @click="editor?.chain().focus().toggleOrderedList().run()">1. 列表</button>
      <button type="button" class="tb" :class="isActive('taskList') && 'on'" @click="editor?.chain().focus().toggleTaskList().run()">☑ 任务</button>
      <span class="tb-sep" />
      <button type="button" class="tb" :class="isActive('blockquote') && 'on'" @click="editor?.chain().focus().toggleBlockquote().run()">引用</button>
      <button type="button" class="tb" :class="isActive('codeBlock') && 'on'" @click="editor?.chain().focus().toggleCodeBlock().run()">代码</button>
      <button type="button" class="tb" :class="isActive('link') && 'on'" @click="openLink()">链接</button>
      <button type="button" class="tb" @click="chooseImage()">图片</button>
      <button type="button" class="tb" @click="chooseAttachment()">附件</button>
      <button type="button" class="tb" @click="editor?.chain().focus().insertTable({ rows: 3, cols: 3, withHeaderRow: true }).run()">表格</button>
      <button type="button" class="tb" @click="videoOpen = true">视频</button>
      <span class="tb-sep" />
      <button type="button" class="tb" @click="editor?.chain().focus().undo().run()">撤销</button>
      <button type="button" class="tb" @click="editor?.chain().focus().redo().run()">重做</button>
      <button type="button" class="tb" @click="editor?.chain().focus().setHorizontalRule().run()">分割线</button>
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
      <p class="mb-2 text-[11px] text-muted">支持 YouTube / Bilibili / Vimeo 的嵌入地址。</p>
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

<style scoped>
.tb {
  padding: 2px 6px;
  border-radius: 5px;
  font-size: 11.5px;
  color: var(--ink-2);
  transition: background 0.16s, color 0.16s;
}
.tb:hover { background: var(--surface); color: var(--ink); }
.tb.on { background: var(--accent-soft); color: var(--accent); font-weight: 600; }
.tb-sep { width: 1px; height: 14px; margin: 0 3px; background: var(--line-2); }
</style>
