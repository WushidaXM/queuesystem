import { ElMessageBox, ElMessage } from 'element-plus'
import api from './api'

// 敏感操作前弹窗要求输入管理员密码并调用后端验证；每次操作都需重新验证
export async function verifyAdminPassword(tip = '该操作需要验证管理员密码') {
  const { value } = await ElMessageBox.prompt(tip, '管理员密码验证', {
    inputType: 'password',
    inputPlaceholder: '请输入管理员密码',
    confirmButtonText: '验证',
    cancelButtonText: '取消',
    inputValidator: (v) => (v ? true : '请输入密码'),
  })
  try {
    await api.post('/admin/verify-password', { password: value })
    return true
  } catch (e) {
    ElMessage.error(e.message || '密码验证失败')
    throw e
  }
}

export const statusTextMap = {
  queued: '排队中',
  noshow: '爽约',
  arrived: '已到达',
  loading: '装车中',
  completed: '已完成',
  cancelled: '已取消',
  draft: '草稿',
}

export const roleTextMap = {
  driver: '驾驶员',
  worker: '装车工人',
  admin: '管理员',
}

export const userStatusTextMap = {
  active: '正常',
  disabled: '已禁用',
}

export const ledgerTypeTextMap = {
  recharge_admin: '后台充值',
  recharge_wx: '微信充值',
  order_payment: '下单扣款',
  noshow_deduct: '爽约扣款',
  deposit_refund: '保证金退回',
  brick_refund: '砖款退回',
  admin_adjust: '后台调整',
  withdraw_wx: '提现到零钱',
}
