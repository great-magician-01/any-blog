import renderMathInElement from 'katex/contrib/auto-render'

export function renderMath(element: HTMLElement | null | undefined) {
  if (!element) return
  renderMathInElement(element, {
    delimiters: [
      { left: '$$', right: '$$', display: true },
      { left: '$', right: '$', display: false },
      { left: '\\[', right: '\\]', display: true },
      { left: '\\(', right: '\\)', display: false },
    ],
    throwOnError: false,
  })
}
