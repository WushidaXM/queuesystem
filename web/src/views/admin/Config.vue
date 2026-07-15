<template>
  <div>
    <h2 style="margin-bottom:1rem">系统配置</h2>
    <el-form label-width="200px" v-loading="loading">
      <el-form-item v-for="item in fields" :key="item.key" :label="item.label">
        <el-switch v-if="item.type === 'bool'" v-model="form[item.key]" />
        <el-input v-else v-model="form[item.key]" style="max-width:320px" />
        <span class="hint">{{ item.hint }}</span>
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

const loading = ref(false)
const form = ref({})

const fields = [
  { key: 'brick_qty_multiple', label: '砖块数量倍数', hint: '下单数量须为该值的倍数' },
  { key: 'brick_unit_price', label: '砖块单价(分)', hint: '单位：分' },
  { key: 'deposit_factor', label: '保证金因子', hint: '保证金=砖数×因子(分)' },
  { key: 'noshow_deduct_per_minute', label: '爽约扣款(分/分钟)', hint: '' },
  { key: 'noshow_cancel_after_x', label: '爽约取消阈值', hint: '爽约期间完成X单仍未到则取消' },
  { key: 'workers_per_order', label: '每单工人数', hint: '' },
  { key: 'default_travel_minutes', label: '默认行程(分钟)', hint: '' },
  { key: 'require_brick_payment', label: '下单需付砖款', type: 'bool', hint: '' },
  { key: 'screen_passcode', label: '大屏口令', hint: '公示大屏登录口令' },
  { key: 'grace_minutes', label: '到厂宽限(分钟)', hint: '轮到后多久未到算爽约' },
  { key: 'avg_loading_minutes', label: '预计装车(分钟)', hint: '无历史数据时使用' },
]

onMounted(async () => {
  loading.value = true
  try {
    const data = await api.get('/admin/config')
    form.value = { ...data }
    form.value.require_brick_payment = data.require_brick_payment === 'true'
  } finally {
    loading.value = false
  }
})

async function save() {
  const payload = { ...form.value }
  payload.require_brick_payment = payload.require_brick_payment ? 'true' : 'false'
  await api.put('/admin/config', payload)
  ElMessage.success('配置已保存')
}
</script>

<style scoped>
.hint { margin-left: 12px; color: #94a3b8; font-size: 12px; }
</style>
