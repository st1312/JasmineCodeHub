<template>
  <view class="page-content-no-tab">
    <view class="nav-bar">
      <text class="nav-back" @click="goBack">‹ 返回</text>
      <text class="nav-title">客户详情</text>
      <view style="width: 40px;"></view>
    </view>

    <!-- 客户信息 -->
    <view class="stat-card" v-if="customer.name">
      <view style="display: flex; align-items: center; justify-content: space-between;">
        <view>
          <text style="font-size: 18px; font-weight: bold;">{{ customer.name }}</text>
          <view style="font-size: 13px; color: #969799; margin-top: 4px;">
            <text>📱 {{ customer.phone }}</text>
          </view>
          <view style="font-size: 13px; color: #969799;">
            <text>📍 {{ customer.address || '未填写' }}</text>
          </view>
        </view>
        <view>
          <text v-if="hasAccount" class="role-tag role-customer">已开通登录</text>
          <button v-else class="mini-btn mini-btn-primary" @click="showCreateAccount">开通登录</button>
        </view>
      </view>
      <view style="text-align: right; margin-top: 8px;">
        <button class="mini-btn" style="border-color: #c91623; color: #c91623;" @click="showEditCustomer">编辑信息</button>
      </view>
    </view>

    <!-- 操作按钮 -->
    <button class="action-btn" @click="showAddTransaction">添加交易记录</button>
    <button class="action-btn action-btn-warning" v-if="unsettledList.length > 0" @click="handleBatchSettle">
      一键清账（{{ unsettledList.length }}笔未清）
    </button>
    <button class="action-btn action-btn-success" @click="handleExport">
      导出账单 Excel
    </button>

    <!-- 月度统计 -->
    <view class="stat-card" v-if="monthlySummary.length > 0">
      <view class="stat-label">最近12个月消费统计</view>
      <view v-for="m in monthlySummary.slice(0, 6)" :key="m.month" class="month-row">
        <text>{{ m.month }}</text>
        <text class="amount">{{ m.total_amount?.toFixed(2) || '0.00' }} 元（{{ m.count }}笔）</text>
      </view>
    </view>

    <!-- Tab切换 -->
    <view class="tabs">
      <view class="tab" :class="{ active: tabActive === 0 }" @click="tabActive = 0; fetchTransactions()">未清账单</view>
      <view class="tab" :class="{ active: tabActive === 1 }" @click="tabActive = 1; fetchTransactions()">以往账单</view>
    </view>

    <view v-if="tabActive === 0">
      <view v-if="unsettledList.length === 0 && !loading" class="empty-state">
        <view class="empty-icon">✅</view>
        <text>暂无未清账单</text>
      </view>
      <view v-for="t in unsettledList" :key="t.id" class="trans-item">
        <view class="trans-left">
          <text class="trans-title">{{ getProductName(t) }}</text>
          <text class="trans-meta">数量：{{ t.quantity }} × ¥{{ t.unit_price?.toFixed(2) }}</text>
          <text class="trans-meta">{{ formatTime(t.created_at) }}{{ t.note ? ' | ' + t.note : '' }}</text>
        </view>
        <view class="trans-right">
          <text class="amount amount-expense" style="font-size: 16px;">¥{{ t.total_amount?.toFixed(2) }}</text>
          <text class="settled-tag settled-no">未清</text>
          <view style="display: flex; gap: 4px; margin-top: 4px;">
            <text class="tag-sm tag-primary" @click="handleSettle(t)">清账</text>
            <text class="tag-sm tag-danger" @click="handleDeleteTransaction(t)">删除</text>
          </view>
        </view>
      </view>
    </view>

    <view v-if="tabActive === 1">
      <view v-if="settledList.length === 0 && !loading" class="empty-state">
        <view class="empty-icon">📋</view>
        <text>暂无已清账单</text>
      </view>
      <view v-for="t in settledList" :key="t.id" class="trans-item">
        <view class="trans-left">
          <text class="trans-title">{{ getProductName(t) }}</text>
          <text class="trans-meta">数量：{{ t.quantity }} × ¥{{ t.unit_price?.toFixed(2) }}</text>
          <text class="trans-meta">{{ formatTime(t.created_at) }} | 清账于 {{ formatTime(t.settled_at) }}</text>
        </view>
        <view class="trans-right">
          <text class="amount amount-expense" style="font-size: 16px;">¥{{ t.total_amount?.toFixed(2) }}</text>
          <text class="settled-tag settled-yes">已清</text>
          <view style="display: flex; gap: 4px; margin-top: 4px;">
            <text class="tag-sm tag-warning" @click="handleUnsettle(t)">还原</text>
            <text class="tag-sm tag-danger" @click="handleDeleteTransaction(t)">删除</text>
          </view>
        </view>
      </view>
      <view v-if="settledList.length > 0" class="total-row">
        <text>以往总消费：<text class="amount" style="font-size: 18px; color: #333;">¥{{ settledTotal.toFixed(2) }}</text></text>
      </view>
    </view>

    <view v-if="unsettledList.length > 0" class="total-row">
      <text>未清总额：<text class="amount amount-expense" style="font-size: 18px;">¥{{ unsettledTotal.toFixed(2) }}</text></text>
    </view>

    <!-- 添加交易弹窗 -->
    <view class="popup-overlay" v-if="transDialogVisible" @click="transDialogVisible = false">
      <view class="popup-content" style="height: 75%;" @click.stop>
        <view style="display: flex; flex-direction: column; height: 100%;">
          <view style="padding: 16px; flex-shrink: 0;">
            <text style="font-size: 16px; font-weight: 600; display: block; margin-bottom: 12px;">添加账单</text>
            <input class="form-input" v-model="transNote" placeholder="账单备注（如：今日送货）" />
          </view>

          <scroll-view scroll-y style="flex: 1; padding: 0 16px;">
            <view v-for="(item, index) in transItems" :key="index" class="trans-form-item">
              <view style="display: flex; align-items: center; justify-content: space-between; margin-bottom: 8px;">
                <text style="font-size: 13px; color: #999;">商品 {{ index + 1 }}</text>
                <text style="color: #999; font-size: 16px; padding: 4px;" @click="removeTransItem(index)">✕</text>
              </view>
              <input class="form-input" v-model="item.product_name" placeholder="商品名称" style="margin-bottom: 8px;" />
              <view style="display: flex; gap: 8px;">
                <input class="form-input" v-model="item.quantity" placeholder="数量" type="number" style="flex: 1;" />
                <input class="form-input" v-model="item.unit_price" placeholder="单价" type="number" style="flex: 1;" />
              </view>
              <view v-if="item.quantity && item.unit_price" style="text-align: right; font-size: 13px; color: #c91623; margin-top: 4px;">
                小计：¥{{ (item.quantity * item.unit_price).toFixed(2) }}
              </view>
            </view>

            <button class="mini-btn mini-btn-primary" style="width: 100%; margin-bottom: 8px;" @click="addTransItem">添加商品</button>
          </scroll-view>

          <view class="popup-footer">
            <view v-if="grandTotal > 0" style="text-align: right; margin-bottom: 12px;">
              <text>合计：<text class="amount" style="color: #c91623; font-size: 22px;">¥{{ grandTotal.toFixed(2) }}</text></text>
            </view>
            <button class="submit-btn" :disabled="transItems.length === 0 || transSubmitting" @click="handleBatchAddTransaction">
              {{ transSubmitting ? '提交中...' : '确认添加（' + transItems.length + '项）' }}
            </button>
          </view>
        </view>
      </view>
    </view>

    <!-- 编辑客户弹窗 -->
    <view class="popup-overlay" v-if="editDialogVisible" @click="editDialogVisible = false">
      <view class="popup-content" style="height: 55%;" @click.stop>
        <scroll-view scroll-y style="height: 100%; padding: 16px;">
          <text style="font-size: 16px; font-weight: 600; margin-bottom: 16px; display: block;">编辑客户信息</text>
          <form @submit="handleEditCustomer">
            <view class="form-group">
              <input class="form-input" v-model="editForm.name" placeholder="姓名" />
            </view>
            <view class="form-group">
              <input class="form-input" v-model="editForm.phone" placeholder="手机号" />
            </view>
            <view class="form-group">
              <input class="form-input" v-model="editForm.address" placeholder="地址" />
            </view>
            <button class="submit-btn" form-type="submit" :loading="editSubmitting">保存</button>
          </form>
        </scroll-view>
      </view>
    </view>

    <!-- 开通登录账号弹窗 -->
    <view class="popup-overlay" v-if="accountDialogVisible" @click="accountDialogVisible = false">
      <view class="popup-dialog" @click.stop>
        <text style="font-size: 16px; font-weight: 600; margin-bottom: 12px; display: block;">开通登录账号</text>
        <input class="form-input" v-model="accountPassword" placeholder="请设置登录密码" password />
        <view style="display: flex; gap: 12px; margin-top: 16px;">
          <button class="submit-btn" @click="handleCreateAccount" style="flex: 1;">确认开通</button>
          <button class="submit-btn submit-btn-cancel" @click="accountDialogVisible = false" style="flex: 1;">取消</button>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import api from '@/utils/api'
