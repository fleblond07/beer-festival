import { createRouter, createWebHistory, createMemoryHistory } from 'vue-router'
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

export function makeRouter() {
  const router = createRouter({
    history: import.meta.env.SSR ? createMemoryHistory() : createWebHistory(),
    routes,
  })

  router.beforeEach(async to => {
    if (!to.meta.requiresAuth) return
    const { verify, isAuthenticated } = useAuth()
    if (!isAuthenticated() || !(await verify())) return '/login'
  })

  return router
}
