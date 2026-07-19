<template>
  <div>
    <div class="toolbar">
      <el-button @click="router.back()">返回</el-button>
      <h2>订单资金详情</h2>
    </div>

    <el-card v-if="order" class="block" shadow="never">
      <template #header>
        <div class="card-head">
          <span>订单信息 · {{ order.order_no }}</span>
          <el-tag>{{ statusTextMap[order.status] || order.status }}</el-tag>
        </div>
      </template>
      <el-descriptions :column="2" border>
        <el-descriptions-item label="订单ID">{{ order.id }}</el-descriptions-item>
        <el-descriptions-item label="订单号">{{ order.order_no }}</el-descriptions-item>
        <el-descriptions-item label="驾驶员">{{ order.driver_name }}</el-descriptions-item>
        <el-descriptions-item label="手机号">{{ order.phone }}</el-descriptions-item>
        <el-descriptions-item label="车牌">{{ order.plate_no }}</el-descriptions-item>
        <el-descriptions-item label="砖数">{{ order.brick_count }}</el-descriptions-item>
        <el-descriptions-item label="保证金（元）">{{ fenToYuan(order.deposit_amount) }}</el-descriptions-item>
        <el-descriptions-item label="砖款（元）">{{ fenToYuan(order.brick_amount) }}</el-descriptions-item>
        <el-descriptions-item label="下单时间">{{ formatTime(order.created_at) }}</el-descriptions-item>
        <el-descriptions-item label="到达时间">{{ formatTime(order.arrived_at) }}</el-descriptions-item>
        <el-descriptions-item label="开始装车">{{ formatTime(order.loading_started_at) }}</el-descriptions-item>
        <el-descriptions-item label="完成时间">{{ formatTime(order.completed_at) }}</el-descriptions-item>
      </el-descriptions>
      <div class="user-line" v-if="user">
        关联账户：用户钱包（ID {{ user.id }} · {{ user.name || '未命名' }} · {{ user.phone || '无手机号' }}）
      </div>
    </el-card>

    <el-card class="block" shadow="never">
      <template #header>资金流转明细（共 {{ ledgers.length }} 笔）</template>
      <div class="table-wrap">
        <el-table :data="ledgers" stripe>
          <el-table-column prop="id" label="流水ID" width="80" />
          <el-table-column label="时间" width="160">
            <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
          </el-table-column>
          <el-table-column label="类型" width="120">
            <template #default="{ row }">{{ ledgerTypeTextMap[row.type] || row.type }}</template>
          </el-table-column>
          <el-table-column label="金额(元)" width="110">
            <template #default="{ row }">
              <span :style="{ color: row.amount >= 0 ? '#22c55e' : '#ef4444' }">{{ fenToYuan(row.amount) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="变动后余额" width="120">
            <template #default="{ row }">{{ fenToYuan(row.balance_after) }}</template>
          </el-table-column>
          <el-table-column label="资金流向" min-width="280">
            <template #default="{ row }">{{ row.direction_text }}</template>
          </el-table-column>
          <el-table-column prop="from_account" label="出账账户" min-width="180" />
          <el-table-column prop="to_account" label="入账账户" min-width="180" />
          <el-table-column prop="remark" label="备注" min-width="140" />
        </el-table>
      </div>
      <el-empty v-if="!ledgers.length" description="该订单暂无资金流水" />
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import api, { fenToYuan, formatTime } from '../../api'
import { statusTextMap, ledgerTypeTextMap } from '../../verify'

const route = useRoute()
const router = useRouter()
const order = ref(null)
const user = ref(null)
const ledgers = ref([])

async function load() {
  try {
    const data = await api.get(`/admin/orders/${route.params.id}/fund-flow`)
    order.value = data.order
    user.value = data.user
    ledgers.value = data.ledgers || []
  } catch (e) {
    ElMessage.error(e.message || '加载失败')
  }
}

onMounted(load)
</script>

<style scoped>
.toolbar { display: flex; align-items: center; gap: 1rem; margin-bottom: 1rem; }
.toolbar h2 { margin: 0; }
.block { margin-bottom: 1rem; }
.card-head { display: flex; justify-content: space-between; align-items: center; }
.user-line { margin-top: 1rem; color: #6b7280; font-size: 0.9rem; }
.table-wrap { width: 100%; overflow-x: auto; -webkit-overflow-scrolling: touch; }
</style>
