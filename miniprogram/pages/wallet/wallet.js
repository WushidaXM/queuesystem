const api = require('../../utils/api')
const app = getApp()

Page({
  data: {
    balanceYuan: '0.00',
    amount: '',
    loading: false,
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
      const wallet = await api.get('/mp/wallet')
      this.setData({ balanceYuan: api.fenToYuan(wallet.balance) })
    } catch (e) {
      wx.showToast({ title: e.message, icon: 'none' })
    }
  },

  onAmount(e) { this.setData({ amount: e.detail.value }) },

  getAmountFen() {
    const yuan = parseFloat(this.data.amount)
    if (!yuan || yuan <= 0) {
      wx.showToast({ title: '请输入有效金额', icon: 'none' })
      return 0
    }
    return Math.round(yuan * 100)
  },

  async recharge() {
    const amount = this.getAmountFen()
    if (!amount) return
    this.setData({ loading: true })
    try {
      const data = await api.post('/mp/wallet/recharge', { amount })
      if (data.pay_params && data.pay_params.mock) {
        await api.post('/mp/wallet/recharge/confirm', { order_no: data.recharge_order.order_no })
        wx.showToast({ title: '充值成功' })
        this.setData({ amount: '' })
        this.load()
      }
    } catch (e) {
      wx.showToast({ title: e.message, icon: 'none' })
    } finally {
      this.setData({ loading: false })
    }
  },

  async withdraw() {
    const amount = this.getAmountFen()
    if (!amount) return
    const res = await wx.showModal({ title: `确认提现 ¥${this.data.amount} 到微信零钱？` })
    if (!res.confirm) return
    this.setData({ loading: true })
    try {
      await api.post('/mp/wallet/withdraw', { amount })
      wx.showToast({ title: '提现成功' })
      this.setData({ amount: '' })
      this.load()
    } catch (e) {
      wx.showToast({ title: e.message, icon: 'none' })
    } finally {
      this.setData({ loading: false })
    }
  },
})
