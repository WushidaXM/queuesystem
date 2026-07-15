const api = require('../../utils/api')
const app = getApp()

Page({
  data: {
    user: null,
    loggedIn: false,
    balanceYuan: '0.00',
  },

  onShow() {
    if (typeof this.getTabBar === 'function' && this.getTabBar()) {
      this.getTabBar().setData({ selected: 2 })
    }
    this.load()
  },

  async load() {
    if (!app.globalData.token) {
      this.setData({ user: null, loggedIn: false })
      return
    }
    try {
      const user = await api.get('/mp/me')
      app.globalData.user = user
      this.setData({ user, loggedIn: true })
      const wallet = await api.get('/mp/wallet')
      this.setData({ balanceYuan: api.fenToYuan(wallet.balance) })
    } catch (e) {
      this.setData({ user: null, loggedIn: false })
    }
  },

  goLogin() { wx.redirectTo({ url: '/pages/login/login' }) },
  goProfile() {
    if (!this.data.loggedIn) return this.goLogin()
    wx.navigateTo({ url: '/pages/profile/profile' })
  },
  goWallet() {
    if (!this.data.loggedIn) return this.goLogin()
    wx.navigateTo({ url: '/pages/wallet/wallet' })
  },
  goLedgers() {
    if (!this.data.loggedIn) return this.goLogin()
    wx.navigateTo({ url: '/pages/ledgers/ledgers' })
  },
  goWorker() { wx.navigateTo({ url: '/pages/worker/tasks' }) },

  async logout() {
    const res = await wx.showModal({ title: '确认退出登录？' })
    if (!res.confirm) return
    app.globalData.token = ''
    app.globalData.user = null
    wx.removeStorageSync('token')
    this.setData({ user: null, loggedIn: false })
  },
})
