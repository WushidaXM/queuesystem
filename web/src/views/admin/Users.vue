<template>
  <div>
    <div class="toolbar">
      <h2>用户管理</h2>
      <el-button type="primary" @click="showWorker = true">注册工人</el-button>
    </div>
    <el-tabs v-model="role" @tab-change="load">
      <el-tab-pane label="全部" name="" />
      <el-tab-pane label="驾驶员" name="driver" />
      <el-tab-pane label="工人" name="worker" />
    </el-tabs>
    <el-table :data="list" stripe>
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="name" label="姓名" />
      <el-table-column prop="phone" label="手机" />
      <el-table-column prop="role" label="角色" />
      <el-table-column prop="status" label="状态" />
      <el-table-column label="余额(元)">
        <template #default="{ row }">{{ fenToYuan(row.wallet?.balance ?? 0) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="220">
        <template #default="{ row }">
          <el-button size="small" @click="recharge(row)">充值</el-button>
          <el-button size="small" v-if="row.role !== 'worker'" @click="setRole(row, 'worker')">设为工人</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="showWorker" title="注册工人" width="400px">
      <el-form>
        <el-form-item label="手机号"><el-input v-model="workerForm.phone" /></el-form-item>
        <el-form-item label="姓名"><el-input v-model="workerForm.name" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showWorker = false">取消</el-button>
        <el-button type="primary" @click="createWorker">创建</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api, { fenToYuan } from '../../api'

const list = ref([])
const role = ref('')
const showWorker = ref(false)
const workerForm = ref({ phone: '', name: '' })

async function load() {
  const data = await api.get('/admin/users', { params: { role: role.value, page: 1, size: 100 } })
  list.value = data.list
}

async function createWorker() {
  await api.post('/admin/users/worker', workerForm.value)
  ElMessage.success('工人已创建')
  showWorker.value = false
  load()
}

async function recharge(row) {
  const { value } = await ElMessageBox.prompt('充值金额（元）', '后台充值', { inputPattern: /^\d+(\.\d{1,2})?$/, inputErrorMessage: '请输入有效金额' })
  const amount = Math.round(parseFloat(value) * 100)
  await api.post(`/admin/users/${row.id}/recharge`, { amount, remark: '后台充值' })
  ElMessage.success('充值成功')
  load()
}

async function setRole(row, r) {
  await api.put(`/admin/users/${row.id}/role`, { role: r })
  ElMessage.success('已更新角色')
  load()
}

onMounted(load)
</script>

<style scoped>
.toolbar { display: flex; justify-content: space-between; align-items: center; margin-bottom: 1rem; }
</style>
