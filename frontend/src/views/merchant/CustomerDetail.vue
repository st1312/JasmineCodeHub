<template>
  <div class="page-content">
    <van-nav-bar title="客户详情" left-arrow @click-left="$router.back()" />

    <!-- 客户信息卡片 -->
    <div class="stat-card" v-if="customer.name">
      <div style="display: flex; align-items: center; justify-content: space-between;">
        <div>
          <div style="font-size: 18px; font-weight: bold;">{{ customer.name }}</div>
          <div style="font-size: 13px; color: #969799; margin-top: 4px;">📱 {{ customer.phone }}</div>
          <div style="font-size: 13px; color: #969799;">📍 {{ customer.address || '未填写' }}</div>
        </div>
        <div>
          <span v-if="hasAccount" class="role-tag role-customer">已开通登录</span>
          <van-button v-else size="small" type="primary" @click="showCreateAccount">开通登录</van-button>
        </div>
      </div>
      <!-- 编辑按钮 -->
      <div style="text-align: right; margin-top: 8px;">
        <van-button size="mini" plain type="primary" @click="showEditCustomer">编辑信息</van-button>
      </div>
    </div>

    <!-- 操作按钮 -->
    <van-button type="primary" block icon="plus" style="margin-bottom: 8px;" @click="showAddTransaction">
      添加交易记录
    </van-button>
    <van-button plain block type="warning" style="margin-bottom: 8px;" @click="handleBatchSettle"
      v-if="unsettledList.length > 0">
      一键清账（{{ unsettledList.length }}笔未清）
    </van-button>
    <van-button plain block type="success" style="margin-bottom: 12px;" icon="down" @click="handleExport">
      导出账单 Excel
    </van-button>

    <!-- 月度统计 -->
    <div class="stat-card" v-if="monthlySummary.length > 0">
      <div class="stat-label">最近12个月消费统计</div>
      <div v-for="m in monthlySummary.slice(0, 6)" :key="m.month" style="display: flex; justify-content: space-between; padding: 4px 0; font-size: 13px;">
        <span>{{ m.month }}</span>
        <span class="amount">{{ m.total_amount?.toFixed(2) || '0.00' }} 元（{{ m.count }}笔）</span>
      </div>
    </div>

    <!-- 标签切换：未清账 / 已清账 -->
    <van-tabs v-model:active="tabActive" @change="onTabChange">
      <van-tab title="未清账单">
        <template v-if="unsettledList.length === 0 && !loading">
          <div class="empty-state"><div class="empty-icon">✅</div><p>暂无未清账单</p></div>
        </template>
        <van-swipe-cell v-for="t in unsettledList" :key="t.id">
          <van-cell :title="getProductName(t)" size="large">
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
              <br />
              <span class="settled-tag settled-no">未清</span>
            </template>
          </van-cell>
          <template #right>
            <div style="display: flex; flex-direction: column; height: 100%; border-radius: 0;">
              <van-button style="flex: 1; width: 64px; border-radius: 0;" type="primary" text="清账" @click="handleSettle(t)" />
              <van-button style="flex: 1; width: 64px; border-radius: 0;" type="danger" text="删除" @click="handleDeleteTransaction(t)" />
            </div>
          </template>
        </van-swipe-cell>
      </van-tab>

      <van-tab title="以往账单">
        <template v-if="settledList.length === 0 && !loading">
          <div class="empty-state"><div class="empty-icon">📋</div><p>暂无已清账单</p></div>
        </template>
        <van-swipe-cell v-for="t in settledList" :key="t.id">
          <van-cell :title="getProductName(t)" size="large">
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
              <br />
              <span class="settled-tag settled-yes">已清</span>
            </template>
          </van-cell>
          <template #right>
            <div style="display: flex; flex-direction: column; height: 100%; border-radius: 0;">
              <van-button style="flex: 1; width: 64px; border-radius: 0;" type="warning" text="还原" @click="handleUnsettle(t)" />
              <van-button style="flex: 1; width: 64px; border-radius: 0;" type="danger" text="删除" @click="handleDeleteTransaction(t)" />
            </div>
          </template>
        </van-swipe-cell>
        <div v-if="settledList.length > 0" style="text-align: right; font-size: 14px; padding: 12px 12px 4px;">
          以往总消费：<span class="amount" style="font-size: 18px; color: #333;">¥{{ settledTotal.toFixed(2) }}</span>
        </div>
      </van-tab>
    </van-tabs>
    
    <van-divider v-if="unsettledList.length > 0" />
    <div v-if="unsettledList.length > 0" style="text-align: right; font-size: 14px; padding: 8px 0;">
      未清总额：<span class="amount amount-expense" style="font-size: 18px;">¥{{ unsettledTotal.toFixed(2) }}</span>
    </div>

    <!-- 添加交易弹窗（多商品） -->
    <van-popup v-model:show="transDialogVisible" position="bottom" :style="{ height: '75%' }" round>
      <div style="display: flex; flex-direction: column; height: 100%;">
        <div style="padding: 16px; flex-shrink: 0;">
          <h3 style="margin-bottom: 12px;">添加账单</h3>
          <van-field v-model="transNote" label="备注" placeholder="账单备注（如：今日送货）" />
        </div>

        <!-- 商品列表（可滚动） -->
        <div style="flex: 1; overflow-y: auto; padding: 0 16px;">
          <div v-for="(item, index) in transItems" :key="index"
            style="background: #f7f8fa; border-radius: 8px; padding: 12px; margin-bottom: 10px;">
            <div style="display: flex; align-items: center; justify-content: space-between; margin-bottom: 8px;">
              <span style="font-size: 13px; color: #999;">商品 {{ index + 1 }}</span>
              <van-icon name="close" size="16" color="#999" @click="removeTransItem(index)" style="cursor: pointer;" />
            </div>
            <!-- 商品名 -->
            <van-field v-model="item.product_name" placeholder="商品名称" style="padding: 8px 0; background: transparent;" />
            <!-- 数量和单价 -->
            <div style="display: flex; gap: 8px; margin-top: 4px; align-items: center;">
              <span style="font-size: 13px; color: #999; white-space: nowrap;">数量</span>
              <van-field v-model.number="item.quantity" placeholder="1" type="number"
                style="flex: 1; padding: 8px 0; background: transparent;" />
              <span style="font-size: 13px; color: #999; white-space: nowrap;">价格</span>
              <van-field v-model.number="item.unit_price" placeholder="单价" type="number"
                style="flex: 1; padding: 8px 0; background: transparent;" />
            </div>
            <!-- 小计 -->
            <div v-if="item.quantity && item.unit_price" style="text-align: right; font-size: 13px; color: #c91623; margin-top: 4px;">
              小计：¥{{ (item.quantity * item.unit_price).toFixed(2) }}
            </div>
          </div>

          <!-- 添加商品按钮 -->
          <van-button plain block type="primary" size="small" icon="plus" @click="addTransItem" style="margin-bottom: 8px;">
            添加商品
          </van-button>
        </div>

        <!-- 底部：总价 + 提交 -->
        <div style="padding: 12px 16px; border-top: 1px solid #ebedf0; flex-shrink: 0;">
          <div v-if="grandTotal > 0" style="text-align: right; margin-bottom: 12px; font-size: 16px;">
            合计：<span class="amount" style="color: #c91623; font-size: 22px;">¥{{ grandTotal.toFixed(2) }}</span>
          </div>
          <van-button round block type="primary" :loading="transSubmitting" @click="handleBatchAddTransaction"
            :disabled="transItems.length === 0">
            确认添加（{{ transItems.length }}项）
          </van-button>
        </div>
      </div>
    </van-popup>

    <!-- 编辑客户弹窗 -->
    <van-popup v-model:show="editDialogVisible" position="bottom" :style="{ height: '60%' }" round>
      <div style="padding: 16px;">
        <h3 style="margin-bottom: 16px;">编辑客户信息</h3>
        <van-form @submit="handleEditCustomer">
          <van-cell-group inset>
            <van-field v-model="editForm.name" label="姓名" :rules="[{ required: true }]" />
            <van-field v-model="editForm.phone" label="手机号" :rules="[{ required: true }]" />
            <van-field v-model="editForm.address" label="地址" />
          </van-cell-group>
          <div style="margin: 16px;">
            <van-button round block type="primary" native-type="submit" :loading="editSubmitting">保存</van-button>
          </div>
        </van-form>
      </div>
    </van-popup>

    <!-- 开通登录账号弹窗 -->
    <van-dialog v-model:show="accountDialogVisible" title="开通登录账号" show-cancel-button
      @confirm="handleCreateAccount">
      <van-field v-model="accountPassword" type="password" label="密码" placeholder="请设置登录密码"
        style="margin: 16px;" />
    </van-dialog>

  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { showConfirmDialog } from 'vant'
