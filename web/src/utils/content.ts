import { renderMath } from './katex'

const boundRoots = new WeakSet<HTMLElement>()

// 在已清洗的 HTML 渲染到 DOM 后做展示层增强：表格外包滚动容器、代码块补语言栏与复制按钮、按需渲染公式。
export function enhanceRenderedContent(root: HTMLElement | null | undefined): void {
  if (!root) return

  root.querySelectorAll('table').forEach((table) => {
    const parent = table.parentElement
    if (parent && parent.classList.contains('table-scroll')) return
    const wrapper = document.createElement('div')
    wrapper.className = 'table-scroll'
    table.parentNode?.insertBefore(wrapper, table)
    wrapper.appendChild(table)
  })

  root.querySelectorAll('pre').forEach((pre) => {
    const parent = pre.parentElement
    if (parent && parent.classList.contains('code-card')) return
    if (parent && parent.classList.contains('code-head')) return
    const code = pre.querySelector('code')
    const cls = code?.className || ''
    const match = cls.match(/(?:^|\s)language-([a-zA-Z0-9_+-]+)/)
    const lang = match ? match[1].toUpperCase() : 'TEXT'

    const wrapper = document.createElement('div')
    wrapper.className = 'code-card'
    pre.parentNode?.insertBefore(wrapper, pre)

    const head = document.createElement('div')
    head.className = 'code-head'
    const label = document.createElement('span')
    label.textContent = lang
    const btn = document.createElement('button')
    btn.type = 'button'
    btn.className = 'code-copy'
    btn.setAttribute('data-copy-code', '')
    btn.textContent = '复制'
    head.appendChild(label)
    head.appendChild(btn)

    wrapper.appendChild(head)
    wrapper.appendChild(pre)
  })

  root.querySelectorAll('img').forEach((img) => {
    if (!img.getAttribute('loading')) img.setAttribute('loading', 'lazy')
    if (!img.getAttribute('decoding')) img.setAttribute('decoding', 'async')
  })

  if (!boundRoots.has(root)) {
    boundRoots.add(root)
    root.addEventListener('click', (event) => {
      const target = event.target as HTMLElement | null
      const btn = target?.closest<HTMLButtonElement>('[data-copy-code]')
      if (!btn || !root.contains(btn)) return
      const pre = btn.closest('.code-card')?.querySelector('pre')
      if (!pre) return
      const text = pre.textContent || ''
      void copyText(text).then(() => {
        btn.textContent = '已复制'
        window.setTimeout(() => { btn.textContent = '复制' }, 1600)
      })
    })
  }

  void renderMath(root)
}

async function copyText(text: string): Promise<void> {
  if (navigator.clipboard && window.isSecureContext) {
    try {
      await navigator.clipboard.writeText(text)
      return
    } catch {
      // 剪贴板权限拒绝时回退到 execCommand
    }
  }
  const area = document.createElement('textarea')
  area.value = text
  area.style.position = 'fixed'
  area.style.opacity = '0'
  document.body.appendChild(area)
  area.select()
  try { document.execCommand('copy') } catch { /* 忽略不支持环境 */ }
  document.body.removeChild(area)
}
