<template>
  <el-container class="app-container">
    <el-header class="app-header">
      <div class="header-content">
        <div class="logo">
          <el-icon :size="28" color="#fff"><Cpu /></el-icon>
          <h1>粮食烘干机作业数据统计系统</h1>
        </div>
        <div class="header-info">
          <span class="location-tag">南昌 · 青岛</span>
        </div>
      </div>
    </el-header>
    <el-container>
      <el-aside width="220px" class="app-aside">
        <el-menu
          :default-active="activeMenu"
          router
          background-color="#1e293b"
          text-color="#94a3b8"
          active-text-color="#3b82f6"
        >
          <el-menu-item v-for="route in menuRoutes" :key="route.path" :index="route.path">
            <el-icon><component :is="route.meta?.icon" /></el-icon>
            <span>{{ route.meta?.title }}</span>
          </el-menu-item>
        </el-menu>
      </el-aside>
      <el-main class="app-main">
        <router-view v-slot="{ Component }">
          <transition name="fade" mode="out-in">
            <component :is="Component" />
          </transition>
        </router-view>
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'

const route = useRoute()

const activeMenu = computed(() => route.path)

const menuRoutes = computed(() => {
  return [
    { path: '/statistics', meta: { title: '数据统计', icon: 'DataLine' } },
    { path: '/dryers', meta: { title: '烘干机管理', icon: 'Cpu' } },
    { path: '/records', meta: { title: '作业记录', icon: 'Document' } }
  ] as RouteRecordRaw[]
})
</script>

<style scoped>
.app-container {
  height: 100vh;
}

.app-header {
  background: linear-gradient(90deg, #1e40af 0%, #3b82f6 100%);
  padding: 0 24px;
  display: flex;
  align-items: center;
}

.header-content {
  width: 100%;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.logo {
  display: flex;
  align-items: center;
  gap: 12px;
}

.logo h1 {
  color: #fff;
  font-size: 20px;
  font-weight: 600;
  margin: 0;
}

.location-tag {
  background: rgba(255, 255, 255, 0.2);
  color: #fff;
  padding: 4px 12px;
  border-radius: 12px;
  font-size: 13px;
}

.app-aside {
  background: #1e293b;
}

.app-aside :deep(.el-menu) {
  border-right: none;
}

.app-main {
  background: #f1f5f9;
  padding: 24px;
  overflow-y: auto;
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