import { showToast } from '../../utils/toast'
import api from '../../utils/api'

const route = useRoute()
const customerId = computed(() => route.params.id)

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
  return new Date(t).toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
}

// 从备注取商品名（备注格式："商品名 备注文字"）
function getProductName(t) {
  if (t.product?.name) return t.product.name
  if (t.note) return t.note.split(' ')[0]
  return '交易#' + t.id
}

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
  } catch (e) {
    showToast('加载交易记录失败')
  } finally {
    loading.value = false
  }
}

function onTabChange() { fetchTransactions() }

// --- 编辑客户 ---
const editDialogVisible = ref(false)
const editSubmitting = ref(false)
const editForm = reactive({ name: '', phone: '', address: '' })
function showEditCustomer() {
  Object.assign(editForm, {
    name: customer.value.name,
    phone: customer.value.phone,
    address: customer.value.address || ''
  })
  editDialogVisible.value = true
}
async function handleEditCustomer() {
  editSubmitting.value = true
  try {
    await api.put(`/customers/${customerId.value}`, editForm)
    showToast('保存成功')
    editDialogVisible.value = false
    fetchCustomer()
  } catch (e) {
    showToast(e.response?.data?.error || '保存失败')
  } finally {
    editSubmitting.value = false
  }
}

// --- 创建登录账号 ---
const accountDialogVisible = ref(false)
const accountPassword = ref('')
function showCreateAccount() { accountPassword.value = ''; accountDialogVisible.value = true }
async function handleCreateAccount() {
  if (!accountPassword.value) { showToast('请输入密码'); return }
  try {
    await api.post(`/customers/${customerId.value}/create-account`, { password: accountPassword.value })
    showToast('登录账号已开通')
    hasAccount.value = true
  } catch (e) {
    showToast(e.response?.data?.error || '开通失败')
  }
}

