<template>
  <view class="page">
    <view class="box">
      <text class="title">记账管家</text>
      <text class="desc">商家客户一体化管理系统</text>
    </view>

    <view class="form">
      <input class="field" v-model="username" placeholder="用户名 / 手机号" @click="log('click', $event)" @focus="log('focus', $event)" />
      <view class="debug-val">username = "{{ username }}"</view>

      <input class="field" v-model="password" placeholder="密码" password @click="log('click', $event)" @focus="log('focus', $event)" />
      <view class="debug-val">password = "{{ password }}"</view>

      <button class="btn" :disabled="loading" @click="doLogin">
        {{ loading ? '登录中...' : '登 录' }}
      </button>
    </view>

    <view class="tips">
      <text>admin / 123456（商家）</text>
      <text>13800138000 / 123456（客户）</text>
    </view>
  </view>
</template>

<script setup>
import { ref } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { showToast } from '@/utils/toast'

const authStore = useAuthStore()
const loading = ref(false)
const username = ref('admin')
const password = ref('123456')

function log(label, e) {
  console.log('[login] ' + label, e.type, !!e.target)
}

async function doLogin() {
  if (!username.value || !password.value) {
    showToast('请输入用户名和密码')
    return
  }
  loading.value = true
  try {
    const res = await authStore.login(username.value, password.value)
    showToast('登录成功')
    if (res.role === 'merchant') {
      uni.reLaunch({ url: '/pages/merchant/home' })
    } else {
      uni.reLaunch({ url: '/pages/customer/home' })
    }
  } catch (err) {
    showToast(err.response?.data?.error || '登录失败')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  min-height: 100vh;
  background: #fff;
  padding: 0 32px;
}
.box {
  text-align: center;
  padding: 100px 0 50px;
}
.title {
  font-size: 26px;
  font-weight: bold;
  color: #333;
}
.desc {
  display: block;
  margin-top: 10px;
  font-size: 14px;
  color: #999;
}
.field {
  display: block;
  width: 100%;
  height: 48px;
  padding: 0 16px;
  margin-bottom: 16px;
  border: 1px solid #ddd;
  border-radius: 8px;
  background: #fff;
  font-size: 16px;
  box-sizing: border-box;
  color: #333;
}
.debug-val {
  font-size: 12px;
  color: #999;
  margin: -8px 0 16px;
  padding-left: 4px;
}
.btn {
  width: 100%;
  height: 46px;
  border: none;
  border-radius: 23px;
  background: linear-gradient(135deg, #e2231a, #c91623);
  color: #fff;
  font-size: 16px;
  letter-spacing: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
}
.tips {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-end;
  padding-bottom: 40px;
  font-size: 12px;
  color: #ccc;
  line-height: 2;
}
</style>
