const TONE_CLASSES: Record<string, string> = {
  frontend: 'cat-tone-code',
  design: 'cat-tone-design',
  reading: 'cat-tone-read',
  life: 'cat-tone-life',
}

// 内置分类使用深浅色成对色板；其他 slug 返回空串并回退到分类自带颜色
export function categoryToneClass(slug?: string | null): string {
  if (!slug) return ''
  return TONE_CLASSES[slug] || ''
}
