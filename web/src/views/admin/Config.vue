<template>
  <div>
    <h2 style="margin-bottom:1rem">系统配置</h2>
    <el-form label-width="220px" v-loading="loading">
      <el-form-item v-for="item in fields" :key="item.key" :label="item.label">
        <el-switch v-if="item.type === 'bool'" v-model="form[item.key]" />
        <el-input v-else v-model="form[item.key]" style="max-width:320px" />
        <span class="hint">{{ item.hint }}</span>
      </el-form-item>

      <el-form-item label="工人休息时间段">
        <div class="rest-list">
          <div class="rest-row" v-for="(p, i) in restPeriods" :key="i">
            <el-time-picker v-model="p.start" format="HH:mm" value-format="HH:mm" placeholder="开始" style="width:130px" />
            <span>至</span>
            <el-time-picker v-model="p.end" format="HH:mm" value-format="HH:mm" placeholder="结束" style="width:130px" />
            <span class="hint" v-if="p.start && p.end && p.start > p.end">（跨天：至次日 {{ p.end }}）</span>
            <el-button size="small" type="danger" @click="restPeriods.splice(i, 1)">删除</el-button>
          </div>
          <el-button size="small" @click="restPeriods.push({ start: '12:00', end: '13:00' })">添加休息时间段</el-button>
          <div class="hint">可精确到分钟；支持跨天时间段（如 22:00 至次日 06:00）。休息时间内无法装车，预计等待时间会自动顺延</div>
        </div>
      </el-form-item>

      <el-form-item>
        <el-button type="primary" @click="save">保存配置</el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import api from '../../api'
import { verifyAdminPassword } from '../../verify'

const loading = ref(false)
const form = ref({})
const restPeriods = ref([])

const fields = [
  { key: 'brick_qty_multiple', label: '砖块数量倍数', hint: '下单数量须为该值的倍数' },
  { key: 'brick_unit_price', label: '砖块单价（分）', hint: '单位：分' },
  { key: 'deposit_factor', label: '保证金因子', hint: '保证金 = 砖数 × 因子（分）' },
  { key: 'noshow_deduct_per_minute', label: '爽约扣款（分/分钟）', hint: '订单完成或取消时按累计爽约时长统一扣款' },
  { key: 'noshow_cancel_after_x', label: '爽约取消阈值', hint: '爽约期间完成X单仍未到则自动取消' },
  { key: 'workers_per_order', label: '每单工人数', hint: '' },
  { key: 'default_travel_minutes', label: '默认行程（分钟）', hint: '' },
  { key: 'require_brick_payment', label: '下单需付砖款', type: 'bool', hint: '' },
  { key: 'screen_passcode', label: '大屏口令', hint: '公示大屏登录口令' },
  { key: 'grace_minutes', label: '到厂宽限（分钟）', hint: '轮到后多久未到算爽约' },
  { key: 'secs_per_100_bricks', label: '100片砖装车平均耗时（秒）', hint: '每天根据最近7天完成订单自动计算；无数据时可手动设置，默认100秒' },
]

onMounted(async () => {
  loading.value = true
  try {
    const data = await api.get('/admin/config')
    form.value = { ...data }
    form.value.require_brick_payment = data.require_brick_payment === 'true'
    try {
      restPeriods.value = JSON.parse(data.rest_periods || '[]')
    } catch (e) {
      restPeriods.value = []
    }
  } finally {
    loading.value = false
  }
})

async function save() {
  // 每次保存配置都需要验证管理员密码
  await verifyAdminPassword('保存系统配置需要验证管理员密码')
  for (const p of restPeriods.value) {
    if (!p.start || !p.end || p.start === p.end) {
      ElMessage.error('休息时间段填写有误：开始与结束时间不能为空或相同（开始晚于结束表示跨天）')
      return
    }
  }
  const payload = { ...form.value }
  payload.require_brick_payment = payload.require_brick_payment ? 'true' : 'false'
  payload.rest_periods = JSON.stringify(restPeriods.value)
  await api.put('/admin/config', payload)
  ElMessage.success('配置已保存')
}
</script>

<style scoped>
.hint { margin-left: 12px; color: #6b7280; font-size: 12px; }
.rest-list { display: flex; flex-direction: column; gap: 8px; align-items: flex-start; }
.rest-row { display: flex; align-items: center; gap: 8px; }
</style>
