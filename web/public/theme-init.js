// 首屏主题预置：在 body 渲染前同步执行，避免深色模式刷新闪浅色。
// 放在外链脚本中执行，以符合后端 CSP 的 script-src 'self'（禁止内联脚本）。
(function () {
  try {
    var saved = localStorage.getItem('suiji-theme')
    var dark = saved === 'dark' || (saved !== 'light' && window.matchMedia('(prefers-color-scheme: dark)').matches)
    document.documentElement.dataset.theme = dark ? 'dark' : 'light'
  } catch (e) {
    document.documentElement.dataset.theme = 'light'
  }
})()
