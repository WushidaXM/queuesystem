const api = require('../../utils/api')
const app = getApp()

Page({
  data: {
    ledgers: [],
    typeText: {
      recharge_admin: '后台充值',
      recharge_wx: '微信充值',
      order_payment: '下单扣款',
      noshow_deduct: '爽约扣款',
      deposit_refund: '保证金退回',
      brick_refund: '砖款退回',
      admin_adjust: '后台调整',
      withdraw_wx: '提现到零钱',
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
      const data = await api.get('/mp/wallet/ledgers', { page: 1, size: 50 })
      const list = (data.list || []).map((item) => ({
        ...item,
        amount_text: (item.amount >= 0 ? '+' : '-') + api.fenToYuan(Math.abs(item.amount)),
        balance_text: api.fenToYuan(item.balance_after),
        time_text: api.formatTime(item.created_at),
      }))
      this.setData({ ledgers: list })
    } catch (e) {
      wx.showToast({ title: e.message, icon: 'none' })
    }
  },
})
