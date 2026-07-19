<template>
  <div>
    <h2 style="margin-bottom:1rem">订单概览</h2>
    <el-row :gutter="16">
      <el-col :xs="12" :sm="8" :md="6" v-for="item in cards" :key="item.label">
        <div class="stat-card">
          <div class="stat-value">{{ item.value }}</div>
          <div class="stat-label">{{ item.label }}</div>
        </div>
      </el-col>
    </el-row>

    <div class="range-bar">
      <h3>统计查询</h3>
      <el-radio-group v-model="mode" @change="onModeChange">
        <el-radio-button value="7d">近7日</el-radio-button>
        <el-radio-button value="day">按天</el-radio-button>
        <el-radio-button value="month">按月</el-radio-button>
        <el-radio-button value="year">按年</el-radio-button>
        <el-radio-button value="range">自定义区间</el-radio-button>
      </el-radio-group>
      <el-date-picker v-if="mode === 'day'" v-model="pickDay" type="date" placeholder="选择日期" @change="loadStats" />
      <el-date-picker v-if="mode === 'month'" v-model="pickMonth" type="month" placeholder="选择月份" @change="loadStats" />
      <el-date-picker v-if="mode === 'year'" v-model="pickYear" type="year" placeholder="选择年份" @change="loadStats" />
      <el-date-picker
        v-if="mode === 'range'"
        v-model="pickRange"
        type="daterange"
        range-separator="至"
        start-placeholder="开始日期"
        end-placeholder="结束日期"
        @change="loadStats"
      />
    </div>

    <div class="table-wrap">
      <el-table :data="tableData" stripe>
        <el-table-column prop="date" label="日期" />
        <el-table-column prop="orders" label="下单数" />
        <el-table-column prop="completed" label="完成数" />
        <el-table-column prop="noshow" label="爽约数" />
        <el-table-column label="砖款营收（元）">
          <template #default="{ row }">{{ fenToYuan(row.revenue) }}</template>
        </el-table-column>
      </el-table>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import api, { fenToYuan } from '../../api'

const stats = ref({})
const daily = ref([])
const totalRow = ref(null)
const mode = ref('7d')
const pickDay = ref(new Date())
const pickMonth = ref(new Date())
const pickYear = ref(new Date())
const pickRange = ref(null)
let timer = null

const cards = computed(() => [
  { label: '总订单', value: stats.value.total_orders ?? 0 },
  { label: '排队中', value: stats.value.queued_count ?? 0 },
  { label: '已到达', value: stats.value.arrived_count ?? 0 },
  { label: '装车中', value: stats.value.loading_count ?? 0 },
  { label: '今日完成', value: stats.value.completed_today ?? 0 },
  { label: '爽约中', value: stats.value.noshow_count ?? 0 },
  { label: '砖款总营收（元）', value: fenToYuan(stats.value.total_revenue ?? 0) },
  { label: '爽约扣款（元）', value: fenToYuan(stats.value.total_noshow_deduct ?? 0) },
])

const tableData = computed(() => {
  const rows = [...daily.value]
  if (totalRow.value) rows.push(totalRow.value)
  return rows
})

function fmtDate(d) {
  const dt = new Date(d)
  const m = String(dt.getMonth() + 1).padStart(2, '0')
  const day = String(dt.getDate()).padStart(2, '0')
  return `${dt.getFullYear()}-${m}-${day}`
}

function currentRange() {
  if (mode.value === 'day' && pickDay.value) {
    const d = fmtDate(pickDay.value)
    return { start: d, end: d }
  }
  if (mode.value === 'month' && pickMonth.value) {
    const dt = new Date(pickMonth.value)
    const start = new Date(dt.getFullYear(), dt.getMonth(), 1)
    const end = new Date(dt.getFullYear(), dt.getMonth() + 1, 0)
    return { start: fmtDate(start), end: fmtDate(end) }
  }
  if (mode.value === 'year' && pickYear.value) {
    const dt = new Date(pickYear.value)
    return { start: `${dt.getFullYear()}-01-01`, end: `${dt.getFullYear()}-12-31` }
  }
  if (mode.value === 'range' && pickRange.value && pickRange.value.length === 2) {
    return { start: fmtDate(pickRange.value[0]), end: fmtDate(pickRange.value[1]) }
  }
  const end = new Date()
  const start = new Date(Date.now() - 6 * 24 * 3600 * 1000)
  return { start: fmtDate(start), end: fmtDate(end) }
}

function onModeChange() {
  loadStats()
}

async function loadStats() {
  const { start, end } = currentRange()
  const data = await api.get('/admin/stats/range', { params: { start, end } })
  daily.value = data.list || []
  totalRow.value = data.total || null
}

async function loadDashboard() {
  stats.value = await api.get('/admin/stats/dashboard')
}

onMounted(() => {
  loadDashboard()
  loadStats()
  timer = setInterval(() => {
    loadDashboard()
    loadStats()
  }, 30000)
})

onUnmounted(() => clearInterval(timer))
</script>

<style scoped>
.stat-card { background: #ffffff; border: 1px solid #e5e7eb; border-radius: 8px; padding: 1.25rem; margin-bottom: 1rem; }
.stat-value { font-size: 1.75rem; font-weight: 700; color: #e85d04; }
.stat-label { color: #6b7280; font-size: 0.875rem; margin-top: 0.25rem; }
.range-bar { display: flex; align-items: center; gap: 1rem; margin: 1.5rem 0 1rem; flex-wrap: wrap; }
.table-wrap { width: 100%; overflow-x: auto; -webkit-overflow-scrolling: touch; }
</style>
