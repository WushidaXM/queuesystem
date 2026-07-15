const config = require('./config.js')

App({
  globalData: {
    apiBase: config.apiBase,
    devMode: config.devMode,
    token: '',
    user: null,
  },
  onLaunch() {
    const token = wx.getStorageSync('token')
    if (token) this.globalData.token = token
  },
})
