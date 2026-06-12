import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import api from '../utils/api'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('token') || '')
  const role = ref(localStorage.getItem('role') || '')
  const userId = ref(Number(localStorage.getItem('userId')) || 0)
  const customerId = ref(localStorage.getItem('customerId') ? Number(localStorage.getItem('customerId')) : null)

  const isLoggedIn = computed(() => !!token.value)
  const isMerchant = computed(() => role.value === 'merchant')
  const isCustomer = computed(() => role.value === 'customer')

  async function login(username, password) {
    const res = await api.post('/login', { username, password })
    token.value = res.token
    role.value = res.role
    userId.value = res.user_id
    customerId.value = res.customer_id || null

    localStorage.setItem('token', res.token)
    localStorage.setItem('role', res.role)
    localStorage.setItem('userId', String(res.user_id))
    if (res.customer_id) {
      localStorage.setItem('customerId', String(res.customer_id))
    } else {
      localStorage.removeItem('customerId')
    }

    return res
  }

  function logout() {
    token.value = ''
    role.value = ''
    userId.value = 0
    customerId.value = null
    localStorage.removeItem('token')
    localStorage.removeItem('role')
    localStorage.removeItem('userId')
    localStorage.removeItem('customerId')
  }

  return { token, role, userId, customerId, isLoggedIn, isMerchant, isCustomer, login, logout }
})
