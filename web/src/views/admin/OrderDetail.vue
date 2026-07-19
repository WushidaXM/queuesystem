<template>
  <div v-if="order">
    <div class="toolbar">
      <h2>
        <el-button text @click="$router.back()">‹ 返回</el-button>
        订单详情 {{ order.order_no }}
        <el-tag :type="statusTagType" style="margin-left:0.5rem">{{ statusTextMap[order.status] || order.status }}</el-tag>
      </h2>
      <el-button v-if="editable && !editing" type="primary" @click="startEdit">修改订单</el-button>
    </div>

    <el-row :gutter="16">
      <el-col :span="8">
        <div class="panel">
          <h3>车辆照片</h3>
          <el-image
            v-if="order.vehicle_image"
            :src="imageUrl"
            fit="contain"
            class="vehicle-img"
            :preview-src-list="[imageUrl]"
          />
          <div v-else class="no-img">无照片</div>
        </div>
      </el-col>
      <el-col :span="16">
        <div class="panel">
          <h3>订单信息</h3>
          <el-descriptions :column="2" border>
            <el-descriptions-item label="订单号">{{ order.order_no }}</el-descriptions-item>
            <el-descriptions-item label="状态">{{ statusTextMap[order.status] || order.status }}</el-descriptions-item>
            <el-descriptions-item label="驾驶员">
              <el-input v-if="editing" v-model="form.driver_name" size="small" />
              <span v-else>{{ order.driver_name }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="联系电话">
              <el-input v-if="editing" v-model="form.phone" size="small" />
              <span v-else>{{ order.phone }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="车牌号">
              <el-input v-if="editing" v-model="form.plate_no" size="small" />
              <span v-else>{{ order.plate_no }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="砖数">
              <el-input-number v-if="editing" v-model="form.brick_count" :min="1" size="small" />
              <span v-else>{{ order.brick_count }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="行程时间（分钟）">
              <el-input-number v-if="editing" v-model="form.travel_minutes" :min="0" size="small" />
              <span v-else>{{ order.travel_minutes }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="当前排位">{{ order.queue_position > 0 ? `第${order.queue_position}名` : '—' }}</el-descriptions-item>
            <el-descriptions-item label="保证金（元）">{{ fenToYuan(order.deposit_amount) }}</el-descriptions-item>
            <el-descriptions-item label="砖款（元）">{{ fenToYuan(order.brick_amount) }}</el-descriptions-item>
            <el-descriptions-item label="剩余保证金（元）">{{ fenToYuan(order.deposit_remaining) }}</el-descriptions-item>
            <el-descriptions-item label="累计爽约（分钟）">{{ order.noshow_minutes }}</el-descriptions-item>
            <el-descriptions-item label="装车工人" :span="2">
              <span v-if="order.workers && order.workers.length">
                {{ order.workers.map((w) => (w.worker && w.worker.name) || w.worker_user_id).join('、') }}
              </span>
              <span v-else style="color:#9ca3af">未派工</span>
            </el-descriptions-item>
          </el-descriptions>
        </div>

        <div class="panel">
          <h3>时间线</h3>
          <el-descriptions :column="2" border>
            <el-descriptions-item label="下单时间">{{ formatTime(order.created_at) }}</el-descriptions-item>
            <el-descriptions-item label="预计装车时间">{{ formatTime(order.est_loading_at) }}</el-descriptions-item>
            <el-descriptions-item label="预计装车耗时">{{ order.est_loading_minutes }}分钟</el-descriptions-item>
            <el-descriptions-item label="建议出发时间">{{ formatTime(order.suggest_depart_at) }}</el-descriptions-item>
            <el-descriptions-item label="到达时间">{{ formatTime(order.arrived_at) }}</el-descriptions-item>
            <el-descriptions-item label="装车开始时间">{{ formatTime(order.loading_started_at) }}</el-descriptions-item>
            <el-descriptions-item label="装车完成时间">{{ formatTime(order.completed_at) }}</el-descriptions-item>
          </el-descriptions>
        </div>

        <div v-if="editing" class="edit-actions">
          <el-button @click="cancelEdit">取消</el-button>
          <el-button type="primary" @click="save">保存修改</el-button>
        </div>
        <el-alert
          v-if="!editable"
          type="info"
          :closable="false"
          title="该订单已完成/已取消，信息只读，不允许修改"
          style="margin-top:1rem"
        />
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import api, { fenToYuan, formatTime } from '../../api'
import { statusTextMap, verifyAdminPassword } from '../../verify'

const route = useRoute()
const order = ref(null)
const editing = ref(false)
const form = ref({})

const editable = computed(() =>
  order.value && order.value.status !== 'completed' && order.value.status !== 'cancelled'
)
const imageUrl = computed(() => {
  const img = order.value?.vehicle_image
  if (!img) return ''
  if (/^https?:\/\//i.test(img)) return img
  const rel = img.startsWith('/uploads/')
    ? img
    : img.startsWith('/')
      ? img
      : `/uploads/${String(img).replace(/^\/+/, '').replace(/\\/g, '/')}`
  if (import.meta.env.DEV) return `https://xingmengai.top${rel}`
  return `${window.location.origin}${rel}`
})
const statusTagType = computed(() => {
  const map = { queued: 'warning', noshow: 'danger', arrived: 'primary', loading: 'success', completed: 'success', cancelled: 'info' }
  return map[order.value?.status] || 'info'
})

async function load() {
  order.value = await api.get(`/admin/orders/${route.params.id}`)
}

async function startEdit() {
  // 未完成订单需管理员密码验证后才可修改
  try {
    await verifyAdminPassword('修改订单需要验证管理员密码')
  } catch {
    return
  }
  form.value = {
    driver_name: order.value.driver_name,
    phone: order.value.phone,
    plate_no: order.value.plate_no,
    brick_count: order.value.brick_count,
    travel_minutes: order.value.travel_minutes,
  }
  editing.value = true
}

function cancelEdit() {
  editing.value = false
}

async function save() {
  try {
    await api.put(`/admin/orders/${order.value.id}`, form.value)
    ElMessage.success('已保存')
    editing.value = false
    load()
  } catch (e) {
    ElMessage.error(e.message)
  }
}

onMounted(load)
</script>

<style scoped>
.toolbar { display: flex; justify-content: space-between; align-items: center; margin-bottom: 1rem; }
.toolbar h2 { display: flex; align-items: center; }
.panel { background: #ffffff; border: 1px solid #e5e7eb; border-radius: 8px; padding: 1rem; margin-bottom: 1rem; }
.panel h3 { margin-bottom: 0.75rem; }
.vehicle-img { width: 100%; height: 420px; background: #f3f4f6; border-radius: 6px; }
.no-img { color: #9ca3af; text-align: center; padding: 4rem 0; }
.edit-actions { display: flex; justify-content: flex-end; gap: 0.5rem; margin-top: 0.5rem; }
</style>
