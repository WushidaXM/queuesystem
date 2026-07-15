<template>
  <div class="page-center">
    <div class="login-card">
      <h1>管理后台</h1>
      <p>砖厂排队系统 · 管理者登录</p>
      <el-form @submit.prevent="login">
        <el-form-item>
          <el-input v-model="form.username" placeholder="用户名" size="large" />
        </el-form-item>
        <el-form-item>
          <el-input v-model="form.password" type="password" placeholder="密码" size="large" show-password />
        </el-form-item>
        <el-button type="primary" size="large" style="width:100%" :loading="loading" native-type="submit">登录</el-button>
      </el-form>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import api from '../../api'

const router = useRouter()
const loading = ref(false)
const form = ref({ username: 'admin', password: 'admin123' })

async function login() {
  loading.value = true
  try {
    const data = await api.post('/admin/login', form.value)
    localStorage.setItem('admin_token', data.token)
    localStorage.setItem('admin_role', (data.admin && data.admin.role) || 'admin')
    router.push('/admin/dashboard')
  } catch (e) {
    ElMessage.error(e.message)
  } finally {
    loading.value = false
  }
}
</script>
