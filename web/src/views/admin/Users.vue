<template>
  <div>
    <div class="toolbar">
      <h2>用户管理</h2>
      <div>
        <el-button type="primary" @click="openCreate">新增用户</el-button>
        <el-button @click="showWorker = true">注册工人</el-button>
      </div>
    </div>
    <el-tabs v-model="role" @tab-change="load">
      <el-tab-pane label="全部" name="" />
      <el-tab-pane label="驾驶员" name="driver" />
      <el-tab-pane label="工人" name="worker" />
    </el-tabs>
    <el-table :data="list" stripe>
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="name" label="姓名" />
      <el-table-column prop="phone" label="手机号码" width="140" />
      <el-table-column label="角色" width="110">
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
      <el-table-column label="充值" width="100">
        <template #default="{ row }">
          <el-button size="small" type="primary" @click="recharge(row)">充值</el-button>
        </template>
      </el-table-column>
      <el-table-column label="管理" width="220">
        <template #default="{ row }">
          <el-button size="small" @click="openEdit(row)">编辑</el-button>
          <el-button size="small" :type="row.status === 'active' ? 'warning' : 'success'" @click="toggleStatus(row)">
            {{ row.status === 'active' ? '禁用' : '启用' }}
          </el-button>
          <el-button size="small" type="danger" @click="removeUser(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="showWorker" title="注册工人" width="400px">
      <el-form label-width="90px">
        <el-form-item label="手机号码"><el-input v-model="workerForm.phone" /></el-form-item>
        <el-form-item label="姓名"><el-input v-model="workerForm.name" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showWorker = false">取消</el-button>
        <el-button type="primary" @click="createWorker">创建</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="showCreate" title="新增用户" width="400px">
      <el-form label-width="90px">
        <el-form-item label="手机号码"><el-input v-model="createForm.phone" /></el-form-item>
        <el-form-item label="姓名"><el-input v-model="createForm.name" /></el-form-item>
        <el-form-item label="角色">
          <el-select v-model="createForm.role" style="width:100%">
            <el-option label="驾驶员" value="driver" />
            <el-option label="装车工人" value="worker" />
          </el-select>
        </el-form-item>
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
import { ref, onMounted, onUnmounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api, { fenToYuan } from '../../api'
import { verifyAdminPassword, roleTextMap, userStatusTextMap } from '../../verify'

const list = ref([])
const role = ref('')
const showWorker = ref(false)
const showCreate = ref(false)
const showEdit = ref(false)
const workerForm = ref({ phone: '', name: '' })
const createForm = ref({ phone: '', name: '', role: 'driver' })
const editForm = ref({ id: 0, phone: '', name: '', role: '' })
let timer = null

async function load() {
  const data = await api.get('/admin/users', { params: { role: role.value, page: 1, size: 100 } })
  list.value = data.list
}

async function createWorker() {
  await verifyAdminPassword('创建工人需要验证管理员密码')
  await api.post('/admin/users/worker', workerForm.value)
  ElMessage.success('工人已创建')
  showWorker.value = false
  load()
}

async function openCreate() {
  createForm.value = { phone: '', name: '', role: 'driver' }
  showCreate.value = true
}

async function createUser() {
  await verifyAdminPassword('新增用户需要验证管理员密码')
  await api.post('/admin/users', createForm.value)
  ElMessage.success('用户已创建')
  showCreate.value = false
  load()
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

async function recharge(row) {
  // 每次充值都需要先验证管理员密码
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
</style>
