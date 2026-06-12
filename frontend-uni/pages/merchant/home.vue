<template>
  <view class="page-content" style="padding-bottom: 70px;">
    <text class="page-title" style="font-size: 16px; font-weight: 600; margin-bottom: 16px; display: block;">📊 数据概览</text>
    
    <view class="stat-card" @click="goProducts">
      <view class="stat-label">商品总数</view>
      <view class="stat-value">{{ stats.productCount }}</view>
    </view>
    <view class="stat-card" @click="goCustomers">
      <view class="stat-label">客户总数</view>
      <view class="stat-value">{{ stats.customerCount }}</view>
    </view>
    <view class="stat-card">
      <view class="stat-label">未清账单数</view>
      <view class="stat-value" style="color: #fa8c16;">{{ stats.unsettledCount }}</view>
    </view>
    <view class="stat-card" @click="goSuppliers">
      <view class="stat-label">供货商总数</view>
      <view class="stat-value">{{ stats.supplierCount }}</view>
    </view>

    <!-- 快捷入口 -->
    <text style="font-size: 15px; font-weight: 600; margin: 24px 0 12px; display: block;">⚡ 快捷操作</text>
    <view style="display: flex; gap: 8px; flex-wrap: wrap;">
      <view class="quick-item" @click="goProducts">
        <text class="quick-icon">📦</text>
        <text class="quick-text">添加商品</text>
      </view>
      <view class="quick-item" @click="goCustomers">
        <text class="quick-icon">👥</text>
        <text class="quick-text">添加客户</text>
      </view>
      <view class="quick-item" @click="goSuppliers">
        <text class="quick-icon">🚚</text>
        <text class="quick-text">添加供货商</text>
      </view>
    </view>

    <MerchantTabBar current="home" />
  </view>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import api from '@/utils/api'
import MerchantTabBar from '@/components/MerchantTabBar.vue'

const stats = ref({
  productCount: 0,
  customerCount: 0,
  unsettledCount: 0,
  supplierCount: 0
})

async function fetchStats() {
  try {
    const [products, customers, transactions, suppliers] = await Promise.all([
      api.get('/products', { params: { page: 1, page_size: 1 } }),
      api.get('/customers', { params: { page: 1, page_size: 1 } }),
      api.get('/transactions', { params: { settled: false, page: 1, page_size: 1 } }),
      api.get('/suppliers', { params: { page: 1, page_size: 1 } })
    ])
    stats.value = {
      productCount: products.total || 0,
      customerCount: customers.total || 0,
      unsettledCount: transactions.total || 0,
      supplierCount: suppliers.total || 0
    }
  } catch (e) { /* ignore */ }
}

function goProducts() { uni.reLaunch({ url: '/pages/merchant/products' }) }
function goCustomers() { uni.reLaunch({ url: '/pages/merchant/customers' }) }
function goSuppliers() { uni.reLaunch({ url: '/pages/merchant/suppliers' }) }

onMounted(fetchStats)
</script>

<style scoped>
.quick-item {
  flex: 1;
  min-width: 30%;
  background: #fff;
  border-radius: 8px;
  padding: 20px 12px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
}
.quick-icon {
  font-size: 28px;
}
.quick-text {
  font-size: 13px;
  color: #333;
}
</style>
