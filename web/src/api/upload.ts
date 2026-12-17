import { api } from './client'

export type UploadKind = 'image' | 'audio' | 'video' | 'file'

export interface UploadResult {
  url: string
  mime: string
  kind: UploadKind
  name: string
  size: number
}

// 与后端内置白名单保持一致，仅用于文件选择框与即时提示；最终以服务端校验为准。
export const ALLOWED_EXTENSIONS = [
  'jpg', 'jpeg', 'png', 'webp', 'gif',
  'mp3', 'm4a', 'wav', 'ogg', 'flac', 'aac',
  'mp4', 'webm', 'mov',
  'pdf', 'txt', 'md', 'doc', 'docx', 'xls', 'xlsx', 'ppt', 'pptx', 'zip',
]

export const ACCEPT_IMAGE = '.jpg,.jpeg,.png,.webp,.gif'
export const ACCEPT_ALL = ALLOWED_EXTENSIONS.map((ext) => '.' + ext).join(',')

export function isAllowedFile(file: File): boolean {
  const ext = file.name.split('.').pop()?.toLowerCase() ?? ''
  return ALLOWED_EXTENSIONS.includes(ext)
}

export async function uploadAttachment(file: File): Promise<UploadResult> {
  const form = new FormData()
  form.append('file', file)
  // 音视频体积较大，上传请求不沿用默认的 20 秒超时。
  const { data } = await api.post<UploadResult>('/uploads', form, { timeout: 10 * 60 * 1000 })
  return data
}

export function pickFiles(accept = ACCEPT_ALL, multiple = false): Promise<File[]> {
  return new Promise((resolve) => {
    const input = document.createElement('input')
    input.type = 'file'
    input.accept = accept
    input.multiple = multiple
    input.onchange = () => resolve(Array.from(input.files ?? []))
    input.click()
  })
}

export async function pickFile(accept = ACCEPT_ALL): Promise<File | null> {
  const files = await pickFiles(accept, false)
  return files[0] ?? null
}
