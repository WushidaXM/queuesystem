const api = require('../../utils/api')
const app = getApp()

Page({
  data: { phone: '', name: '', saving: false },

  onLoad() {
    const user = app.globalData.user
    if (user) {
      this.setData({ phone: user.phone || '', name: user.name || '' })
    }
  },

  onPhone(e) { this.setData({ phone: e.detail.value }) },
  onName(e) { this.setData({ name: e.detail.value }) },

  async save() {
    const { phone, name } = this.data
    if (!/^1\d{10}$/.test(phone)) {
      wx.showToast({ title: '请输入正确的11位手机号', icon: 'none' })
      return
    }
    this.setData({ saving: true })
    try {
      const user = await api.post('/mp/bind-phone', { phone, name: name.trim() })
      app.globalData.user = user
      wx.showToast({ title: '保存成功' })
      setTimeout(() => wx.navigateBack(), 800)
    } catch (e) {
      wx.showToast({ title: e.message, icon: 'none' })
    } finally {
      this.setData({ saving: false })
    }
  },
})
