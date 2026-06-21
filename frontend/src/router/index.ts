import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  {
    path: '/',
    redirect: '/statistics'
  },
  {
    path: '/dryers',
    name: 'Dryers',
    component: () => import('@/views/Dryers.vue'),
    meta: { title: '烘干机管理', icon: 'Cpu' }
  },
  {
    path: '/records',
    name: 'Records',
    component: () => import('@/views/Records.vue'),
    meta: { title: '作业记录', icon: 'Document' }
  },
  {
    path: '/statistics',
    name: 'Statistics',
    component: () => import('@/views/Statistics.vue'),
    meta: { title: '数据统计', icon: 'DataLine' }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router
