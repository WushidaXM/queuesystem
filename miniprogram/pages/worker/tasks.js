const api = require('../../utils/api')
const app = getApp()

const STATUS_TEXT = {
  queued: '排队中', noshow: '爽约', arrived: '已到达',
  loading: '装车中', completed: '已完成', cancelled: '已取消',
}

Page({
  data: { tasks: [] },

  onShow() {
    if (!app.globalData.token) {
      wx.redirectTo({ url: '/pages/login/login' })
      return
    }
    this.load()
  },

  async load() {
    try {
      const tasks = await api.get('/mp/worker/tasks')
      const mapped = (tasks || []).map((item) => ({
        ...item,
        vehicle_image_url: api.assetUrl(item.vehicle_image),
        status_text: STATUS_TEXT[item.status] || item.status,
        arrived_text: api.formatTime(item.arrived_at),
        loading_started_text: api.formatTime(item.loading_started_at),
      }))
      this.setData({ tasks: mapped })
    } catch (e) {
      wx.showToast({ title: e.message, icon: 'none' })
    }
  },

  async startLoading(e) {
    const id = e.currentTarget.dataset.id
    const res = await wx.showModal({ title: '确认开始装车？' })
    if (!res.confirm) return
    try {
      await api.post(`/mp/orders/${id}/start-loading`)
      wx.showToast({ title: '已开始装车' })
      this.load()
    } catch (err) {
      wx.showToast({ title: err.message, icon: 'none' })
    }
  },

  async complete(e) {
    const id = e.currentTarget.dataset.id
    const res = await wx.showModal({ title: '确认装车已结束？' })
    if (!res.confirm) return
    try {
      await api.post(`/mp/orders/${id}/complete`)
      wx.showToast({ title: '装车完成' })
      this.load()
    } catch (err) {
      wx.showToast({ title: err.message, icon: 'none' })
    }
  },
})
