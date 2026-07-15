const api = require('../../utils/api')
const app = getApp()

Page({
  data: {
    orders: [],
    isWorker: false,
    statusText: {
      queued: '排队中', noshow: '爽约', arrived: '已到达',
      loading: '装车中', completed: '已完成', cancelled: '已取消',
    },
  },

  onShow() {
    if (typeof this.getTabBar === 'function' && this.getTabBar()) {
      this.getTabBar().setData({ selected: 1 })
    }
    if (!app.globalData.token) {
      wx.redirectTo({ url: '/pages/login/login' })
      return
    }
    this.load()
  },

  async load() {
    try {
      let user = app.globalData.user
      if (!user) {
        user = await api.get('/mp/me')
        app.globalData.user = user
      }
      const isWorker = user.role === 'worker'
      // 工人：显示被派到的所有订单（含历史）；驾驶员：自己的所有订单
      const orders = isWorker
        ? await api.get('/mp/worker/tasks', { scope: 'all' })
        : await api.get('/mp/orders')
      const mapped = (orders || []).map((o) => ({
        ...o,
        vehicle_image_url: api.assetUrl(o.vehicle_image),
        suggest_depart_text: api.formatTime(o.suggest_depart_at),
        est_loading_text: api.formatTime(o.est_loading_at),
        loading_started_text: api.formatTime(o.loading_started_at),
        completed_text: api.formatTime(o.completed_at),
        wait_text: api.formatWait(o.est_wait_minutes),
        in_queue: o.status === 'queued' || o.status === 'noshow',
      }))
      this.setData({ orders: mapped, isWorker })
    } catch (e) {
      wx.showToast({ title: e.message, icon: 'none' })
    }
  },

  goDetail(e) {
    wx.navigateTo({ url: `/pages/order/detail?id=${e.currentTarget.dataset.id}` })
  },
})
