const api = require('../../utils/api')
const app = getApp()

const STATUS_TEXT = {
  queued: '排队中', noshow: '爽约', arrived: '已到达',
  loading: '装车中', completed: '已完成', cancelled: '已取消',
}

Page({
  data: {
    user: null,
    isWorker: false,
    myOrders: [],     // 驾驶员：所有未完成订单
    workerTasks: [],  // 工人：被派到的活动订单
    queued: [],
    loading: [],
  },

  onShow() {
    if (typeof this.getTabBar === 'function' && this.getTabBar()) {
      this.getTabBar().setData({ selected: 0 })
    }
    if (!app.globalData.token) {
      wx.redirectTo({ url: '/pages/login/login' })
      return
    }
    this.load()
  },

  fmtOrder(o) {
    const workers = (o.workers || [])
      .map((w) => (w.worker && w.worker.name) || '')
      .filter(Boolean)
    return {
      ...o,
      status_text: STATUS_TEXT[o.status] || o.status,
      vehicle_image_url: api.assetUrl(o.vehicle_image),
      wait_text: api.formatWait(o.est_wait_minutes),
      est_loading_text: api.formatTime(o.est_loading_at),
      loading_started_text: api.formatTime(o.loading_started_at),
      arrived_text: api.formatTime(o.arrived_at),
      workers_text: workers.length ? workers.join('、') : '',
    }
  },

  async load() {
    try {
      const user = await api.get('/mp/me')
      app.globalData.user = user
      const isWorker = user.role === 'worker'
      this.setData({ user, isWorker })
      if (!user.phone) {
        wx.navigateTo({ url: '/pages/bind/bind' })
      }

      if (isWorker) {
        // 工人：只显示被派到的活动订单卡片
        const tasks = await api.get('/mp/worker/tasks')
        this.setData({ workerTasks: (tasks || []).map((o) => this.fmtOrder(o)), queued: [], loading: [], myOrders: [] })
        return
      }

      // 驾驶员：未完成订单卡片 + 排队队列
      const [orders, queue] = await Promise.all([
        api.get('/mp/orders'),
        api.get('/mp/queue'),
      ])
      const unfinished = (orders || [])
        .filter((o) => o.status !== 'completed' && o.status !== 'cancelled')
        .map((o) => this.fmtOrder(o))
      const fmtQ = (o) => ({
        ...o,
        wait_text: api.formatWait(o.est_wait_minutes),
        est_loading_text: api.formatTime(o.est_loading_at),
        loading_started_text: api.formatTime(o.loading_started_at),
      })
      this.setData({
        myOrders: unfinished,
        queued: (queue.queued || []).slice(0, 10).map(fmtQ),
        loading: (queue.loading || []).map(fmtQ),
        workerTasks: [],
      })
    } catch (e) {
      wx.showToast({ title: e.message, icon: 'none' })
    }
  },

  // 驾驶员：已到达砖厂
  async arrive(e) {
    const id = e.currentTarget.dataset.id
    const res = await wx.showModal({ title: '确认已到达砖厂？' })
    if (!res.confirm) return
    try {
      await api.post(`/mp/orders/${id}/arrive`)
      wx.showToast({ title: '已确认到达' })
      this.load()
    } catch (err) {
      wx.showToast({ title: err.message, icon: 'none' })
    }
  },

  // 工人：开始装车
  async startLoading(e) {
    const id = e.currentTarget.dataset.id
    const res = await wx.showModal({ title: '确认开始装车？' })
    if (!res.confirm) return
    try {
      await api.post(`/mp/orders/${id}/start-loading`)
      wx.showToast({ title: '已开始装车' })
      this.load()
    } catch (err) {
      wx.showToast({ title: err.message, icon: 'none' })
    }
  },

  // 驾驶员确认装车完成 / 工人装车结束
  async completeLoading(e) {
    const id = e.currentTarget.dataset.id
    const res = await wx.showModal({ title: '确认装车已完成？' })
    if (!res.confirm) return
    try {
      await api.post(`/mp/orders/${id}/complete`)
      wx.showToast({ title: '装车完成' })
      this.load()
    } catch (err) {
      wx.showToast({ title: err.message, icon: 'none' })
    }
  },

  goDetail(e) {
    const id = e.currentTarget.dataset.id
    wx.navigateTo({ url: `/pages/order/detail?id=${id}` })
  },

  refresh() { this.load() },
  goCreate() { wx.navigateTo({ url: '/pages/order/create' }) },
})
