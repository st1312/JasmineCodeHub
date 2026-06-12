<template>
  <div class="login-page">
    <!-- Logo 区 -->
    <div class="login-header">
      <div class="login-logo">📊</div>
      <h1 class="login-title">记账管家</h1>
      <p class="login-desc">商家客户一体化管理系统</p>
    </div>

    <!-- 表单区 -->
    <div class="login-form">
      <van-form @submit="handleLogin">
        <div class="input-group">
          <van-field
            v-model="form.username"
            name="username"
            placeholder="用户名 / 手机号"
            :rules="[{ required: true, message: '请输入用户名' }]"
            clearable
            autocomplete="username"
          />
          <van-field
            v-model="form.password"
            type="password"
            name="password"
            placeholder="密码"
            :rules="[{ required: true, message: '请输入密码' }]"
            autocomplete="current-password"
          />
        </div>

        <van-button
          class="login-btn"
          round
          block
          native-type="submit"
          :loading="loading"
          loading-text="登录中..."
        >
          登 录
        </van-button>
      </van-form>
    </div>

    <!-- 底部提示 -->
    <div class="login-tips">
      <div>admin / 123456（商家）</div>
      <div>13800138000 / 123456（客户）</div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { showToast } from '../utils/toast'

const router = useRouter()
const authStore = useAuthStore()

const loading = ref(false)
const form = reactive({ username: '', password: '' })

async function handleLogin() {
  if (!form.username || !form.password) return
  loading.value = true
  try {
    const res = await authStore.login(form.username, form.password)
    showToast('登录成功')
    if (res.role === 'merchant') {
      router.push('/merchant/home')
    } else if (res.role === 'customer') {
      router.push('/customer/home')
    }
  } catch (err) {
    const msg = err.response?.data?.error || '登录失败，请检查用户名和密码'
    showToast(msg)
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background: #fff;
}

.login-header {
  padding: 80px 24px 40px;
  text-align: center;
}

.login-logo {
  font-size: 52px;
  margin-bottom: 16px;
}

.login-title {
  font-size: 24px;
  font-weight: 700;
  color: #333;
  letter-spacing: 3px;
}

.login-desc {
  font-size: 13px;
  color: #999;
  margin-top: 8px;
}

.login-form {
  padding: 0 24px;
}

.input-group {
  border-radius: 8px;
  overflow: hidden;
  margin-bottom: 24px;
  background: #f7f8fa;
}

.input-group :deep(.van-field) {
  background: #f7f8fa;
  padding: 14px 16px;
  font-size: 15px;
}

.input-group :deep(.van-field + .van-field) {
  border-top: 1px solid #ebedf0;
}

.login-btn {
  height: 46px;
  font-size: 16px;
  letter-spacing: 4px;
  color: #fff;
  background: linear-gradient(135deg, #e2231a, #c91623);
  border: none;
}

.login-tips {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-end;
  padding: 24px 16px 48px;
  font-size: 12px;
  color: #ccc;
  line-height: 1.8;
}
</style>
