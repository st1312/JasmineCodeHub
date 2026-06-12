import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('../views/Login.vue'),
    meta: { guest: true }
  },
  // 商家端
  {
    path: '/merchant',
    component: () => import('../views/merchant/Layout.vue'),
    meta: { requiresAuth: true, role: 'merchant' },
    redirect: '/merchant/home',
    children: [
      {
        path: 'home',
        name: 'MerchantHome',
        component: () => import('../views/merchant/Home.vue')
      },
      {
        path: 'products',
        name: 'Products',
        component: () => import('../views/merchant/Products.vue')
      },
      {
        path: 'customers',
        name: 'Customers',
        component: () => import('../views/merchant/Customers.vue')
      },
      {
        path: 'customers/:id',
        name: 'CustomerDetail',
        component: () => import('../views/merchant/CustomerDetail.vue')
      },
      {
        path: 'suppliers',
        name: 'Suppliers',
        component: () => import('../views/merchant/Suppliers.vue')
      },
      {
        path: 'suppliers/:id',
        name: 'SupplierDetail',
        component: () => import('../views/merchant/SupplierDetail.vue')
      },
      {
        path: 'profile',
        name: 'MerchantProfile',
        component: () => import('../views/merchant/Profile.vue')
      }
    ]
  },
  // 客户端
  {
    path: '/customer',
    component: () => import('../views/customer/Layout.vue'),
    meta: { requiresAuth: true, role: 'customer' },
    redirect: '/customer/home',
    children: [
      {
        path: 'home',
        name: 'CustomerHome',
        component: () => import('../views/customer/Home.vue')
      },
      {
        path: 'profile',
        name: 'CustomerProfile',
        component: () => import('../views/customer/Profile.vue')
      }
    ]
  },
  {
    path: '/',
    redirect: '/login'
  },
  {
    path: '/:pathMatch(.*)*',
    redirect: '/login'
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 路由守卫
router.beforeEach((to, from, next) => {
  const authStore = useAuthStore()

  if (to.meta.guest && authStore.isLoggedIn) {
    // 已登录用户访问登录页，跳转到对应首页
    if (authStore.isMerchant) return next('/merchant/home')
    if (authStore.isCustomer) return next('/customer/home')
  }

  if (to.meta.requiresAuth && !authStore.isLoggedIn) {
    return next('/login')
  }

  if (to.meta.role && to.meta.role !== authStore.role) {
    // 角色不匹配，跳转到对应首页
    if (authStore.isMerchant) return next('/merchant/home')
    if (authStore.isCustomer) return next('/customer/home')
    return next('/login')
  }

  next()
})

export default router
