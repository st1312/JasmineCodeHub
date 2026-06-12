import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export const useAuthStore = defineStore('auth', () => {
  const token = ref('')
  const role = ref('')
  const userId = ref(0)
  const customerId = ref(null)

  function restore() {
    try {
      token.value = uni.getStorageSync('token') || ''
      role.value = uni.getStorageSync('role') || ''
      userId.value = Number(uni.getStorageSync('userId')) || 0
      const cid = uni.getStorageSync('customerId')
      customerId.value = cid ? Number(cid) : null
    } catch (e) {
      // 忽略
    }
  }

  const isLoggedIn = computed(() => !!token.value)
  const isMerchant = computed(() => role.value === 'merchant')
  const isCustomer = computed(() => role.value === 'customer')

  async function login(username, password) {
    const api = (await import('../utils/api')).default
    const res = await api.post('/login', { username, password })
    token.value = res.token
    role.value = res.role
    userId.value = res.user_id
    customerId.value = res.customer_id || null

    uni.setStorageSync('token', res.token)
    uni.setStorageSync('role', res.role)
    uni.setStorageSync('userId', String(res.user_id))
    if (res.customer_id) {
      uni.setStorageSync('customerId', String(res.customer_id))
    } else {
      uni.removeStorageSync('customerId')
    }

    return res
  }

  function logout() {
    token.value = ''
    role.value = ''
    userId.value = 0
    customerId.value = null
    uni.removeStorageSync('token')
    uni.removeStorageSync('role')
    uni.removeStorageSync('userId')
    uni.removeStorageSync('customerId')
  }

  return { token, role, userId, customerId, isLoggedIn, isMerchant, isCustomer, login, logout, restore }
})
