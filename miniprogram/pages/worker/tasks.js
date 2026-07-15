const api = require('../../utils/api')
const app = getApp()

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
      }))
      this.setData({ tasks: mapped })
    } catch (e) {
      wx.showToast({ title: e.message, icon: 'none' })
    }
  },

  async complete(e) {
    const id = e.currentTarget.dataset.id
    try {
      await api.post(`/mp/orders/${id}/complete`)
      wx.showToast({ title: '装车完成' })
      this.load()
    } catch (err) {
      wx.showToast({ title: err.message, icon: 'none' })
    }
  },
})
