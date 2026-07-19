<template>
  <div>
    <div class="toolbar">
      <h2>用户管理</h2>
      <div>
        <el-button type="primary" @click="openCreate">新增用户</el-button>
      </div>
    </div>
    <el-tabs v-model="role" @tab-change="onTabChange">
      <el-tab-pane label="全部" name="" />
      <el-tab-pane label="驾驶员" name="driver" />
      <el-tab-pane label="工人" name="worker" />
      <el-tab-pane label="管理员" name="admins" />
    </el-tabs>

    <div class="table-wrap">
      <el-table v-if="role !== 'admins'" :data="list" stripe>
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="name" label="姓名" min-width="100" />
        <el-table-column prop="phone" label="手机号码" min-width="130" />
        <el-table-column label="角色" width="100">
          <template #default="{ row }">{{ roleTextMap[row.role] || row.role }}</template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <span :style="{ color: row.status === 'active' ? '#16a34a' : '#ef4444' }">
              {{ userStatusTextMap[row.status] || row.status }}
            </span>
          </template>
        </el-table-column>
        <el-table-column label="余额（元）" width="110">
          <template #default="{ row }">{{ fenToYuan(row.wallet?.balance ?? 0) }}</template>
        </el-table-column>
        <el-table-column label="操作" min-width="300">
          <template #default="{ row }">
            <el-button size="small" type="primary" @click="recharge(row)">充值</el-button>
            <el-button size="small" @click="openEdit(row)">编辑</el-button>
            <el-button size="small" :type="row.status === 'active' ? 'warning' : 'success'" @click="toggleStatus(row)">
              {{ row.status === 'active' ? '禁用' : '启用' }}
            </el-button>
            <el-button size="small" type="danger" @click="removeUser(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-table v-else :data="admins" stripe>
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="username" label="登录用户名" min-width="140" />
        <el-table-column prop="name" label="姓名" min-width="120" />
        <el-table-column label="级别" width="130">
          <template #default="{ row }">
            <el-tag :type="row.role === 'super' ? 'danger' : 'primary'">
              {{ row.role === 'super' ? '超级管理员' : '管理员' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" min-width="220">
          <template #default="{ row }">
            <el-button v-if="isSuper" size="small" type="primary" @click="resetPassword(row)">修改密码</el-button>
            <el-button v-if="row.role !== 'super' && isSuper" size="small" type="danger" @click="removeAdmin(row)">删除</el-button>
            <span v-if="!isSuper" style="color:#9ca3af">—</span>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="showCreate" title="新增用户" width="420px">
      <el-form label-width="100px">
        <el-form-item label="角色">
          <el-select v-model="createForm.role" style="width:100%">
            <el-option label="驾驶员" value="driver" />
            <el-option label="装车工人" value="worker" />
            <el-option v-if="isSuper" label="管理员" value="admin" />
          </el-select>
        </el-form-item>
        <template v-if="createForm.role === 'admin'">
          <el-form-item label="登录用户名"><el-input v-model="createForm.username" /></el-form-item>
          <el-form-item label="登录密码"><el-input v-model="createForm.password" type="password" show-password /></el-form-item>
          <el-form-item label="姓名"><el-input v-model="createForm.name" /></el-form-item>
        </template>
        <template v-else>
          <el-form-item label="手机号码"><el-input v-model="createForm.phone" /></el-form-item>
          <el-form-item label="姓名"><el-input v-model="createForm.name" /></el-form-item>
        </template>
      </el-form>
      <template #footer>
        <el-button @click="showCreate = false">取消</el-button>
        <el-button type="primary" @click="createUser">创建</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="showEdit" title="编辑用户" width="400px">
      <el-form label-width="90px">
        <el-form-item label="手机号码"><el-input v-model="editForm.phone" /></el-form-item>
        <el-form-item label="姓名"><el-input v-model="editForm.name" /></el-form-item>
        <el-form-item label="角色">
          <el-select v-model="editForm.role" style="width:100%">
            <el-option label="驾驶员" value="driver" />
            <el-option label="装车工人" value="worker" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showEdit = false">取消</el-button>
        <el-button type="primary" @click="saveEdit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api, { fenToYuan } from '../../api'
import { verifyAdminPassword, roleTextMap, userStatusTextMap } from '../../verify'

const list = ref([])
const admins = ref([])
const role = ref('')
const showCreate = ref(false)
const showEdit = ref(false)
const createForm = ref({ phone: '', name: '', role: 'driver', username: '', password: '' })
const editForm = ref({ id: 0, phone: '', name: '', role: '' })
const isSuper = computed(() => localStorage.getItem('admin_role') === 'super')
let timer = null

async function load() {
  if (role.value === 'admins') {
    const data = await api.get('/admin/admins')
    admins.value = data.list
    return
  }
  const data = await api.get('/admin/users', { params: { role: role.value, page: 1, size: 100 } })
  list.value = data.list
}

function onTabChange() {
  load()
}

async function openCreate() {
  createForm.value = { phone: '', name: '', role: 'driver', username: '', password: '' }
  showCreate.value = true
}

async function createUser() {
  await verifyAdminPassword('新增用户需要验证管理员密码')
  try {
    if (createForm.value.role === 'admin') {
      await api.post('/admin/admins', {
        username: createForm.value.username,
        password: createForm.value.password,
        name: createForm.value.name,
      })
      ElMessage.success('管理员账号已创建')
    } else {
      await api.post('/admin/users', {
        phone: createForm.value.phone,
        name: createForm.value.name,
        role: createForm.value.role,
      })
      ElMessage.success('用户已创建')
    }
    showCreate.value = false
    load()
  } catch (e) {
    ElMessage.error(e.message)
  }
}

function openEdit(row) {
  editForm.value = { id: row.id, phone: row.phone, name: row.name, role: row.role }
  showEdit.value = true
}

async function saveEdit() {
  await verifyAdminPassword('修改用户信息需要验证管理员密码')
  const { id, ...payload } = editForm.value
  await api.put(`/admin/users/${id}`, payload)
  ElMessage.success('已保存')
  showEdit.value = false
  load()
}

async function toggleStatus(row) {
  const target = row.status === 'active' ? 'disabled' : 'active'
  await verifyAdminPassword(`${target === 'disabled' ? '禁用' : '启用'}用户需要验证管理员密码`)
  await api.put(`/admin/users/${row.id}/status`, { status: target })
  ElMessage.success('已更新状态')
  load()
}

async function removeUser(row) {
  await ElMessageBox.confirm(`确定删除用户「${row.name || row.phone}」？该操作不可恢复。`, '警告', {
    type: 'warning',
    confirmButtonText: '删除',
    cancelButtonText: '取消',
  })
  await verifyAdminPassword('删除用户需要验证管理员密码')
  try {
    await api.delete(`/admin/users/${row.id}`)
    ElMessage.success('已删除')
  } catch (e) {
    ElMessage.error(e.message)
  }
  load()
}

async function resetPassword(row) {
  const selfHint = row.username === 'admin' || row.role === 'super' ? '（含超级管理员本人）' : ''
  await verifyAdminPassword(`修改管理员密码需要验证当前超级管理员密码${selfHint}`)
  const { value } = await ElMessageBox.prompt(`为「${row.name || row.username}」设置新密码（至少 6 位）`, '修改密码', {
    inputType: 'password',
    inputPattern: /.{6,}/,
    inputErrorMessage: '密码至少 6 位',
    confirmButtonText: '保存',
    cancelButtonText: '取消',
  })
  await api.put(`/admin/admins/${row.id}/password`, { password: value })
  ElMessage.success('密码已更新')
}

async function removeAdmin(row) {
  await ElMessageBox.confirm(`确定删除管理员「${row.name || row.username}」？`, '警告', {
    type: 'warning',
    confirmButtonText: '删除',
    cancelButtonText: '取消',
  })
  await verifyAdminPassword('删除管理员需要验证管理员密码')
  try {
    await api.delete(`/admin/admins/${row.id}`)
    ElMessage.success('已删除')
  } catch (e) {
    ElMessage.error(e.message)
  }
  load()
}

async function recharge(row) {
  await verifyAdminPassword('充值操作需要验证管理员密码')
  const { value } = await ElMessageBox.prompt('充值金额（元）', '后台充值', {
    inputPattern: /^\d+(\.\d{1,2})?$/,
    inputErrorMessage: '请输入有效金额',
    confirmButtonText: '充值',
    cancelButtonText: '取消',
  })
  const amount = Math.round(parseFloat(value) * 100)
  await api.post(`/admin/users/${row.id}/recharge`, { amount, remark: '后台充值' })
  ElMessage.success('充值成功')
  load()
}

onMounted(() => {
  load()
  timer = setInterval(load, 30000)
})
onUnmounted(() => clearInterval(timer))
</script>

<style scoped>
.toolbar { display: flex; justify-content: space-between; align-items: center; margin-bottom: 1rem; }
.table-wrap { width: 100%; overflow-x: auto; -webkit-overflow-scrolling: touch; }
</style>
