<template>
  <div>
    <h2 style="margin-bottom:1rem">仪表盘</h2>
    <el-row :gutter="16">
      <el-col :span="6" v-for="item in cards" :key="item.label">
        <div class="stat-card">
          <div class="stat-value">{{ item.value }}</div>
          <div class="stat-label">{{ item.label }}</div>
        </div>
      </el-col>
    </el-row>
    <h3 style="margin:1.5rem 0 1rem">近7日统计</h3>
    <el-table :data="daily" stripe>
      <el-table-column prop="date" label="日期" />
      <el-table-column prop="orders" label="下单数" />
      <el-table-column prop="completed" label="完成数" />
      <el-table-column prop="noshow" label="爽约数" />
      <el-table-column label="营收(元)">
        <template #default="{ row }">{{ fenToYuan(row.revenue) }}</template>
      </el-table-column>
    </el-table>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import api, { fenToYuan } from '../../api'

const stats = ref({})
const daily = ref([])

const cards = computed(() => [
  { label: '总订单', value: stats.value.total_orders ?? 0 },
  { label: '排队中', value: stats.value.queued_count ?? 0 },
  { label: '装车中', value: stats.value.loading_count ?? 0 },
  { label: '今日完成', value: stats.value.completed_today ?? 0 },
  { label: '爽约中', value: stats.value.noshow_count ?? 0 },
  { label: '总营收(元)', value: fenToYuan(stats.value.total_revenue ?? 0) },
  { label: '爽约扣款(元)', value: fenToYuan(stats.value.total_noshow_deduct ?? 0) },
])

onMounted(async () => {
  stats.value = await api.get('/admin/stats/dashboard')
  daily.value = await api.get('/admin/stats/daily?days=7')
})
</script>

<style scoped>
.stat-card { background: #1a2332; border: 1px solid #2d3a4f; border-radius: 8px; padding: 1.25rem; margin-bottom: 1rem; }
.stat-value { font-size: 1.75rem; font-weight: 700; color: #f48c06; }
.stat-label { color: #94a3b8; font-size: 0.875rem; margin-top: 0.25rem; }
</style>
