// 仅在正文中出现公式分隔符时才按需加载 KaTeX 样式与渲染器。
export async function renderMath(element: HTMLElement | null | undefined): Promise<void> {
  if (!element) return
  const text = element.textContent || ''
  if (!text.includes('$') && !text.includes('\\(') && !text.includes('\\[')) return
  await import('katex/dist/katex.min.css')
  const mod = await import('katex/contrib/auto-render')
  mod.default(element, {
    delimiters: [
      { left: '$$', right: '$$', display: true },
      { left: '$', right: '$', display: false },
      { left: '\\[', right: '\\]', display: true },
      { left: '\\(', right: '\\)', display: false },
    ],
    throwOnError: false,
  })
}
