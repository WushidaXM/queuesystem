<template>
  <el-container class="admin-layout">
    <el-aside width="220px" class="aside">
      <div class="brand">砖厂排队</div>
      <el-menu :default-active="route.path" router background-color="#ffffff" text-color="#4b5563" active-text-color="#e85d04">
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
      <el-main><router-view /></el-main>
    </el-container>
  </el-container>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'

const route = useRoute()
const router = useRouter()
const isSuper = computed(() => localStorage.getItem('admin_role') === 'super')

function logout() {
  localStorage.removeItem('admin_token')
  localStorage.removeItem('admin_role')
  router.push('/admin/login')
}
</script>

<style scoped>
.admin-layout { min-height: 100vh; }
.aside { background: #ffffff; border-right: 1px solid #e5e7eb; }
.brand { padding: 1.25rem; font-weight: 700; font-size: 1.1rem; color: #e85d04; }
.header { display: flex; align-items: center; justify-content: space-between; background: #ffffff; border-bottom: 1px solid #e5e7eb; color: #1f2937; }
</style>