import { showToast, showConfirm } from '@/utils/toast'

const customerId = ref(null)
const customer = ref({})
const hasAccount = ref(false)
const tabActive = ref(0)
const loading = ref(false)

const unsettledList = ref([])
const settledList = ref([])
const monthlySummary = ref([])

const unsettledTotal = computed(() =>
  unsettledList.value.reduce((sum, t) => sum + (t.total_amount || 0), 0)
)
const settledTotal = computed(() =>
  settledList.value.reduce((sum, t) => sum + (t.total_amount || 0), 0)
)

function formatTime(t) {
  if (!t) return '-'
  const d = new Date(t)
  const MM = String(d.getMonth() + 1).padStart(2, '0')
  const DD = String(d.getDate()).padStart(2, '0')
  const hh = String(d.getHours()).padStart(2, '0')
  const mm = String(d.getMinutes()).padStart(2, '0')
  return `${MM}-${DD} ${hh}:${mm}`
}

function getProductName(t) {
  if (t.product?.name) return t.product.name
  if (t.note) return t.note.split(' ')[0]
  return '交易#' + t.id
}

function goBack() { uni.navigateBack() }

async function fetchCustomer() {
  try {
    const res = await api.get(`/customers/${customerId.value}`)
    customer.value = res.customer
    hasAccount.value = res.has_account
  } catch (e) { showToast('加载客户信息失败') }
}

