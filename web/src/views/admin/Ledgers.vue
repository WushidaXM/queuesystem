<template>
  <div>
    <h2 style="margin-bottom:1rem">资金流水</h2>
    <el-table :data="list" stripe>
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="user_id" label="用户ID" width="90" />
      <el-table-column label="类型">
        <template #default="{ row }">{{ ledgerTypeTextMap[row.type] || row.type }}</template>
      </el-table-column>
      <el-table-column label="金额(元)">
        <template #default="{ row }">
          <span :style="{ color: row.amount >= 0 ? '#22c55e' : '#ef4444' }">{{ fenToYuan(row.amount) }}</span>
        </template>
      </el-table-column>
      <el-table-column label="余额(元)">
        <template #default="{ row }">{{ fenToYuan(row.balance_after) }}</template>
      </el-table-column>
      <el-table-column prop="remark" label="备注" />
      <el-table-column label="时间">
        <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
      </el-table-column>
    </el-table>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import api, { fenToYuan, formatTime } from '../../api'
import { ledgerTypeTextMap } from '../../verify'

const list = ref([])
let timer = null

async function load() {
  const data = await api.get('/admin/wallet/ledgers', { params: { page: 1, size: 100 } })
  list.value = data.list
}

onMounted(() => {
  load()
  timer = setInterval(load, 30000)
})
onUnmounted(() => clearInterval(timer))
</script>
