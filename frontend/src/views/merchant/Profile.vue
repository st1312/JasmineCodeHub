<template>
  <div class="page-content">
    <h3>👤 我的</h3>
    <div class="stat-card" style="margin-top: 16px;">
      <div class="stat-label">当前角色</div>
      <div class="stat-value" style="font-size: 18px;">
        商家管理员 <span class="role-tag role-merchant">merchant</span>
      </div>
    </div>
    <div style="margin-top: 24px;">
      <van-button round block type="danger" @click="handleLogout">退出登录</van-button>
    </div>
  </div>
</template>

<script setup>
import { useRouter } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import { showConfirmDialog } from 'vant'

const router = useRouter()
const authStore = useAuthStore()

async function handleLogout() {
  try {
    await showConfirmDialog({
      title: '确认退出',
      message: '确定要退出登录吗？'
    })
    authStore.logout()
    router.push('/login')
  } catch (e) {
    // 取消
  }
}
</script>
