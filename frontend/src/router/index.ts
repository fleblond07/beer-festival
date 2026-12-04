import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'
import { useAuth } from '@/services/auth'
import Home from '@/views/Home.vue'
import Login from '@/views/Login.vue'
import Admin from '@/views/Admin.vue'
import FestivalDetail from '@/views/FestivalDetail.vue'
import Brasseries from '@/views/Brasseries.vue'
import NotFound from '@/views/NotFound.vue'

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    name: 'Home',
    component: Home,
  },
  {
    path: '/festival/:id',
    name: 'FestivalDetail',
    component: FestivalDetail,
  },
  {
    path: '/brasseries',
    name: 'Brasseries',
    component: Brasseries,
  },
  {
    path: '/login',
    name: 'Login',
    component: Login,
  },
  {
    path: '/admin',
    name: 'Admin',
    component: Admin,
    meta: { requiresAuth: true },
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: NotFound,
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach(async (to, from, next) => {
  const { verify, isAuthenticated } = useAuth()

  if (to.meta.requiresAuth) {
    if (!isAuthenticated()) {
      next('/login')
      return
    }

    const isValid = await verify()
    if (!isValid) {
      next('/login')
      return
    }
  }

  next()
})

export default router
