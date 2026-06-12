<template>
  <div class="page-content">
    <h3>👤 我的</h3>

    <!-- 个人信息 -->
    <div class="stat-card" style="margin-top: 16px;" v-if="profile.name">
      <div class="stat-label">姓名</div>
      <div class="stat-value" style="font-size: 20px;">{{ profile.name }}</div>
      <div style="font-size: 14px; color: #969799; margin-top: 8px;">
        <div>📱 {{ profile.phone }}</div>
        <div v-if="profile.address">📍 {{ profile.address }}</div>
      </div>
    </div>

    <!-- 当月消费 -->
    <div class="stat-card" v-if="currentMonthTotal > 0">
      <div class="stat-label">当月消费</div>
      <div class="stat-value amount-expense">¥{{ currentMonthTotal.toFixed(2) }}</div>
    </div>

    <!-- 修改密码 -->
    <van-cell-group inset style="margin-top: 16px;">
      <van-cell title="修改密码" is-link @click="showPasswordDialog = true" />
    </van-cell-group>

    <!-- 退出登录 -->
    <div style="margin-top: 32px;">
      <van-button round block type="danger" @click="handleLogout">退出登录</van-button>
    </div>

    <!-- 修改密码弹窗 -->
    <van-dialog v-model:show="showPasswordDialog" title="修改密码" show-cancel-button
      @confirm="handleChangePassword">
      <div style="padding: 16px;">
        <van-field v-model="pwdForm.old_password" type="password" label="原密码" placeholder="请输入原密码" />
        <van-field v-model="pwdForm.new_password" type="password" label="新密码" placeholder="最少6位" />
        <van-field v-model="pwdForm.confirm_password" type="password" label="确认密码" placeholder="再次输入新密码" />
      </div>
    </van-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import { showConfirmDialog } from 'vant'
import { showToast } from '../../utils/toast'
import api from '../../utils/api'

const router = useRouter()
const authStore = useAuthStore()

const profile = ref({})
const showPasswordDialog = ref(false)
const pwdForm = reactive({ old_password: '', new_password: '', confirm_password: '' })

const currentMonth = computed(() => {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
})

const currentMonthTotal = ref(0)

async function fetchProfile() {
  try {
    const res = await api.get('/customer/profile')
    profile.value = res
  } catch (e) { showToast('加载个人信息失败') }
}

async function fetchMonthlySummary() {
  try {
    const res = await api.get('/customer/monthly-summary')
    const m = res?.find(s => s.month === currentMonth.value)
    currentMonthTotal.value = m ? m.total_amount : 0
  } catch (e) { /* ignore */ }
}

async function handleChangePassword() {
  if (!pwdForm.old_password || !pwdForm.new_password) {
    showToast('请填写密码')
    return
  }
  if (pwdForm.new_password.length < 6) {
    showToast('新密码不能少于6位')
    return
  }
  if (pwdForm.new_password !== pwdForm.confirm_password) {
    showToast('两次密码不一致')
    return
  }
  try {
    await api.put('/customer/change-password', {
      old_password: pwdForm.old_password,
      new_password: pwdForm.new_password
    })
    showToast('密码修改成功，请重新登录')
    authStore.logout()
    router.push('/login')
  } catch (e) {
    showToast(e.response?.data?.error || '修改失败')
  }
}

async function handleLogout() {
  try {
    await showConfirmDialog({ title: '确认退出', message: '确定要退出登录吗？' })
    authStore.logout()
    router.push('/login')
  } catch (e) { /* 取消 */ }
}

onMounted(() => {
  fetchProfile()
  fetchMonthlySummary()
})
</script>
