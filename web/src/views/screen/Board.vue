<template>
  <div class="screen-board">
    <header class="screen-header">
      <h1>砖厂排队公示</h1>
      <div class="time">{{ now }}</div>
    </header>
    <div class="columns">
      <section class="column">
        <h2>排队中 <span class="count">{{ queued.length }}</span></h2>
        <div class="cards">
          <article v-for="o in queued" :key="o.id" class="order-card">
            <img
              v-if="o.vehicle_image"
              :src="imgUrl(o.vehicle_image)"
              class="vehicle-img"
              alt="车辆照片"
              referrerpolicy="no-referrer"
              @error="onImgError"
            />
            <div v-else class="vehicle-img vehicle-placeholder">暂无照片</div>
            <div class="card-info">
              <div class="card-top">
                <span class="seq">#{{ o.queue_position }}</span>
                <span class="status" :class="{ arrived: o.status === 'arrived' }">{{ statusText(o.status) }}</span>
              </div>
              <div class="plate">{{ o.plate_no }}</div>
              <div class="name">{{ o.driver_name }}</div>
              <div class="meta">装砖数量 {{ o.brick_count }}</div>
              <div class="meta" v-if="o.status === 'arrived'">已到达等待装车</div>
              <div class="meta" v-else>预计等待 {{ o.est_wait_minutes }} 分钟</div>
            </div>
          </article>
          <div v-if="!queued.length" class="empty">暂无排队订单</div>
        </div>
      </section>
      <section class="column loading-col">
        <h2>装车中 <span class="count">{{ loading.length }}</span></h2>
        <div class="cards">
          <article v-for="o in loading" :key="o.id" class="order-card active">
            <img
              v-if="o.vehicle_image"
              :src="imgUrl(o.vehicle_image)"
              class="vehicle-img"
              alt="车辆照片"
              referrerpolicy="no-referrer"
              @error="onImgError"
            />
            <div v-else class="vehicle-img vehicle-placeholder">暂无照片</div>
            <div class="card-info">
              <div class="card-top">
                <span class="seq">#0</span>
                <span class="status loading">装车中</span>
              </div>
              <div class="plate">{{ o.plate_no }}</div>
              <div class="name">{{ o.driver_name }}</div>
              <div class="meta">装砖数量 {{ o.brick_count }}</div>
              <div class="meta">{{ formatHM(o.loading_started_at) }} 开始装车</div>
            </div>
          </article>
          <div v-if="!loading.length" class="empty">暂无装车订单</div>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import api, { formatTime } from '../../api'

const queued = ref([])
const loading = ref([])
const now = ref('')
let ws = null
let clockTimer = null

