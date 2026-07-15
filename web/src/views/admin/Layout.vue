<template>
  <el-container class="admin-layout">
    <el-aside width="220px" class="aside">
      <div class="brand">砖厂排队</div>
      <el-menu :default-active="route.path" router background-color="#1a2332" text-color="#94a3b8" active-text-color="#f48c06">
        <el-menu-item index="/admin/dashboard">仪表盘</el-menu-item>
        <el-menu-item index="/admin/orders">订单管理</el-menu-item>
        <el-menu-item index="/admin/users">用户管理</el-menu-item>
        <el-menu-item index="/admin/ledgers">资金流水</el-menu-item>
        <el-menu-item index="/admin/config">系统配置</el-menu-item>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header class="header">
        <span>管理后台</span>
        <el-button text @click="logout">退出</el-button>
      </el-header>
      <el-main><router-view /></el-main>
    </el-container>
  </el-container>
</template>

<script setup>
import { useRoute, useRouter } from 'vue-router'

const route = useRoute()
const router = useRouter()

function logout() {
  localStorage.removeItem('admin_token')
  router.push('/admin/login')
}
</script>

<style scoped>
.admin-layout { min-height: 100vh; }
.aside { background: #1a2332; border-right: 1px solid #2d3a4f; }
.brand { padding: 1.25rem; font-weight: 700; font-size: 1.1rem; color: #f48c06; }
.header { display: flex; align-items: center; justify-content: space-between; background: #1a2332; border-bottom: 1px solid #2d3a4f; color: #f0f4f8; }
</style>
