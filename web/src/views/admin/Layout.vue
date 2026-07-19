<template>
  <el-container class="admin-layout">
    <el-aside :width="asideWidth" class="aside" :class="{ collapsed: collapsed }">
      <div class="brand-row">
        <div class="brand">砖厂排队</div>
        <el-button class="menu-toggle" text @click="collapsed = !collapsed">{{ collapsed ? '菜单' : '收起' }}</el-button>
      </div>
      <el-menu
        v-show="!collapsed || !isMobile"
        :default-active="route.path"
        router
        background-color="#ffffff"
        text-color="#4b5563"
        active-text-color="#e85d04"
        @select="onMenuSelect"
      >
        <el-menu-item index="/admin/dashboard">订单概览</el-menu-item>
        <el-menu-item index="/admin/orders">订单管理</el-menu-item>
        <el-menu-item index="/admin/users">用户管理</el-menu-item>
        <el-menu-item index="/admin/ledgers">资金流水</el-menu-item>
        <el-menu-item v-if="isSuper" index="/admin/config">系统配置</el-menu-item>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header class="header">
        <span>管理后台</span>
        <el-button text @click="logout">退出</el-button>
      </el-header>
      <el-main class="main"><router-view /></el-main>
    </el-container>
  </el-container>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElNotification } from 'element-plus'
import api from '../../api'

const route = useRoute()
const router = useRouter()
const isSuper = computed(() => localStorage.getItem('admin_role') === 'super')
const isMobile = ref(false)
const collapsed = ref(false)
const asideWidth = computed(() => {
  if (isMobile.value) return collapsed.value ? '56px' : '180px'
  return '220px'
})

function checkMobile() {
  isMobile.value = window.innerWidth < 768
  collapsed.value = isMobile.value
}

function onMenuSelect() {
  if (isMobile.value) collapsed.value = true
}

function logout() {
  localStorage.removeItem('admin_token')
  localStorage.removeItem('admin_role')
  router.push('/admin/login')
}

async function checkStorageAlert() {
  try {
    const st = await api.get('/admin/storage')
    if (st.need_alert) {
      ElNotification({
        title: '服务器存储告警',
        message: `服务器存储占用已达 ${st.storage_usage_percent}%，请及时清理磁盘空间`,
        type: 'warning',
        duration: 0,
      })
      await api.post('/admin/storage/ack')
    }
  } catch (e) {
    // ignore
  }
}

onMounted(() => {
  checkMobile()
  window.addEventListener('resize', checkMobile)
  checkStorageAlert()
})
onUnmounted(() => window.removeEventListener('resize', checkMobile))
</script>

<style scoped>
.admin-layout { min-height: 100vh; }
.aside { background: #ffffff; border-right: 1px solid #e5e7eb; transition: width 0.2s; overflow: hidden; }
.brand-row { display: flex; align-items: center; justify-content: space-between; padding: 0.75rem 0.75rem 0.25rem; }
.brand { padding: 0.5rem; font-weight: 700; font-size: 1.1rem; color: #e85d04; white-space: nowrap; }
.menu-toggle { display: none; }
.header { display: flex; align-items: center; justify-content: space-between; background: #ffffff; border-bottom: 1px solid #e5e7eb; color: #1f2937; }
.main { overflow-x: auto; -webkit-overflow-scrolling: touch; }

@media (max-width: 767px) {
  .menu-toggle { display: inline-flex; }
  .brand { font-size: 0.95rem; }
  .header { padding: 0 0.75rem; }
  .main { padding: 0.75rem; }
}
</style>