async function fetchMonthlySummary() {
  try {
    const res = await api.get(`/customers/${customerId.value}/monthly-summary`)
    monthlySummary.value = res || []
  } catch (e) { /* ignore */ }
}

async function fetchTransactions() {
  loading.value = true
  try {
    const [unsettled, settled] = await Promise.all([
      api.get('/transactions', { params: { customer_id: customerId.value, settled: false } }),
      api.get('/transactions', { params: { customer_id: customerId.value, settled: true, page_size: 50 } })
    ])
    unsettledList.value = unsettled.data || []
    settledList.value = settled.data || []
  } catch (e) { showToast('加载交易记录失败') }
  finally { loading.value = false }
}

// --- 编辑客户 ---
const editDialogVisible = ref(false)
const editSubmitting = ref(false)
const editForm = ref({ name: '', phone: '', address: '' })
function showEditCustomer() {
  editForm.value = { name: customer.value.name, phone: customer.value.phone, address: customer.value.address || '' }
  editDialogVisible.value = true
}
async function handleEditCustomer() {
  editSubmitting.value = true
  try {
    await api.put(`/customers/${customerId.value}`, editForm.value)
    showToast('保存成功')
    editDialogVisible.value = false
    fetchCustomer()
  } catch (e) { showToast(e.response?.data?.error || '保存失败') }
  finally { editSubmitting.value = false }
}

