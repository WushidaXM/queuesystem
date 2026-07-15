const api = require('../../utils/api')
const app = getApp()

Page({
  data: {
    balanceYuan: '0.00',
    amount: '',
    loading: false,
    ledgers: [],
    typeText: {
      recharge_admin: '后台充值',
      recharge_wx: '微信充值',
      order_payment: '下单扣款',
      noshow_deduct: '爽约扣款',
      deposit_refund: '保证金退回',
      admin_adjust: '后台调整',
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
    const wallet = await api.get('/mp/wallet')
    const data = await api.get('/mp/wallet/ledgers', { page: 1, size: 20 })
    this.setData({
      balanceYuan: api.fenToYuan(wallet.balance),
      ledgers: data.list || [],
    })
  },

  onAmount(e) { this.setData({ amount: e.detail.value }) },

  async recharge() {
    const yuan = parseFloat(this.data.amount)
    if (!yuan || yuan <= 0) return wx.showToast({ title: '请输入有效金额', icon: 'none' })
    this.setData({ loading: true })
    try {
      const amount = Math.round(yuan * 100)
      const data = await api.post('/mp/wallet/recharge', { amount })
      if (data.pay_params && data.pay_params.mock) {
        await api.post('/mp/wallet/recharge/confirm', { order_no: data.recharge_order.order_no })
        wx.showToast({ title: '充值成功' })
        this.load()
      }
    } catch (e) {
      wx.showToast({ title: e.message, icon: 'none' })
    } finally {
      this.setData({ loading: false })
    }
  },

  fenToYuan(fen) { return api.fenToYuan(fen) },
  formatTime(t) { return api.formatTime(t) },
})
