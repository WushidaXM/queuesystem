<template>
  <div>
    <h2 style="margin-bottom:1rem">资金流水</h2>
    <div class="table-wrap">
      <el-table :data="list" stripe>
        <el-table-column prop="id" label="流水ID" width="80" />
        <el-table-column prop="user_id" label="用户ID" width="90" />
        <el-table-column label="关联订单" width="100">
          <template #default="{ row }">
            <el-link v-if="row.order_id" type="primary" @click="goFundFlow(row.order_id)">{{ row.order_id }}</el-link>
            <span v-else style="color:#9ca3af">—</span>
          </template>
        </el-table-column>
        <el-table-column label="类型" min-width="110">
          <template #default="{ row }">{{ ledgerTypeTextMap[row.type] || row.type }}</template>
        </el-table-column>
        <el-table-column label="金额(元)" width="110">
          <template #default="{ row }">
            <span :style="{ color: row.amount >= 0 ? '#22c55e' : '#ef4444' }">{{ fenToYuan(row.amount) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="余额(元)" width="110">
          <template #default="{ row }">{{ fenToYuan(row.balance_after) }}</template>
        </el-table-column>
        <el-table-column prop="remark" label="备注" min-width="140" />
        <el-table-column label="时间" width="160">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
      </el-table>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import api, { fenToYuan, formatTime } from '../../api'
import { ledgerTypeTextMap } from '../../verify'

const router = useRouter()
const list = ref([])
let timer = null

async function load() {
  const data = await api.get('/admin/wallet/ledgers', { params: { page: 1, size: 100 } })
  list.value = data.list
}

function goFundFlow(orderId) {
  router.push(`/admin/ledgers/order/${orderId}`)
}

onMounted(() => {
  load()
  timer = setInterval(load, 30000)
})
onUnmounted(() => clearInterval(timer))
</script>

<style scoped>
.table-wrap { width: 100%; overflow-x: auto; -webkit-overflow-scrolling: touch; }
</style>
