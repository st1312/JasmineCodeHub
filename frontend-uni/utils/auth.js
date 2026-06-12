import { useAuthStore } from '@/stores/auth'

/**
 * 导航守卫 - 确保用户在登录状态且角色匹配
 */
export function setupAuthInterceptor() {
  const protectedPages = [
    '/pages/merchant/',
    '/pages/customer/'
  ]

  const roleMap = {
    '/pages/merchant/': 'merchant',
    '/pages/customer/': 'customer'
  }

  function checkAuth(url, callback) {
    const authStore = useAuthStore()
    
    // 是否需要认证
    const needsAuth = protectedPages.some(p => url.startsWith(p))
    if (!needsAuth) {
      callback(true)
      return
    }

    if (!authStore.isLoggedIn) {
      uni.reLaunch({ url: '/pages/login/index' })
      callback(false)
      return
    }

    // 检查角色
    for (const [prefix, requiredRole] of Object.entries(roleMap)) {
      if (url.startsWith(prefix) && authStore.role !== requiredRole) {
        // 角色不匹配，跳转到对应首页
        if (authStore.isMerchant) {
          uni.reLaunch({ url: '/pages/merchant/home' })
        } else if (authStore.isCustomer) {
          uni.reLaunch({ url: '/pages/customer/home' })
        } else {
          uni.reLaunch({ url: '/pages/login/index' })
        }
        callback(false)
        return
      }
    }

    callback(true)
  }

  // 拦截 navigateTo
  uni.addInterceptor('navigateTo', {
    invoke(args) {
      const url = args.url.split('?')[0]
      let allow = true
      checkAuth(url, (ok) => { allow = ok })
      return allow ? args : false
    }
  })

  // 拦截 redirectTo
  uni.addInterceptor('redirectTo', {
    invoke(args) {
      const url = args.url.split('?')[0]
      let allow = true
      checkAuth(url, (ok) => { allow = ok })
      return allow ? args : false
    }
  })

  // 拦截 reLaunch
  uni.addInterceptor('reLaunch', {
    invoke(args) {
      const url = args.url.split('?')[0]
      if (url === '/pages/login/index') return args
      let allow = true
      checkAuth(url, (ok) => { allow = ok })
      return allow ? args : false
    }
  })

  // 拦截 switchTab
  uni.addInterceptor('switchTab', {
    invoke(args) {
      const url = args.url.split('?')[0]
      let allow = true
      checkAuth(url, (ok) => { allow = ok })
      return allow ? args : false
    }
  })
}
