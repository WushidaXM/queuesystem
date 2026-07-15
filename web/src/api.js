import axios from 'axios'

const api = axios.create({ baseURL: '/api', timeout: 30000 })

api.interceptors.request.use((config) => {
  const scope = config.url?.includes('/screen') ? 'screen' : 'admin'
  const key = scope === 'screen' ? 'screen_token' : 'admin_token'
  const token = localStorage.getItem(key)
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
})

api.interceptors.response.use(
  (res) => {
    const d = res.data
    if (d.code !== 0) return Promise.reject(new Error(d.message || '请求失败'))
    return d.data
  },
  (err) => Promise.reject(err)
)

export default api

export function fenToYuan(fen) {
  return (fen / 100).toFixed(2)
}

export function formatTime(t) {
  if (!t) return '-'
  return new Date(t).toLocaleString('zh-CN')
}
