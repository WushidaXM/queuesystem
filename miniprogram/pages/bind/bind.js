const api = require('../../utils/api')

Page({
  data: { phone: '', name: '' },
  onPhone(e) { this.setData({ phone: e.detail.value }) },
  onName(e) { this.setData({ name: e.detail.value }) },
  async submit() {
    try {
      await api.post('/mp/bind-phone', { phone: this.data.phone, name: this.data.name })
      wx.showToast({ title: '绑定成功' })
      wx.navigateBack()
    } catch (e) {
      wx.showToast({ title: e.message, icon: 'none' })
    }
  },
})
