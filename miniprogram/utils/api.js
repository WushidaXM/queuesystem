const app = getApp()

function fileBase() {
  return app.globalData.apiBase.replace(/\/api\/?$/, '')
}

function assetUrl(path) {
  if (!path) return ''
  if (path.startsWith('http')) return path
  const base = fileBase()
  if (path.startsWith('/')) return base + path
  return `${base}/uploads/${path}`
}

function request(method, url, data) {
  return new Promise((resolve, reject) => {
    wx.request({
      url: app.globalData.apiBase + url,
      method,
      data,
      header: {
        'Content-Type': 'application/json',
        Authorization: app.globalData.token ? `Bearer ${app.globalData.token}` : '',
      },
      success(res) {
        if (res.statusCode === 401) {
          app.globalData.token = ''
          app.globalData.user = null
          wx.removeStorageSync('token')
          wx.redirectTo({ url: '/pages/login/login' })
          reject(new Error('登录已过期，请重新登录'))
          return
        }
        const body = res.data
        if (!body || typeof body !== 'object') {
          reject(new Error('服务器响应异常'))
          return
        }
        if (body.code === 0) resolve(body.data)
        else reject(new Error(body.message || '请求失败'))
      },
      fail(err) {
        reject(new Error(err.errMsg || '网络请求失败，请检查 apiBase 配置与后端服务'))
      },
    })
  })
}

module.exports = {
  get: (url, data) => request('GET', url, data),
  post: (url, data) => request('POST', url, data),
  assetUrl,
  upload(filePath) {
    return new Promise((resolve, reject) => {
      wx.uploadFile({
        url: app.globalData.apiBase + '/mp/upload',
        filePath,
        name: 'file',
        header: { Authorization: `Bearer ${app.globalData.token}` },
        success(res) {
          if (res.statusCode === 401) {
            app.globalData.token = ''
            wx.removeStorageSync('token')
            wx.redirectTo({ url: '/pages/login/login' })
            reject(new Error('登录已过期，请重新登录'))
            return
          }
          let body
          try {
            body = JSON.parse(res.data)
          } catch (e) {
            reject(new Error('上传响应解析失败'))
            return
          }
          if (body.code === 0) resolve(body.data)
          else reject(new Error(body.message || '上传失败'))
        },
        fail(err) {
          reject(new Error(err.errMsg || '上传失败，请检查域名配置'))
        },
      })
    })
  },
  fenToYuan(fen) { return (fen / 100).toFixed(2) },
  formatTime(t) {
    if (!t) return '-'
    const d = new Date(t)
    return `${d.getMonth() + 1}/${d.getDate()} ${d.getHours()}:${String(d.getMinutes()).padStart(2, '0')}`
  },
  // 等待时长格式化：<1小时→X分钟；<1天→X小时X分钟；≥1天→X天X小时X分钟
  formatWait(min) {
    min = parseInt(min)
    if (isNaN(min) || min < 0) return '-'
    if (min < 60) return `${min}分钟`
    const d = Math.floor(min / 1440)
    const h = Math.floor((min % 1440) / 60)
    const m = min % 60
    if (d > 0) return `${d}天${h}小时${m}分钟`
    return `${h}小时${m}分钟`
  },
}
