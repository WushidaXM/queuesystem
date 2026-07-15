const api = require('../../utils/api')
const app = getApp()

Page({
  data: {
    order: null,
    imgUrl: '',
    canArrive: false,
    canComplete: false,
    canCancel: false,
    statusText: {
      queued: '排队中', noshow: '爽约', arrived: '已到达',
      loading: '装车中', completed: '已完成', cancelled: '已取消',
    },
  },

  onLoad(opts) {
    this.orderId = opts.id
    this.load()
  },

  async load() {
    try {
      const order = await api.get(`/mp/orders/${this.orderId}`)
      const imgUrl = api.assetUrl(order.vehicle_image)
      this.setData({
        order,
        imgUrl,
        canArrive: order.status === 'queued' || order.status === 'noshow',
        canComplete: order.status === 'loading',
        canCancel: order.status === 'queued',
      })
    } catch (e) {
      wx.showToast({ title: e.message, icon: 'none' })
    }
  },

  async arrive() {
    try {
      await api.post(`/mp/orders/${this.orderId}/arrive`)
      wx.showToast({ title: '已确认到达' })
      this.load()
    } catch (e) {
      wx.showToast({ title: e.message, icon: 'none' })
    }
  },

  async complete() {
    try {
      await api.post(`/mp/orders/${this.orderId}/complete`)
      wx.showToast({ title: '装车完成' })
      this.load()
    } catch (e) {
      wx.showToast({ title: e.message, icon: 'none' })
    }
  },

  async cancel() {
    const res = await wx.showModal({ title: '确认取消订单？' })
    if (!res.confirm) return
    try {
      await api.post(`/mp/orders/${this.orderId}/cancel`)
      wx.showToast({ title: '已取消' })
      this.load()
    } catch (e) {
      wx.showToast({ title: e.message, icon: 'none' })
    }
  },

  fenToYuan(fen) { return api.fenToYuan(fen) },
  formatTime(t) { return api.formatTime(t) },
})
