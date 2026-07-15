const api = require('../../utils/api')
const app = getApp()

Page({
  data: { user: null, balanceYuan: '0.00', queued: [], loading: [] },

  onShow() {
    if (!app.globalData.token) {
      wx.redirectTo({ url: '/pages/login/login' })
      return
    }
    this.load()
  },

  async load() {
    try {
      const user = await api.get('/mp/me')
      app.globalData.user = user
      const wallet = await api.get('/mp/wallet')
      this.setData({
        user,
        balanceYuan: api.fenToYuan(wallet.balance),
      })
      if (!user.phone) {
        wx.navigateTo({ url: '/pages/bind/bind' })
      }
      const queue = await api.get('/mp/queue')
      this.setData({
        queued: (queue.queued || []).slice(0, 8),
        loading: (queue.loading || []).slice(0, 8),
      })
    } catch (e) {
      wx.showToast({ title: e.message, icon: 'none' })
    }
  },

  refresh() { this.load() },
  goCreate() { wx.navigateTo({ url: '/pages/order/create' }) },
  goWorker() { wx.navigateTo({ url: '/pages/worker/tasks' }) },
})