// --- 开通账号 ---
const accountDialogVisible = ref(false)
const accountPassword = ref('')
function showCreateAccount() { accountPassword.value = ''; accountDialogVisible.value = true }
async function handleCreateAccount() {
  if (!accountPassword.value) { showToast('请输入密码'); return }
  try {
    await api.post(`/customers/${customerId.value}/create-account`, { password: accountPassword.value })
    showToast('登录账号已开通')
    hasAccount.value = true
    accountDialogVisible.value = false
  } catch (e) { showToast(e.response?.data?.error || '开通失败') }
}

// --- 添加交易 ---
const transDialogVisible = ref(false)
const transSubmitting = ref(false)
const transNote = ref('')
const transItems = ref([])

const grandTotal = computed(() =>
  transItems.value.reduce((s, item) => s + ((item.quantity || 0) * (item.unit_price || 0)), 0)
)

function newTransItem() { return { product_name: '', quantity: 1, unit_price: 0 } }
function addTransItem() { transItems.value.push(newTransItem()) }
function removeTransItem(index) { transItems.value.splice(index, 1) }
function showAddTransaction() {
  transNote.value = ''
  transItems.value = [newTransItem()]
  transDialogVisible.value = true
}

async function handleBatchAddTransaction() {
  const validItems = transItems.value.filter(item => item.quantity > 0 && item.unit_price > 0)
  if (validItems.length === 0) { showToast('请填写数量和单价'); return }
  transSubmitting.value = true
  try {
    for (const item of validItems) {
      await api.post('/transactions', {
        customer_id: Number(customerId.value),
        quantity: Number(item.quantity),
        unit_price: Number(item.unit_price),
        note: `${item.product_name} ${transNote.value}`.trim()
      })
    }
    showToast(`已添加 ${validItems.length} 笔交易`)
    transDialogVisible.value = false
    fetchTransactions()
    fetchMonthlySummary()
  } catch (e) { showToast(e.response?.data?.error || '添加失败') }
  finally { transSubmitting.value = false }
}

// --- 导出 ---
async function handleExport() {
  try {
    const filePath = await api.download(`/transactions/export?customer_id=${customerId.value}`)
    uni.openDocument({ filePath, showMenu: true })
    showToast('导出成功')
  } catch (e) { showToast('导出失败') }
}

// --- 清账/还原/删除 ---
async function handleSettle(t) {
  try {
    await showConfirm('确认清账', `确定要清账（¥${t.total_amount?.toFixed(2)}）吗？`)
    await api.put(`/transactions/${t.id}/settle`)
    showToast('已清账')
    fetchTransactions()
    fetchMonthlySummary()
  } catch (e) { /* 取消 */ }
}
async function handleUnsettle(t) {
  try {
    await showConfirm('确认还原', `确定还原（¥${t.total_amount?.toFixed(2)}）吗？`)
    await api.put(`/transactions/${t.id}/unsettle`)
    showToast('已还原')
    fetchTransactions()
    fetchMonthlySummary()
  } catch (e) { /* 取消 */ }
}
async function handleDeleteTransaction(t) {
  try {
    await showConfirm('确认删除', `确定删除（¥${t.total_amount?.toFixed(2)}）吗？`)
    await api.delete(`/transactions/${t.id}`)
    showToast('已删除')
    fetchTransactions()
    fetchMonthlySummary()
  } catch (e) { /* 取消 */ }
}
async function handleBatchSettle() {
  try {
    await showConfirm('一键清账', `确定将 ${unsettledList.value?.length || 0} 笔未清账单全部清账吗？`)
    await api.post('/transactions/batch-settle', { customer_id: Number(customerId.value) })
    showToast('批量清账完成')
    fetchTransactions()
    fetchMonthlySummary()
  } catch (e) { /* 取消 */ }
}

