const api = require('../../utils/api')
const app = getApp()

const LAST_FORM_KEY = 'last_order_form'

Page({
  data: {
    multiple: 1000,
    unitPrice: 50,
    depositFactor: 10,
    requireBrick: false,
    brickCount: '',
    travelMinutes: '',
    plateRegion: '',
    plateNumber: '',
    driverName: '',
    vehicleImage: '',
    vehicleImageUrl: '',
    depositYuan: '0.00',
    brickYuan: '0.00',
    totalYuan: '0.00',
    submitting: false,
    errors: {},
  },

  onLoad() {
    this.loadConfig()
    this.restoreLastForm()
  },

  onShow() {
    if (!app.globalData.token) {
      wx.redirectTo({ url: '/pages/login/login' })
    }
  },

  restoreLastForm() {
    const last = wx.getStorageSync(LAST_FORM_KEY)
    if (!last) return
    this.setData({
      brickCount: last.brickCount || '',
      travelMinutes: last.travelMinutes || '',
      plateRegion: last.plateRegion || '',
      plateNumber: last.plateNumber || '',
      driverName: last.driverName || '',
      vehicleImage: last.vehicleImage || '',
      vehicleImageUrl: last.vehicleImage ? api.assetUrl(last.vehicleImage) : '',
    })
    this.calcCost()
  },

  async loadConfig() {
    try {
      const cfg = await api.get('/mp/config/public')
      this.setData({
        multiple: parseInt(cfg.brick_qty_multiple) || 1000,
        unitPrice: parseInt(cfg.brick_unit_price) || 50,
        depositFactor: parseInt(cfg.deposit_factor) || 10,
        requireBrick: cfg.require_brick_payment,
      })
      this.calcCost()
    } catch (e) {
      wx.showToast({ title: e.message, icon: 'none' })
    }
  },

  calcCost() {
    const count = parseInt(this.data.brickCount) || 0
    const { depositFactor, unitPrice, requireBrick } = this.data
    const deposit = count * depositFactor
    const brick = requireBrick ? count * unitPrice : 0
    this.setData({
      depositYuan: api.fenToYuan(deposit),
      brickYuan: api.fenToYuan(brick),
      totalYuan: api.fenToYuan(deposit + brick),
    })
  },

  clearError(key) {
    if (this.data.errors[key]) {
      this.setData({ [`errors.${key}`]: '' })
    }
  },

  onBrick(e) {
    this.setData({ brickCount: e.detail.value })
    this.clearError('brickCount')
    this.calcCost()
  },
  onTravel(e) {
    this.setData({ travelMinutes: e.detail.value })
    this.clearError('travel')
  },
  onPlateRegion(e) {
    this.setData({ plateRegion: e.detail.value.toUpperCase() })
    this.clearError('plate')
  },
  onPlateNumber(e) {
    this.setData({ plateNumber: e.detail.value.toUpperCase() })
    this.clearError('plate')
  },
  onName(e) {
    this.setData({ driverName: e.detail.value })
    this.clearError('name')
  },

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
          this.clearError('image')
        } catch (e) {
          wx.showToast({ title: e.message, icon: 'none' })
        } finally {
          wx.hideLoading()
        }
      },
    })
  },

  // 仅在确认下单时统一校验，不合格字段红框+小字提示
  validate() {
    const errors = {}
    const { brickCount, travelMinutes, plateRegion, plateNumber, driverName, vehicleImage, multiple } = this.data

    const count = parseInt(brickCount)
    if (!brickCount || isNaN(count) || count <= 0) {
      errors.brickCount = '请填写砖块数量'
    } else if (count % multiple !== 0) {
      errors.brickCount = `数量须为 ${multiple} 的倍数`
    }

    const travel = parseInt(travelMinutes)
    if (!travelMinutes || isNaN(travel) || travel <= 0) {
      errors.travel = '请填写大于0的行程时间（分钟）'
    }

    if (!/^[\u4e00-\u9fa5][A-Z]$/.test(plateRegion)) {
      errors.plate = '前段应为省份简称+字母，如：云A'
    } else if (!/^[A-Z0-9]{5,6}$/.test(plateNumber)) {
      errors.plate = '后段应为5~6位字母或数字，如：98K66'
    }

    if (!driverName.trim()) {
      errors.name = '请填写驾驶员姓名'
    }

    if (!vehicleImage) {
      errors.image = '请上传车辆正面照片（要求车牌清晰可见）'
    }

    this.setData({ errors })
    return Object.keys(errors).length === 0
  },

  async submit() {
    if (this.data.submitting) return
    if (!this.validate()) {
      wx.showToast({ title: '请检查标红的填写项', icon: 'none' })
      return
    }
    const { brickCount, travelMinutes, plateRegion, plateNumber, driverName, vehicleImage } = this.data
    const plateNo = `${plateRegion} ${plateNumber}`

    this.setData({ submitting: true })
    try {
      const order = await api.post('/mp/orders', {
        brick_count: parseInt(brickCount),
        travel_minutes: parseInt(travelMinutes),
        plate_no: plateNo,
        driver_name: driverName.trim(),
        vehicle_image: vehicleImage,
      })
      // 记忆本次填写内容，下次下单自动填充
      wx.setStorageSync(LAST_FORM_KEY, {
        brickCount, travelMinutes, plateRegion, plateNumber,
        driverName: driverName.trim(), vehicleImage,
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
