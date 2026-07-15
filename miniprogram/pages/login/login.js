const api = require('../../utils/api')
const app = getApp()

Page({
  data: { devMode: false },

  onLoad() {
    this.setData({ devMode: app.globalData.devMode })
    if (app.globalData.token) {
      wx.switchTab({ url: '/pages/index/index' })
    }
  },

  async doLogin(code) {
    const data = await api.post('/mp/login', { code })
    app.globalData.token = data.token
    app.globalData.user = data.user
    wx.setStorageSync('token', data.token)
    wx.switchTab({ url: '/pages/index/index' })
  },

  wxLogin() {
    if (app.globalData.devMode) {
      wx.showModal({
        title: '开发模式提示',
        content: '本地开发请使用下方「开发模式登录」按钮。正式环境需在后端配置 WX_APP_SECRET。',
        showCancel: false,
      })
      return
    }
    wx.login({
      success: async (res) => {
        if (!res.code) {
          wx.showToast({ title: '获取登录凭证失败', icon: 'none' })
          return
        }
        try {
          await this.doLogin(res.code)
        } catch (e) {
          wx.showToast({ title: e.message, icon: 'none' })
        }
      },
      fail: () => wx.showToast({ title: '微信登录失败', icon: 'none' }),
    })
  },

  devLogin() {
    this.doLogin('dev_test').catch((e) => wx.showToast({ title: e.message, icon: 'none' }))
  },

  devWorkerLogin() {
    this.doLogin('dev_worker').catch((e) => wx.showToast({ title: e.message, icon: 'none' }))
  },
})
