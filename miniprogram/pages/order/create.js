const api = require('../../utils/api')
const app = getApp()

Page({
  data: {
    multiple: 1000,
    unitPrice: 50,
    depositFactor: 10,
    requireBrick: false,
    brickCount: 1000,
    travelMinutes: 15,
    plateNo: '',
    driverName: '',
    vehicleImage: '',
    vehicleImageUrl: '',
    depositYuan: '0.00',
    brickYuan: '0.00',
    totalYuan: '0.00',
    submitting: false,
  },

  onLoad() {
    this.loadConfig()
  },

  onShow() {
    if (!app.globalData.token) {
      wx.redirectTo({ url: '/pages/login/login' })
    }
  },

  async loadConfig() {
    try {
      const cfg = await api.get('/mp/config/public')
      this.setData({
        multiple: parseInt(cfg.brick_qty_multiple) || 1000,
        unitPrice: parseInt(cfg.brick_unit_price) || 50,
        depositFactor: parseInt(cfg.deposit_factor) || 10,
        requireBrick: cfg.require_brick_payment,
        travelMinutes: parseInt(cfg.default_travel_minutes) || 15,
        brickCount: parseInt(cfg.brick_qty_multiple) || 1000,
      })
      this.calcCost()
    } catch (e) {
      wx.showToast({ title: e.message, icon: 'none' })
    }
  },

  calcCost() {
    const { brickCount, depositFactor, unitPrice, requireBrick } = this.data
    const deposit = brickCount * depositFactor
    const brick = requireBrick ? brickCount * unitPrice : 0
    this.setData({
      depositYuan: api.fenToYuan(deposit),
      brickYuan: api.fenToYuan(brick),
      totalYuan: api.fenToYuan(deposit + brick),
    })
  },

  onBrick(e) {
    this.setData({ brickCount: parseInt(e.detail.value) || 0 })
    this.calcCost()
  },
  onTravel(e) { this.setData({ travelMinutes: parseInt(e.detail.value) || 15 }) },
  onPlate(e) { this.setData({ plateNo: e.detail.value }) },
  onName(e) { this.setData({ driverName: e.detail.value }) },

  chooseImage() {
    wx.chooseMedia({
      count: 1,
      mediaType: ['image'],
      sourceType: ['album', 'camera'],
      success: async (res) => {
        const path = res.tempFiles[0].tempFilePath
        wx.showLoading({ title: '上传中' })
        try {
          const data = await api.upload(path)
          this.setData({
            vehicleImage: data.path,
            vehicleImageUrl: api.assetUrl(data.url),
          })
        } catch (e) {
          wx.showToast({ title: e.message, icon: 'none' })
        } finally {
          wx.hideLoading()
        }
      },
    })
  },

  async submit() {
    const { brickCount, travelMinutes, plateNo, driverName, vehicleImage, multiple, submitting } = this.data
    if (submitting) return
    if (!plateNo) return wx.showToast({ title: '请填写车牌', icon: 'none' })
    if (!vehicleImage) return wx.showToast({ title: '请上传车辆照片', icon: 'none' })
    if (brickCount % multiple !== 0) return wx.showToast({ title: `数量须为${multiple}倍数`, icon: 'none' })

    this.setData({ submitting: true })
    try {
      const order = await api.post('/mp/orders', {
        brick_count: brickCount,
        travel_minutes: travelMinutes,
        plate_no: plateNo,
        driver_name: driverName,
        vehicle_image: vehicleImage,
      })
      wx.showToast({ title: '下单成功' })
      wx.redirectTo({ url: `/pages/order/detail?id=${order.id}` })
    } catch (e) {
      wx.showToast({ title: e.message, icon: 'none' })
    } finally {
      this.setData({ submitting: false })
    }
  },
})
