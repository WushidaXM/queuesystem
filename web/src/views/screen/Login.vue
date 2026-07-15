<template>
  <div class="page-center screen-login">
    <div class="login-card">
      <h1>公示大屏</h1>
      <p>请输入口令后进入排队展示</p>
      <el-form @submit.prevent="login">
        <el-form-item>
          <el-input v-model="passcode" placeholder="大屏口令" size="large" show-password />
        </el-form-item>
        <el-button type="primary" size="large" style="width:100%" :loading="loading" native-type="submit">进入大屏</el-button>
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
const passcode = ref('')
const loading = ref(false)

async function login() {
  loading.value = true
  try {
    const data = await api.post('/screen/login', { passcode: passcode.value })
    localStorage.setItem('screen_token', data.token)
    router.push('/screen')
  } catch (e) {
    ElMessage.error(e.message)
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.screen-login .login-card { width: 420px; }
</style>
