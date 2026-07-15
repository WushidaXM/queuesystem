<template>
  <div>
    <div class="toolbar">
      <h2>订单管理</h2>
      <el-select v-model="status" placeholder="状态筛选" clearable @change="load" style="width:140px">
        <el-option label="排队中" value="queued" />
        <el-option label="爽约" value="noshow" />
        <el-option label="已到达" value="arrived" />
        <el-option label="装车中" value="loading" />
        <el-option label="已完成" value="completed" />
        <el-option label="已取消" value="cancelled" />
      </el-select>
    </div>
    <el-table :data="list" stripe v-loading="loading">
      <el-table-column prop="order_no" label="订单号" width="180" />
      <el-table-column prop="driver_name" label="驾驶员" />
      <el-table-column prop="plate_no" label="车牌" />
      <el-table-column prop="brick_count" label="砖数" />
      <el-table-column prop="status" label="状态" />
      <el-table-column prop="queue_position" label="排位" />
      <el-table-column label="建议出发">
        <template #default="{ row }">{{ formatTime(row.suggest_depart_at) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="200">
        <template #default="{ row }">
          <el-button size="small" @click="openAssign(row)">派工</el-button>
          <el-button size="small" type="danger" v-if="row.status !== 'completed' && row.status !== 'cancelled'" @click="cancel(row)">取消</el-button>
        </template>
      </el-table-column>
    </el-table>
    <el-pagination class="pager" v-model:current-page="page" :page-size="size" :total="total" @current-change="load" />

    <el-dialog v-model="assignVisible" title="指派工人" width="400px">
      <el-select v-model="selectedWorkers" multiple placeholder="选择工人" style="width:100%">
        <el-option v-for="w in workers" :key="w.id" :label="`${w.name} (${w.phone})`" :value="w.id" />
      </el-select>
      <template #footer>
        <el-button @click="assignVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmAssign">确认</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api, { formatTime } from '../../api'

const list = ref([])
const total = ref(0)
const page = ref(1)
const size = 20
const status = ref('')
const loading = ref(false)
const assignVisible = ref(false)
const currentOrder = ref(null)
const workers = ref([])
const selectedWorkers = ref([])

async function load() {
  loading.value = true
  try {
    const data = await api.get('/admin/orders', { params: { page: page.value, size, status: status.value } })
    list.value = data.list
    total.value = data.total
  } finally {
    loading.value = false
  }
}

async function openAssign(row) {
  currentOrder.value = row
  const data = await api.get('/admin/users', { params: { role: 'worker', page: 1, size: 100 } })
  workers.value = data.list
  selectedWorkers.value = (row.workers || []).map((w) => w.worker_user_id)
  assignVisible.value = true
}

async function confirmAssign() {
  await api.post(`/admin/orders/${currentOrder.value.id}/assign`, { worker_ids: selectedWorkers.value })
  ElMessage.success('派工成功')
  assignVisible.value = false
  load()
}

async function cancel(row) {
  await ElMessageBox.confirm('确定取消该订单？', '提示')
  await api.post(`/admin/orders/${row.id}/cancel`, { reason: '管理员取消' })
  ElMessage.success('已取消')
  load()
}

onMounted(load)
</script>

<style scoped>
.toolbar { display: flex; justify-content: space-between; align-items: center; margin-bottom: 1rem; }
.pager { margin-top: 1rem; justify-content: flex-end; }
</style>