/** 车辆图片完整 URL：开发态本机常无 uploads，回退到线上域名 */
function imgUrl(path) {
  if (!path) return ''
  if (/^https?:\/\//i.test(path)) return path
  const rel = path.startsWith('/uploads/')
    ? path
    : path.startsWith('/')
      ? path
      : `/uploads/${String(path).replace(/^\/+/, '').replace(/\\/g, '/')}`
  if (import.meta.env.DEV) {
    return `https://xingmengai.top${rel}`
  }
  return `${window.location.origin}${rel}`
}

function onImgError(e) {
  const img = e?.target
  if (!img || img.dataset.fallback === '1') return
  const src = img.getAttribute('src') || ''
  // 本机失败时再试一次线上；线上失败则换成占位
  if (!src.includes('xingmengai.top')) {
    img.dataset.fallback = '1'
    const path = src.replace(/^https?:\/\/[^/]+/, '')
    img.src = `https://xingmengai.top${path.startsWith('/') ? path : '/' + path}`
    return
  }
  img.style.display = 'none'
  const ph = document.createElement('div')
  ph.className = 'vehicle-img vehicle-placeholder'
  ph.textContent = '图片加载失败'
  img.parentNode?.insertBefore(ph, img)
}

function statusText(s) {
  const map = { queued: '排队中', noshow: '爽约等待', arrived: '已到达' }
  return map[s] || s
}

// 只显示几点几分（不含月份、日期）
function formatHM(t) {
  if (!t) return '--:--'
  const d = new Date(t)
  return `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
}

async function fetchQueue() {
  const data = await api.get('/screen/queue')
  queued.value = data.queued || []
  loading.value = data.loading || []
}

function connectWS() {
  const token = localStorage.getItem('screen_token')
  const proto = location.protocol === 'https:' ? 'wss' : 'ws'
  ws = new WebSocket(`${proto}://${location.host}/api/screen/ws?token=${token}`)
  ws.onmessage = (e) => {
    const msg = JSON.parse(e.data)
    if (msg.type === 'queue_update') {
      queued.value = msg.queued || []
      loading.value = msg.loading || []
    }
  }
  ws.onclose = () => setTimeout(connectWS, 3000)
}

onMounted(() => {
  fetchQueue()
  connectWS()
  clockTimer = setInterval(() => { now.value = formatTime(new Date()) }, 1000)
})

onUnmounted(() => {
  ws?.close()
  clearInterval(clockTimer)
})
</script>

<style scoped>
/* 白天风格：浅色背景 + 深色文字 */
.screen-board {
  min-height: 100vh;
  background: linear-gradient(160deg, #fdfaf5 0%, #f5f6f8 50%, #fef3e8 100%);
  padding: 1.5rem 2rem;
  color: #1f2937;
}
.screen-header {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  margin-bottom: 1.5rem;
  border-bottom: 2px solid #e85d04;
  padding-bottom: 0.75rem;
}
.screen-header h1 {
  font-size: 2.5rem;
  font-weight: 900;
  letter-spacing: 0.05em;
  color: #e85d04;
}
.time { font-size: 1.25rem; color: #6b7280; }
.columns { display: grid; grid-template-columns: 1fr 1fr; gap: 2rem; }
.column h2 {
  font-size: 1.5rem;
  margin-bottom: 1rem;
  display: flex;
  align-items: center;
  gap: 0.5rem;
  color: #1f2937;
}
.count {
  background: #e85d04;
  color: #fff;
  font-size: 1rem;
  padding: 0.15rem 0.6rem;
  border-radius: 4px;
}
/* 排队中/装车中各自固定两列，卡片更大 */
.cards {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 1.25rem;
}
/* 左图右信息布局 */
.order-card {
  background: #ffffff;
  border: 1px solid #e5e7eb;
  border-radius: 10px;
  padding: 0.75rem;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.06);
  animation: fadeIn 0.4s ease;
  display: flex;
  gap: 1rem;
  align-items: flex-start;
  padding: 1rem;
}
.order-card.active { border-color: #e85d04; box-shadow: 0 0 16px rgba(232, 93, 4, 0.18); }
.card-info { flex: 1; min-width: 0; }
.card-top { display: flex; justify-content: space-between; margin-bottom: 0.5rem; }
.seq { font-weight: 700; color: #e85d04; font-size: 1.25rem; }
.status { font-size: 0.75rem; color: #6b7280; }
.status.loading { color: #16a34a; }
.status.arrived { color: #2563eb; }
/* 3:4 竖版比例展示车辆照片（左侧） */
.vehicle-img { width: 130px; aspect-ratio: 3 / 4; object-fit: cover; border-radius: 8px; flex-shrink: 0; background: #f3f4f6; display: block; }
.vehicle-placeholder {
  display: flex;
  align-items: center;
  justify-content: center;
  text-align: center;
  font-size: 0.75rem;
  color: #9ca3af;
  padding: 0.5rem;
  box-sizing: border-box;
}
.plate { font-size: 1.5rem; font-weight: 700; color: #111827; }
.name { color: #4b5563; margin: 0.35rem 0; font-size: 1.1rem; }
.meta { font-size: 1rem; color: #6b7280; margin-top: 0.25rem; }
.empty { color: #9ca3af; padding: 2rem; text-align: center; grid-column: 1 / -1; }
@keyframes fadeIn { from { opacity: 0; transform: translateY(8px); } to { opacity: 1; transform: none; } }
</style>