// --- 添加交易（多商品） ---
const transDialogVisible = ref(false)
const transSubmitting = ref(false)
const transNote = ref('')
const transItems = ref([])

const grandTotal = computed(() =>
  transItems.value.reduce((s, item) => s + ((item.quantity || 0) * (item.unit_price || 0)), 0)
)

function newTransItem() {
  return { product_name: '', quantity: 1, unit_price: 0 }
}

function addTransItem() {
  transItems.value.push(newTransItem())
}

function removeTransItem(index) {
  transItems.value.splice(index, 1)
}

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
  } catch (e) {
    showToast(e.response?.data?.error || '添加失败')
  } finally {
    transSubmitting.value = false
  }
}

// --- 导出 ---
async function handleExport() {
  try {
    const res = await api.get('/transactions/export', {
      params: { customer_id: customerId.value },
      responseType: 'blob'
    })
    const url = window.URL.createObjectURL(res)
    const a = document.createElement('a')
    a.href = url
    a.download = `账单_${customer.value.name || customerId.value}.xlsx`
    document.body.appendChild(a)
    a.click()
    a.remove()
    window.URL.revokeObjectURL(url)
    showToast('导出成功')
  } catch (e) {
    showToast('导出失败')
  }
}

// --- 还原交易 ---
async function handleUnsettle(t) {
  try {
    await showConfirmDialog({
      title: '确认还原',
      message: `确定要还原这笔账单（¥${t.total_amount?.toFixed(2)}）吗？`
    })
    await api.put(`/transactions/${t.id}/unsettle`)
    showToast('已还原')
    fetchTransactions()
    fetchMonthlySummary()
  } catch (e) { /* 取消 */ }
}

// --- 删除交易 ---
async function handleDeleteTransaction(t) {
  try {
    await showConfirmDialog({
      title: '确认删除',
      message: `确定要删除这笔账单（¥${t.total_amount?.toFixed(2)}）吗？`
    })
    await api.delete(`/transactions/${t.id}`)
    showToast('已删除')
    fetchTransactions()
    fetchMonthlySummary()
  } catch (e) { /* 取消 */ }
}

// --- 清账 ---
async function handleSettle(t) {
  try {
    await showConfirmDialog({
      title: '确认清账',
      message: `确定要清账这笔账单（¥${t.total_amount?.toFixed(2)}）吗？`
    })
    await api.put(`/transactions/${t.id}/settle`)
    showToast('已清账')
    fetchTransactions()
    fetchMonthlySummary()
  } catch (e) { /* 取消 */ }
}

async function handleBatchSettle() {
  try {
    await showConfirmDialog({
      title: '一键清账',
      message: `确定要将该客户 ${unsettledList.value?.length || 0} 笔未清账单全部清账吗？`
    })
    await api.post('/transactions/batch-settle', { customer_id: Number(customerId.value) })
    showToast('批量清账完成')
    fetchTransactions()
    fetchMonthlySummary()
  } catch (e) { /* 取消 */ }
}

onMounted(() => {
  fetchCustomer()
  fetchTransactions()
  fetchMonthlySummary()
})
</script>
