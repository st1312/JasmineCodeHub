<template>
  <view class="page-content" style="padding-bottom: 70px;">
    <text style="font-size: 16px; font-weight: 600;">👤 我的</text>

    <!-- 个人信息 -->
    <view class="stat-card" style="margin-top: 16px;" v-if="profile.name">
      <view class="stat-label">姓名</view>
      <view style="font-size: 20px; font-weight: 600;">{{ profile.name }}</view>
      <view style="font-size: 14px; color: #969799; margin-top: 8px;">
        <text>📱 {{ profile.phone }}</text>
        <text v-if="profile.address" style="display: block; margin-top: 4px;">📍 {{ profile.address }}</text>
      </view>
    </view>

    <!-- 当月消费 -->
    <view class="stat-card" v-if="currentMonthTotal > 0">
      <view class="stat-label">当月消费</view>
      <view class="stat-value amount-expense">¥{{ currentMonthTotal.toFixed(2) }}</view>
    </view>

    <!-- 修改密码 -->
    <view class="menu-item" @click="showPasswordDialog = true">
      <text>修改密码</text>
      <text style="color: #ccc;">›</text>
    </view>

    <!-- 退出登录 -->
    <view style="margin-top: 32px;">
      <button class="logout-btn" @click="handleLogout">退出登录</button>
    </view>

    <!-- 修改密码弹窗 -->
    <view class="popup-overlay" v-if="showPasswordDialog" @click="showPasswordDialog = false">
      <view class="popup-dialog" @click.stop>
        <text style="font-size: 16px; font-weight: 600; margin-bottom: 12px; display: block;">修改密码</text>
        <view class="form-group">
          <input class="form-input" v-model="pwdForm.old_password" placeholder="原密码" password />
        </view>
        <view class="form-group">
          <input class="form-input" v-model="pwdForm.new_password" placeholder="新密码（最少6位）" password />
        </view>
        <view class="form-group">
          <input class="form-input" v-model="pwdForm.confirm_password" placeholder="确认新密码" password />
        </view>
        <view style="display: flex; gap: 12px;">
          <button class="submit-btn" @click="handleChangePassword" style="flex: 1;">确认</button>
          <button class="submit-btn submit-btn-cancel" @click="showPasswordDialog = false" style="flex: 1;">取消</button>
        </view>
      </view>
    </view>

    <CustomerTabBar current="profile" />
  </view>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { showToast, showConfirm } from '@/utils/toast'
import api from '@/utils/api'
import CustomerTabBar from '@/components/CustomerTabBar.vue'

const authStore = useAuthStore()

const profile = ref({})
const showPasswordDialog = ref(false)
const pwdForm = ref({ old_password: '', new_password: '', confirm_password: '' })

const currentMonth = computed(() => {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
})

const currentMonthTotal = ref(0)

async function fetchProfile() {
  try {
    profile.value = await api.get('/customer/profile')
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
  if (!pwdForm.value.old_password || !pwdForm.value.new_password) {
    showToast('请填写密码'); return
  }
  if (pwdForm.value.new_password.length < 6) {
    showToast('新密码不能少于6位'); return
  }
  if (pwdForm.value.new_password !== pwdForm.value.confirm_password) {
    showToast('两次密码不一致'); return
  }
  try {
    await api.put('/customer/change-password', {
      old_password: pwdForm.value.old_password,
      new_password: pwdForm.value.new_password
    })
    showToast('密码修改成功，请重新登录')
    authStore.logout()
    uni.reLaunch({ url: '/pages/login/index' })
  } catch (e) { showToast(e.response?.data?.error || '修改失败') }
}

async function handleLogout() {
  try {
    await showConfirm('确认退出', '确定要退出登录吗？')
    authStore.logout()
    uni.reLaunch({ url: '/pages/login/index' })
  } catch (e) { /* 取消 */ }
}

onMounted(() => {
  fetchProfile()
  fetchMonthlySummary()
})
</script>

<style scoped>
.menu-item {
  display: flex; align-items: center; justify-content: space-between;
  background: #fff; border-radius: 8px; padding: 16px; margin-top: 16px;
  font-size: 14px;
}
.logout-btn {
  display: flex; align-items: center; justify-content: center;
  width: 100%; height: 46px; border-radius: 23px; font-size: 16px;
  color: #fff; background: linear-gradient(135deg, #e2231a, #c91623); border: none;
}
.form-group { margin-bottom: 12px; }
.form-input {
  background: #f7f8fa; border-radius: 4px; padding: 12px 14px; font-size: 15px; width: 100%;
  border: none; outline: none; box-sizing: border-box;
}
.submit-btn {
  display: flex; align-items: center; justify-content: center;
  width: 100%; height: 44px; border-radius: 22px; font-size: 15px;
  color: #fff; background: linear-gradient(135deg, #e2231a, #c91623); border: none;
}
.submit-btn-cancel { background: #fff; color: #333; border: 1px solid #ccc; }
.popup-overlay {
  position: fixed; top: 0; left: 0; right: 0; bottom: 0; background: rgba(0,0,0,0.5);
  z-index: 999; display: flex; align-items: center; justify-content: center;
}
.popup-dialog {
  background: #fff; border-radius: 12px; padding: 24px 20px;
  width: calc(100% - 48px); max-width: 360px;
}
</style>
