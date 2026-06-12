<template>
  <div style="height: 100%; display: flex; flex-direction: column;">
    <router-view />
    <van-tabbar v-model="active" route>
      <van-tabbar-item icon="bill-o" to="/customer/home">我的账单</van-tabbar-item>
      <van-tabbar-item icon="user-o" to="/customer/profile">我的</van-tabbar-item>
    </van-tabbar>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()
const active = ref(0)

const tabMap = { CustomerHome: 0, CustomerProfile: 1 }

watch(() => route.name, (name) => {
  if (tabMap[name] !== undefined) active.value = tabMap[name]
}, { immediate: true })
</script>
