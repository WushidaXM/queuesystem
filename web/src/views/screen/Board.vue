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
            <div class="card-top">
              <span class="seq">#{{ o.queue_position }}</span>
              <span class="status">{{ statusText(o.status) }}</span>
            </div>
            <img v-if="o.vehicle_image" :src="imgUrl(o.vehicle_image)" class="vehicle-img" alt="" />
            <div class="plate">{{ o.plate_no }}</div>
            <div class="name">{{ o.driver_name }}</div>
            <div class="meta">砖 {{ o.brick_count }} · 预计 {{ o.est_wait_minutes }} 分钟</div>
          </article>
          <div v-if="!queued.length" class="empty">暂无排队订单</div>
        </div>
      </section>
      <section class="column loading-col">
        <h2>装车中 <span class="count">{{ loading.length }}</span></h2>
        <div class="cards">
          <article v-for="o in loading" :key="o.id" class="order-card active">
            <div class="card-top">
              <span class="seq">#{{ o.queue_seq }}</span>
              <span class="status loading">装车中</span>
            </div>
            <img v-if="o.vehicle_image" :src="imgUrl(o.vehicle_image)" class="vehicle-img" alt="" />
            <div class="plate">{{ o.plate_no }}</div>
            <div class="name">{{ o.driver_name }}</div>
            <div class="meta">砖 {{ o.brick_count }}</div>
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

function imgUrl(path) {
  if (!path) return ''
  if (path.startsWith('http')) return path
  return path.startsWith('/') ? path : `/uploads/${path}`
}

function statusText(s) {
  const map = { queued: '排队中', noshow: '爽约等待' }
  return map[s] || s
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
.cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 1rem;
}
.order-card {
  background: #ffffff;
  border: 1px solid #e5e7eb;
  border-radius: 10px;
  padding: 1rem;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.06);
  animation: fadeIn 0.4s ease;
}
.order-card.active { border-color: #e85d04; box-shadow: 0 0 16px rgba(232, 93, 4, 0.18); }
.card-top { display: flex; justify-content: space-between; margin-bottom: 0.5rem; }
.seq { font-weight: 700; color: #e85d04; font-size: 1.25rem; }
.status { font-size: 0.75rem; color: #6b7280; }
.status.loading { color: #16a34a; }
.vehicle-img { width: 100%; height: 100px; object-fit: cover; border-radius: 6px; margin: 0.5rem 0; background: #f3f4f6; }
.plate { font-size: 1.25rem; font-weight: 700; color: #111827; }
.name { color: #4b5563; margin: 0.25rem 0; }
.meta { font-size: 0.8rem; color: #6b7280; }
.empty { color: #9ca3af; padding: 2rem; text-align: center; grid-column: 1 / -1; }
@keyframes fadeIn { from { opacity: 0; transform: translateY(8px); } to { opacity: 1; transform: none; } }
</style>
