import axios, { AxiosError } from 'axios'

export const api = axios.create({
  baseURL: '/api',
  withCredentials: true,
  timeout: 20000,
})

api.interceptors.response.use(
  (response) => response,
  (error: AxiosError) => {
    // GET /auth/me 是路由守卫的登录态探测：其 401 由 fetchMe 与路由守卫统一跳转，避免重复 replace 覆盖 redirect
    const isAuthProbe = String(error.config?.method || '').toLowerCase() === 'get' && error.config?.url === '/auth/me'
    if (error.response?.status === 401 && !isAuthProbe) {
      window.dispatchEvent(new CustomEvent('auth:unauthorized'))
    }
    return Promise.reject(error)
  },
)

export function errorMessage(error: unknown, fallback = '操作失败'): string {
  if (axios.isAxiosError(error)) {
    const data = error.response?.data as { error?: string } | undefined
    if (data?.error) return data.error
    if (error.response?.status === 401) return '请先登录'
    if (error.code === 'ECONNABORTED') return '请求超时，请重试'
  }
  return fallback
}
