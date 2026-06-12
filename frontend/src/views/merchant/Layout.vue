<template>
  <div style="height: 100%; display: flex; flex-direction: column;">
    <router-view />
    <van-tabbar v-model="active" route>
      <van-tabbar-item icon="home-o" to="/merchant/home">首页</van-tabbar-item>
      <van-tabbar-item icon="shop-o" to="/merchant/products">商品</van-tabbar-item>
      <van-tabbar-item icon="friends-o" to="/merchant/customers">客户</van-tabbar-item>
      <van-tabbar-item icon="logistics" to="/merchant/suppliers">供货商</van-tabbar-item>
      <van-tabbar-item icon="user-o" to="/merchant/profile">我的</van-tabbar-item>
    </van-tabbar>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()
const active = ref(0)

const tabMap = {
  MerchantHome: 0, Products: 1, Customers: 2, CustomerDetail: 2,
  Suppliers: 3, SupplierDetail: 3, MerchantProfile: 4
}

watch(() => route.name, (name) => {
  if (tabMap[name] !== undefined) active.value = tabMap[name]
}, { immediate: true })
</script>
