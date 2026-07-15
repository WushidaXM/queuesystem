const api = require('../../utils/api')
const app = getApp()

Page({
  data: {
    orders: [],
    statusText: {
      queued: '排队中', noshow: '爽约', arrived: '已到达',
      loading: '装车中', completed: '已完成', cancelled: '已取消',
    },
  },

  onShow() {
    if (!app.globalData.token) {
      wx.redirectTo({ url: '/pages/login/login' })
      return
    }
    this.load()
  },

  async load() {
    try {
      const orders = await api.get('/mp/orders')
      const mapped = orders.map((o) => ({
        ...o,
        vehicle_image_url: api.assetUrl(o.vehicle_image),
        suggest_depart_text: api.formatTime(o.suggest_depart_at),
      }))
      this.setData({ orders: mapped })
    } catch (e) {
      wx.showToast({ title: e.message, icon: 'none' })
    }
  },

  goDetail(e) {
    wx.navigateTo({ url: `/pages/order/detail?id=${e.currentTarget.dataset.id}` })
  },
})
