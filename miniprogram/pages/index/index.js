const api = require('../../utils/api')
const app = getApp()

Page({
  data: {
    user: null,
    balanceYuan: '0.00',
    queued: [],
    loading: [],
    mineLoading: [],
    statusText: {
      queued: '排队中', noshow: '爽约', arrived: '已到达',
      loading: '装车中', completed: '已完成', cancelled: '已取消',
    },
  },

  onShow() {
    if (typeof this.getTabBar === 'function' && this.getTabBar()) {
      this.getTabBar().setData({ selected: 0 })
    }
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
      const fmt = (o) => ({
        ...o,
        wait_text: api.formatWait(o.est_wait_minutes),
        est_loading_text: api.formatTime(o.est_loading_at),
      })
      const mineLoading = (queue.mine_loading || []).map((o) => ({
        ...o,
        vehicle_image_url: api.assetUrl(o.vehicle_image),
        est_loading_text: api.formatTime(o.est_loading_at),
      }))
      this.setData({
        queued: (queue.queued || []).slice(0, 10).map(fmt),
        loading: (queue.loading || []).map(fmt),
        mineLoading,
      })
    } catch (e) {
      wx.showToast({ title: e.message, icon: 'none' })
    }
  },

  async completeLoading(e) {
    const id = e.currentTarget.dataset.id
    const res = await wx.showModal({ title: '确认装车已完成？' })
    if (!res.confirm) return
    try {
      await api.post(`/mp/orders/${id}/complete`)
      wx.showToast({ title: '装车完成' })
      this.load()
    } catch (err) {
      wx.showToast({ title: err.message, icon: 'none' })
    }
  },

  refresh() { this.load() },
  goCreate() { wx.navigateTo({ url: '/pages/order/create' }) },
  goWorker() { wx.navigateTo({ url: '/pages/worker/tasks' }) },
})
