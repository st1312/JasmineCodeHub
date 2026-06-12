<template>
  <view class="page-content" style="padding-bottom: 70px;">
    <text style="font-size: 16px; font-weight: 600;">👤 我的</text>

    <view class="stat-card" style="margin-top: 16px;">
      <view class="stat-label">当前角色</view>
      <view style="font-size: 18px; font-weight: 600;">
        <text>商家管理员 </text>
        <text class="role-tag role-merchant">merchant</text>
      </view>
    </view>

    <view style="margin-top: 24px;">
      <button class="logout-btn" @click="handleLogout">退出登录</button>
    </view>

    <MerchantTabBar current="profile" />
  </view>
</template>

<script setup>
import { useAuthStore } from '@/stores/auth'
import { showConfirm } from '@/utils/toast'
import MerchantTabBar from '@/components/MerchantTabBar.vue'

const authStore = useAuthStore()

async function handleLogout() {
  try {
    await showConfirm('确认退出', '确定要退出登录吗？')
    authStore.logout()
    uni.reLaunch({ url: '/pages/login/index' })
  } catch (e) { /* 取消 */ }
}
</script>

<style scoped>
.logout-btn {
  display: flex; align-items: center; justify-content: center;
  width: 100%; height: 46px; border-radius: 23px; font-size: 16px;
  color: #fff; background: linear-gradient(135deg, #e2231a, #c91623); border: none;
}
</style>
