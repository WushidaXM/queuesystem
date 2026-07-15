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
      const inQueue = order.status === 'queued' || order.status === 'noshow'
      this.setData({
        order: {
          ...order,
          deposit_yuan: api.fenToYuan(order.deposit_amount),
          wait_text: api.formatWait(order.est_wait_minutes),
          est_loading_text: api.formatTime(order.est_loading_at),
          suggest_depart_text: api.formatTime(order.suggest_depart_at),
          arrived_text: api.formatTime(order.arrived_at),
          loading_started_text: api.formatTime(order.loading_started_at),
          completed_text: api.formatTime(order.completed_at),
          in_queue: inQueue,
        },
        imgUrl,
        canArrive: inQueue,
        canComplete: order.status === 'loading',
        // 装车中/已完成订单不可自行取消（装车中仅后台可取消）
        canCancel: inQueue || order.status === 'arrived',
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
