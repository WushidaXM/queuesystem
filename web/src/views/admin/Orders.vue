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
    <div class="table-wrap">
      <el-table :data="list" stripe>
        <el-table-column label="订单号" width="180" fixed>
          <template #default="{ row }">
            <el-link type="primary" @click="goDetail(row)">{{ row.order_no }}</el-link>
          </template>
        </el-table-column>
        <el-table-column prop="driver_name" label="驾驶员" width="90" />
        <el-table-column prop="phone" label="联系电话" width="120" />
        <el-table-column prop="plate_no" label="车牌" width="110" />
        <el-table-column prop="brick_count" label="砖数" width="70" />
        <el-table-column label="状态" width="140">
          <template #default="{ row }">
            <template v-if="row.status !== 'completed' && row.status !== 'cancelled'">
              <el-select
                :model-value="row.status"
                size="small"
                style="width:110px"
                @change="(v) => changeStatus(row, v)"
              >
                <el-option label="排队中" value="queued" />
                <el-option label="爽约" value="noshow" />
                <el-option label="已到达" value="arrived" />
                <el-option label="装车中" value="loading" />
                <el-option label="已完成" value="completed" />
                <el-option label="已取消" value="cancelled" />
              </el-select>
            </template>
            <span v-else>{{ statusTextMap[row.status] || row.status }}</span>
          </template>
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
        <el-table-column label="派工" width="90">
          <template #default="{ row }">
            <el-button
              size="small"
              v-if="row.status !== 'completed' && row.status !== 'cancelled'"
              @click="openAssign(row)"
            >派工</el-button>
            <span v-else style="color:#9ca3af">—</span>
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
        <el-table-column label="取消订单" width="100" fixed="right">
          <template #default="{ row }">
            <el-button
              size="small"
              type="danger"
              v-if="row.status !== 'completed' && row.status !== 'cancelled'"
              @click="cancel(row)"
            >取消</el-button>
            <span v-else style="color:#9ca3af">—</span>
          </template>
        </el-table-column>
      </el-table>
    </div>
    <el-pagination class="pager" v-model:current-page="page" :page-size="size" :total="total" @current-change="load" />

    <el-dialog v-model="assignVisible" title="指派工人" width="600px">
      <div class="assign-panels">
        <div class="panel">
          <div class="panel-title">已选工人（{{ selectedList.length }}）</div>
          <div class="panel-list">
            <div v-for="w in selectedList" :key="w.id" class="worker-item" @click="removeWorker(w.id)">
              <span class="w-name">{{ w.name || '未命名' }}<span class="w-phone">{{ w.phone }}</span></span>
              <span class="op remove">移除</span>
            </div>
            <div v-if="!selectedList.length" class="panel-empty">暂未选择工人</div>
          </div>
        </div>
        <div class="panel">
          <div class="panel-title">待选工人（{{ candidateList.length }}）</div>
          <div class="panel-list">
            <div v-for="w in candidateList" :key="w.id" class="worker-item" @click="addWorker(w.id)">
              <span class="w-name">{{ w.name || '未命名' }}<span class="w-phone">{{ w.phone }}</span></span>
              <span class="op add">添加</span>
            </div>
            <div v-if="!candidateList.length" class="panel-empty">无可选工人</div>
          </div>
        </div>
      </div>
      <template #footer>
        <el-button @click="assignVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmAssign">确认</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import api, { formatTime } from '../../api'
import { statusTextMap, verifyAdminPassword } from '../../verify'

const router = useRouter()
const list = ref([])
const total = ref(0)
const page = ref(1)
const size = 20
const status = ref('unfinished')
const keyword = ref('')
const assignVisible = ref(false)
const currentOrder = ref(null)
const workers = ref([])
const selectedWorkers = ref([])
let timer = null

const selectedList = computed(() => workers.value.filter((w) => selectedWorkers.value.includes(w.id)))
const candidateList = computed(() => workers.value.filter((w) => !selectedWorkers.value.includes(w.id)))

function addWorker(id) {
  if (!selectedWorkers.value.includes(id)) selectedWorkers.value = [...selectedWorkers.value, id]
}

function removeWorker(id) {
  selectedWorkers.value = selectedWorkers.value.filter((x) => x !== id)
}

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

async function changeStatus(row, newStatus) {
  if (newStatus === row.status) return
  const label = statusTextMap[newStatus] || newStatus
  try {
    await ElMessageBox.confirm(`确定将订单状态改为「${label}」？`, '修改状态', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    })
    await verifyAdminPassword('修改订单状态需要验证管理员密码')
    await api.put(`/admin/orders/${row.id}`, { status: newStatus })
    ElMessage.success('状态已更新')
    load()
  } catch (e) {
    if (e !== 'cancel' && e?.message) ElMessage.error(e.message)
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
  await ElMessageBox.confirm('确定取消该订单？', '提示', { confirmButtonText: '确定', cancelButtonText: '取消' })
  if (row.status === 'loading') {
    await verifyAdminPassword('取消装车中订单需要验证管理员密码')
  }
  await api.post(`/admin/orders/${row.id}/cancel`, { reason: '管理员取消' })
  ElMessage.success('已取消')
  load()
}

onMounted(() => {
  load()
  timer = setInterval(load, 15000)
})
onUnmounted(() => clearInterval(timer))
</script>

<style scoped>
.assign-panels { display: flex; gap: 1rem; flex-wrap: wrap; }
.panel { flex: 1; min-width: 220px; border: 1px solid #e5e7eb; border-radius: 8px; overflow: hidden; }
.panel-title { padding: 0.5rem 0.75rem; background: #f9fafb; border-bottom: 1px solid #e5e7eb; font-size: 0.85rem; color: #4b5563; font-weight: 600; }
.panel-list { height: 300px; overflow-y: auto; }
.worker-item { display: flex; justify-content: space-between; align-items: center; padding: 0.55rem 0.75rem; border-bottom: 1px solid #f3f4f6; cursor: pointer; }
.worker-item:hover { background: #fff7ed; }
.w-name { font-size: 0.9rem; color: #1f2937; }
.w-phone { color: #9ca3af; font-size: 0.78rem; margin-left: 0.5rem; }
.op { font-size: 0.78rem; flex-shrink: 0; }
.op.add { color: #16a34a; }
.op.remove { color: #ef4444; }
.panel-empty { color: #9ca3af; text-align: center; padding: 2rem 0; font-size: 0.85rem; }
.toolbar { display: flex; justify-content: space-between; align-items: center; margin-bottom: 1rem; flex-wrap: wrap; gap: 0.5rem; }
.filters { display: flex; gap: 0.75rem; flex-wrap: wrap; }
.pager { margin-top: 1rem; justify-content: flex-end; }
.table-wrap { width: 100%; overflow-x: auto; -webkit-overflow-scrolling: touch; }
</style>