onLoad((options) => {
  customerId.value = options.id
  fetchCustomer()
  fetchTransactions()
  fetchMonthlySummary()
})
</script>

<style scoped>
.nav-bar {
  display: flex; align-items: center; justify-content: space-between;
  padding: 12px 16px; background: #fff; position: sticky; top: 0; z-index: 10;
}
.nav-back { font-size: 16px; color: #c91623; padding: 4px 8px; }
.nav-title { font-size: 16px; font-weight: 600; }
.action-btn {
  display: flex; align-items: center; justify-content: center;
  width: 100%; padding: 12px; margin-bottom: 8px; border-radius: 8px;
  font-size: 14px; color: #fff; background: #c91623; border: none;
}
.action-btn-warning { background: #fa8c16; color: #fff; border: 1px solid #fa8c16; }
.action-btn-success { background: #fff; color: #07c160; border: 1px solid #07c160; }
.tabs { display: flex; background: #fff; border-radius: 8px; margin-bottom: 8px; overflow: hidden; }
.tab { flex: 1; text-align: center; padding: 12px; font-size: 14px; color: #969799; }
.tab.active { color: #c91623; font-weight: 600; border-bottom: 2px solid #c91623; }
.trans-item {
  display: flex; justify-content: space-between; background: #fff;
  padding: 14px 16px; margin-bottom: 6px; border-radius: 8px;
}
.trans-left { flex: 1; }
.trans-title { font-size: 15px; font-weight: 500; }
.trans-meta { display: block; font-size: 12px; color: #969799; margin-top: 2px; }
.trans-right { text-align: right; flex-shrink: 0; margin-left: 8px; }
.month-row {
  display: flex; justify-content: space-between; padding: 4px 0; font-size: 13px;
}
.total-row { text-align: right; padding: 12px 0; font-size: 14px; }
.tag-sm { font-size: 11px; padding: 2px 8px; border-radius: 10px; border: 1px solid; }
.tag-primary { color: #c91623; border-color: #c91623; }
.tag-danger { color: #ee0a24; border-color: #ee0a24; }
.tag-warning { color: #fa8c16; border-color: #fa8c16; }
.mini-btn {
  display: inline-flex; align-items: center; justify-content: center;
  padding: 4px 10px; font-size: 12px; border: 1px solid #ccc; border-radius: 4px;
  background: #fff; color: #333;
}
.mini-btn-primary { color: #fff; background: #c91623; border-color: #c91623; }
.form-group { margin-bottom: 12px; }
.form-input {
  background: #f7f8fa; border-radius: 4px; padding: 12px 14px; font-size: 15px; width: 100%;
  border: none; outline: none; box-sizing: border-box;
}
.submit-btn {
  display: flex; align-items: center; justify-content: center;
  width: 100%; height: 44px; border-radius: 22px; font-size: 15px;
  color: #fff; background: linear-gradient(135deg, #e2231a, #c91623); border: none;
}
.submit-btn-cancel { background: #fff; color: #333; border: 1px solid #ccc; }
.popup-overlay {
  position: fixed; top: 0; left: 0; right: 0; bottom: 0; background: rgba(0,0,0,0.5);
  z-index: 999; display: flex; align-items: flex-end;
}
.popup-content { background: #fff; border-radius: 16px 16px 0 0; width: 100%; overflow: hidden; }
.popup-dialog {
  background: #fff; border-radius: 12px; padding: 24px 20px; margin: 0 24px 80px;
  width: calc(100% - 48px);
}
.popup-footer { padding: 12px 16px; border-top: 1px solid #ebedf0; flex-shrink: 0; }
.trans-form-item {
  background: #f7f8fa; border-radius: 8px; padding: 12px; margin-bottom: 10px;
}
</style>
