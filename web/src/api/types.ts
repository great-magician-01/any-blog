export interface Category {
  id: number
  slug: string
  name: string
  color: string
  count: number
}

export interface Tag {
  id: number
  slug: string
  name: string
  count: number
}

export type PostStatus = 'draft' | 'published'
export type DisplayFormat = 'html' | 'md'

export interface PostSummary {
  id: number
  slug: string
  title: string
  summary: string
  cover_url: string
  status: PostStatus
  reading_minutes: number
  published_at: string | null
  updated_at: string
  category?: Category | null
}

export interface Post extends PostSummary {
  content_md: string
  content_html: string
  display_format: DisplayFormat
  rendered_html: string
  tags: Tag[]
}

export interface ListResult {
  items: PostSummary[]
  next_cursor: string
  total: number
}

export interface AuthUser {
  id: number
  username: string
  display_name: string
}

export interface PostInput {
  title: string
  content_md: string
  content_html: string
  display_format: DisplayFormat
  category_id: number | null
  summary: string
  tags: string[]
  status: PostStatus
}
