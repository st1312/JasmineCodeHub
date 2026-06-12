<template>
  <div class="page-content">
    <h2 style="margin-bottom: 16px;">📊 数据概览</h2>
    <div class="stat-card" @click="$router.push('/merchant/products')">
      <div class="stat-label">商品总数</div>
      <div class="stat-value">{{ stats.productCount }}</div>
    </div>
    <div class="stat-card" @click="$router.push('/merchant/customers')">
      <div class="stat-label">客户总数</div>
      <div class="stat-value">{{ stats.customerCount }}</div>
    </div>
    <div class="stat-card">
      <div class="stat-label">未清账单数</div>
      <div class="stat-value" style="color: #fa8c16;">{{ stats.unsettledCount }}</div>
    </div>
    <div class="stat-card" @click="$router.push('/merchant/suppliers')">
      <div class="stat-label">供货商总数</div>
      <div class="stat-value">{{ stats.supplierCount }}</div>
    </div>

    <!-- 快速入口 -->
    <h3 style="margin: 24px 0 12px;">⚡ 快捷操作</h3>
    <van-grid :column-num="3" clickable>
      <van-grid-item icon="add-o" text="添加商品" @click="$router.push('/merchant/products')" />
      <van-grid-item icon="friends-o" text="添加客户" @click="$router.push('/merchant/customers')" />
      <van-grid-item icon="logistics" text="添加供货商" @click="$router.push('/merchant/suppliers')" />
    </van-grid>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import api from '../../utils/api'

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
  } catch (e) {
    // 后端尚未实现时保持默认 0
  }
}

onMounted(fetchStats)
</script>
