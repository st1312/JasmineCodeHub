<template>
  <view class="page-content" style="padding-bottom: 70px;">
    <text style="font-size: 16px; font-weight: 600; margin-bottom: 12px; display: block;">📋 我的账单</text>

    <!-- 当月消费概览 -->
    <view class="stat-card" v-if="currentMonthTotal > 0">
      <view class="stat-label">当月累计消费（{{ currentMonth }}）</view>
      <view class="stat-value amount-expense">¥{{ currentMonthTotal.toFixed(2) }}</view>
    </view>

    <!-- 月度统计柱状图 -->
    <view class="stat-card" v-if="monthlySummary.length > 0">
      <view class="stat-label">最近12个月消费趋势</view>
      <view class="chart-container">
        <view v-for="(m, i) in monthlySummaryReversed" :key="m.month" class="chart-bar-col">
          <text class="chart-label-y">¥{{ formatK(m.total_amount) }}</text>
          <view
            class="chart-bar"
            :style="{
              height: Math.max(4, (m.total_amount / maxAmount) * 70) + 'px',
              background: m.month === currentMonth ? '#333' : '#c91623'
            }"
          ></view>
          <text class="chart-label-x">{{ m.month.slice(5) }}月</text>
        </view>
      </view>
    </view>

    <!-- Tab切换 -->
    <view class="tabs" style="margin-top: 8px;">
      <view class="tab" :class="{ active: tabActive === 0 }" @click="tabActive = 0">未清账单</view>
      <view class="tab" :class="{ active: tabActive === 1 }" @click="tabActive = 1">以往账单</view>
    </view>

    <view v-if="tabActive === 0">
      <view v-if="unsettledList.length === 0 && !loading" class="empty-state">
        <view class="empty-icon">✅</view>
        <text>暂无未清账单</text>
      </view>
      <view v-for="t in unsettledList" :key="t.id" class="bill-item">
        <view class="bill-left">
          <text class="bill-title">{{ t.product?.name || '商品' }}</text>
          <text class="bill-meta">数量：{{ t.quantity }} × ¥{{ t.unit_price?.toFixed(2) }}</text>
          <text class="bill-meta">{{ formatTime(t.created_at) }}{{ t.note ? ' | ' + t.note : '' }}</text>
        </view>
        <view class="bill-right">
          <text class="amount amount-expense">¥{{ t.total_amount?.toFixed(2) }}</text>
          <text class="settled-tag settled-no">未清</text>
        </view>
      </view>
    </view>

    <view v-if="tabActive === 1">
      <view v-if="settledList.length === 0 && !loading" class="empty-state">
        <view class="empty-icon">📋</view>
        <text>暂无已清账单</text>
      </view>
      <view v-for="t in settledList" :key="t.id" class="bill-item">
        <view class="bill-left">
          <text class="bill-title">{{ t.product?.name || '商品' }}</text>
          <text class="bill-meta">数量：{{ t.quantity }} × ¥{{ t.unit_price?.toFixed(2) }}</text>
          <text class="bill-meta">{{ formatTime(t.created_at) }} | 清账于 {{ formatTime(t.settled_at) }}</text>
        </view>
        <view class="bill-right">
          <text class="amount amount-expense">¥{{ t.total_amount?.toFixed(2) }}</text>
          <text class="settled-tag settled-yes">已清</text>
        </view>
      </view>
    </view>

    <view v-if="unsettledList.length > 0" style="text-align: right; padding: 12px 0; font-size: 14px;">
      未清总额：<text class="amount amount-expense" style="font-size: 18px;">¥{{ unsettledTotal.toFixed(2) }}</text>
    </view>

    <CustomerTabBar current="home" />
  </view>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { onPullDownRefresh } from '@dcloudio/uni-app'
import api from '@/utils/api'
import { showToast } from '@/utils/toast'
import CustomerTabBar from '@/components/CustomerTabBar.vue'

const tabActive = ref(0)
const loading = ref(false)
const unsettledList = ref([])
const settledList = ref([])
const monthlySummary = ref([])

const currentMonth = computed(() => {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
})

const unsettledTotal = computed(() =>
  unsettledList.value.reduce((s, t) => s + (t.total_amount || 0), 0)
)

const currentMonthTotal = computed(() => {
  const m = monthlySummary.value.find(s => s.month === currentMonth.value)
  return m ? m.total_amount : 0
})

const monthlySummaryReversed = computed(() => [...monthlySummary.value].reverse())

const maxAmount = computed(() => {
  return Math.max(1, ...monthlySummary.value.map(m => m.total_amount))
})

function formatK(val) {
  if (!val) return '0'
  if (val >= 10000) return (val / 10000).toFixed(1) + 'w'
  if (val >= 1000) return (val / 1000).toFixed(1) + 'k'
  return val.toFixed(0)
}

function formatTime(t) {
  if (!t) return '-'
  const d = new Date(t)
  return `${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')} ${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
}

async function fetchBills() {
  loading.value = true
  try {
    const [unsettled, settled] = await Promise.all([
      api.get('/customer/transactions', { params: { settled: false } }),
      api.get('/customer/transactions', { params: { settled: true, page_size: 50 } })
    ])
    unsettledList.value = unsettled.data || []
    settledList.value = settled.data || []
  } catch (e) { showToast('加载账单失败') }
  finally { loading.value = false }
}

async function fetchMonthlySummary() {
  try {
    const res = await api.get('/customer/monthly-summary')
    monthlySummary.value = res || []
  } catch (e) { /* ignore */ }
}

onMounted(() => {
  fetchBills()
  fetchMonthlySummary()
})

// 下拉刷新
onPullDownRefresh(() => {
  fetchBills()
  fetchMonthlySummary()
  uni.stopPullDownRefresh()
})
</script>

<style scoped>
.tabs { display: flex; background: #fff; border-radius: 8px; margin-bottom: 8px; overflow: hidden; }
.tab { flex: 1; text-align: center; padding: 12px; font-size: 14px; color: #969799; }
.tab.active { color: #c91623; font-weight: 600; border-bottom: 2px solid #c91623; }
.bill-item {
  display: flex; justify-content: space-between; background: #fff;
  padding: 14px 16px; margin-bottom: 6px; border-radius: 8px;
}
.bill-left { flex: 1; }
.bill-title { font-size: 15px; font-weight: 500; }
.bill-meta { display: block; font-size: 12px; color: #969799; margin-top: 2px; }
.bill-right { text-align: right; flex-shrink: 0; margin-left: 8px; }
.chart-container {
  display: flex; align-items: flex-end; gap: 4px; height: 100px; padding: 8px 0;
}
.chart-bar-col {
  flex: 1; display: flex; flex-direction: column; align-items: center;
}
.chart-label-y { font-size: 11px; font-weight: bold; color: #323233; }
.chart-bar {
  width: 100%; max-width: 40px; border-radius: 4px 4px 0 0; transition: height 0.3s;
}
.chart-label-x { font-size: 10px; color: #969799; margin-top: 4px; }
</style>
