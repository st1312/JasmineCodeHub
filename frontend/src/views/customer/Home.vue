<template>
  <div class="page-content">
    <h3 style="margin-bottom: 12px;">📋 我的账单</h3>

    <!-- 当月消费概览 -->
    <div class="stat-card" v-if="currentMonthTotal > 0">
      <div class="stat-label">当月累计消费（{{ currentMonth }}）</div>
      <div class="stat-value amount-expense">¥{{ currentMonthTotal.toFixed(2) }}</div>
    </div>

    <!-- 月度统计折线图（简易柱状） -->
    <div class="stat-card" v-if="monthlySummary.length > 0">
      <div class="stat-label">最近12个月消费趋势</div>
      <div style="display: flex; align-items: flex-end; gap: 4px; height: 100px; padding: 8px 0;">
        <div v-for="(m, i) in monthlySummaryReversed" :key="m.month"
          style="flex: 1; display: flex; flex-direction: column; align-items: center;">
          <div style="font-size: 11px; font-weight: bold; color: #323233;">
            ¥{{ formatK(m.total_amount) }}
          </div>
          <div :style="{
            width: '100%', maxWidth: '40px',
            height: Math.max(4, (m.total_amount / maxAmount) * 70) + 'px',
            background: m.month === currentMonth ? '#333' : '#c91623',
            borderRadius: '4px 4px 0 0', transition: 'height 0.3s'
          }"></div>
          <div style="font-size: 10px; color: #969799; margin-top: 4px;">
            {{ m.month.slice(5) }}月
          </div>
        </div>
      </div>
    </div>

    <!-- 标签切换 -->
    <van-tabs v-model:active="tabActive" @change="onTabChange" style="margin-top: 8px;">
      <van-tab title="未清账单">
        <template v-if="unsettledList.length === 0 && !loading">
          <div class="empty-state"><div class="empty-icon">✅</div><p>暂无未清账单</p></div>
        </template>
        <van-cell v-for="t in unsettledList" :key="t.id" size="large"
          :title="t.product?.name || '商品'">
          <template #label>
            <div style="font-size: 12px;">
              数量：{{ t.quantity }} × ¥{{ t.unit_price?.toFixed(2) }}
              <br />{{ formatTime(t.created_at) }}
              <span v-if="t.note"> | {{ t.note }}</span>
            </div>
          </template>
          <template #value>
            <span class="amount amount-expense" style="font-size: 16px;">
              ¥{{ t.total_amount?.toFixed(2) }}
            </span>
            <br /><span class="settled-tag settled-no">未清</span>
          </template>
        </van-cell>
      </van-tab>

      <van-tab title="以往账单">
        <template v-if="settledList.length === 0 && !loading">
          <div class="empty-state"><div class="empty-icon">📋</div><p>暂无已清账单</p></div>
        </template>
        <van-cell v-for="t in settledList" :key="t.id" size="large"
          :title="t.product?.name || '商品'">
          <template #label>
            <div style="font-size: 12px;">
              数量：{{ t.quantity }} × ¥{{ t.unit_price?.toFixed(2) }}
              <br />{{ formatTime(t.created_at) }} | 清账于 {{ formatTime(t.settled_at) }}
            </div>
          </template>
          <template #value>
            <span class="amount amount-expense" style="font-size: 16px;">
              ¥{{ t.total_amount?.toFixed(2) }}
            </span>
            <br /><span class="settled-tag settled-yes">已清</span>
          </template>
        </van-cell>
      </van-tab>
    </van-tabs>

    <div v-if="unsettledList.length > 0" style="text-align: right; padding: 12px 0; font-size: 14px;">
      未清总额：<span class="amount amount-expense" style="font-size: 18px;">¥{{ unsettledTotal.toFixed(2) }}</span>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { showToast } from '../../utils/toast'
import api from '../../utils/api'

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
  return new Date(t).toLocaleString('zh-CN', {
    month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit'
  })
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
  } catch (e) {
    showToast('加载账单失败')
  } finally {
    loading.value = false
  }
}

async function fetchMonthlySummary() {
  try {
    const res = await api.get('/customer/monthly-summary')
    monthlySummary.value = res || []
  } catch (e) { /* ignore */ }
}

function onTabChange() { /* tabs trigger re-render via v-if */ }

onMounted(() => {
  fetchBills()
  fetchMonthlySummary()
})
</script>
