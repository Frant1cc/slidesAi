import { createRouter, createWebHistory } from 'vue-router'
import Login from '@/pages/Login.vue'
import Create from '@/pages/Create.vue'
import Repository from '@/pages/Repository.vue'
import Presentation from '@/pages/Presentation.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', redirect: '/login' },
    { path: '/login', name: 'login', component: Login },
    { path: '/create', name: 'create', component: Create },
    { path: '/repository', name: 'repository', component: Repository },
    { path: '/presentation', name: 'presentation', component: Presentation },
  ],
})

router.beforeEach((to) => {
  try {
    const token = localStorage.getItem('token')
    if (!token && to.path !== '/login') {
      return '/login'
    }
    if (token && to.path === '/login') {
      return '/create'
    }
  } catch (e) {
    // ignore storage errors
  }
})

export default router
