<template>
  <div>
    <div class="toolbar">
      <h2>订单管理</h2>
      <div class="filters">
        <el-input
          v-model="keyword"
          placeholder="搜索：驾驶员/电话/订单号/车牌"
          clearable
          style="width:260px"
          @keyup.enter="search"
          @clear="search"
        >
          <template #append>
            <el-button @click="search">搜索</el-button>
          </template>
        </el-input>
        <el-select v-model="status" placeholder="状态筛选" @change="search" style="width:140px">
          <el-option label="全部" value="all" />
          <el-option label="未完成" value="unfinished" />
          <el-option label="排队中" value="queued" />
          <el-option label="爽约" value="noshow" />
          <el-option label="已到达" value="arrived" />
          <el-option label="装车中" value="loading" />
          <el-option label="已完成" value="completed" />
          <el-option label="已取消" value="cancelled" />
        </el-select>
      </div>
    </div>
    <el-table :data="list" stripe>
      <el-table-column label="订单号" width="180">
        <template #default="{ row }">
          <el-link type="primary" @click="goDetail(row)">{{ row.order_no }}</el-link>
        </template>
      </el-table-column>
      <el-table-column prop="driver_name" label="驾驶员" width="90" />
      <el-table-column prop="phone" label="联系电话" width="120" />
      <el-table-column prop="plate_no" label="车牌" width="110" />
      <el-table-column prop="brick_count" label="砖数" width="70" />
      <el-table-column label="状态" width="80">
        <template #default="{ row }">{{ statusTextMap[row.status] || row.status }}</template>
      </el-table-column>
      <el-table-column prop="queue_position" label="排位" width="60" />
      <el-table-column label="装车工人" width="130">
        <template #default="{ row }">
          <span v-if="row.workers && row.workers.length">
            {{ row.workers.map((w) => (w.worker && w.worker.name) || w.worker_user_id).join('、') }}
          </span>
          <span v-else style="color:#9ca3af">未派工</span>
        </template>
      </el-table-column>
      <el-table-column label="预计装车时间" width="120">
        <template #default="{ row }">{{ formatTime(row.est_loading_at) }}</template>
      </el-table-column>
      <el-table-column label="预计装车耗时" width="110">
        <template #default="{ row }">{{ row.est_loading_minutes }}分钟</template>
      </el-table-column>
      <el-table-column label="装车开始时间" width="120">
        <template #default="{ row }">{{ formatTime(row.loading_started_at) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="160">
        <template #default="{ row }">
          <el-button size="small" @click="openAssign(row)">派工</el-button>
          <el-button size="small" type="danger" v-if="row.status !== 'completed' && row.status !== 'cancelled'" @click="cancel(row)">取消</el-button>
        </template>
      </el-table-column>
    </el-table>
    <el-pagination class="pager" v-model:current-page="page" :page-size="size" :total="total" @current-change="load" />

    <el-dialog v-model="assignVisible" title="指派工人" width="400px">
      <el-select v-model="selectedWorkers" multiple placeholder="选择工人" style="width:100%">
        <el-option v-for="w in workers" :key="w.id" :label="`${w.name}（${w.phone}）`" :value="w.id" />
      </el-select>
      <template #footer>
        <el-button @click="assignVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmAssign">确认</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import api, { formatTime } from '../../api'
import { statusTextMap } from '../../verify'

const router = useRouter()
const list = ref([])
const total = ref(0)
const page = ref(1)
const size = 20
const status = ref('unfinished') // 默认加载未完成订单
const keyword = ref('')
const assignVisible = ref(false)
const currentOrder = ref(null)
const workers = ref([])
const selectedWorkers = ref([])
let timer = null

// 数据到达后直接替换，不显示加载动画
async function load() {
  const data = await api.get('/admin/orders', {
    params: { page: page.value, size, status: status.value, keyword: keyword.value },
  })
  list.value = data.list
  total.value = data.total
}

function search() {
  page.value = 1
  load()
}

function goDetail(row) {
  router.push(`/admin/orders/${row.id}`)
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
  await ElMessageBox.confirm('确定取消该订单？', '提示', { confirmButtonText: '确定', cancelButtonText: '取消' })
  await api.post(`/admin/orders/${row.id}/cancel`, { reason: '管理员取消' })
  ElMessage.success('已取消')
  load()
}

onMounted(() => {
  load()
  // 定期自动刷新（有新订单/状态变化时保持页面最新）
  timer = setInterval(load, 15000)
})
onUnmounted(() => clearInterval(timer))
</script>

<style scoped>
.toolbar { display: flex; justify-content: space-between; align-items: center; margin-bottom: 1rem; flex-wrap: wrap; gap: 0.5rem; }
.filters { display: flex; gap: 0.75rem; }
.pager { margin-top: 1rem; justify-content: flex-end; }
</style>
