<template>
  <view class="page-content-no-tab">
    <view class="nav-bar">
      <text class="nav-back" @click="goBack">‹ 返回</text>
      <text class="nav-title">供货商详情</text>
      <view style="width: 40px;"></view>
    </view>

    <!-- 供货商信息 -->
    <view class="stat-card" v-if="supplier.name">
      <text style="font-size: 18px; font-weight: bold;">{{ supplier.name }}</text>
      <view style="font-size: 13px; color: #969799; margin-top: 4px;">
        <text>联系人：{{ supplier.contact || '-' }}</text>
      </view>
      <view style="font-size: 13px; color: #969799;">
        <text>📱 {{ supplier.phone || '-' }}</text>
        <text style="margin-left: 12px;">📍 {{ supplier.address || '-' }}</text>
      </view>
    </view>

    <button class="action-btn" @click="showAddQuote">录入报价</button>
    <button class="action-btn action-btn-success" @click="showImport">批量导入报价</button>

    <!-- 报价列表 -->
    <view class="page-title-row" style="padding: 0;">
      <text style="font-size: 15px; font-weight: 600;">📋 报价清单</text>
      <view v-if="selectMode" style="display: flex; gap: 6px; align-items: center;">
        <text style="font-size: 12px; color: #999;">已选 {{ selectedIds.length }}</text>
        <button class="mini-btn mini-btn-danger" :disabled="selectedIds.length === 0" @click="handleBatchDelete">删除选中</button>
        <button class="mini-btn" @click="exitSelectMode">取消</button>
      </view>
      <button v-else class="mini-btn" @click="enterSelectMode">选择</button>
    </view>

    <view v-if="quotes.length === 0 && !loading" class="empty-state">
      <view class="empty-icon">📋</view>
      <text>暂无报价记录</text>
    </view>

    <view v-for="q in quotes" :key="q.id" class="quote-item" @click="selectMode ? toggleSelect(q) : showEditQuote(q)">
      <checkbox v-if="selectMode" :checked="q._checked" style="transform: scale(0.8); margin-right: 8px;" @click.stop="toggleSelect(q)" />
      <view v-if="!selectMode && q.image" style="margin-right: 10px;">
        <image :src="q.image" mode="aspectFill" style="width: 44px; height: 44px; border-radius: 6px;" />
      </view>
      <view v-else-if="!selectMode" class="quote-icon">📦</view>
      <view style="flex: 1;">
        <text style="font-size: 15px;">{{ q.product_name || '商品' }}</text>
        <text style="font-size: 12px; color: #969799; display: block;">备注：{{ q.note || '无' }} | {{ formatTime(q.created_at) }}</text>
      </view>
      <text class="quote-price">¥{{ q.price?.toFixed(2) }}</text>
    </view>

    <!-- 录入/编辑报价弹窗 -->
    <view class="popup-overlay" v-if="quoteDialogVisible" @click="quoteDialogVisible = false">
      <view class="popup-content" style="height: 55%;" @click.stop>
        <scroll-view scroll-y style="height: 100%; padding: 16px;">
          <text style="font-size: 16px; font-weight: 600; margin-bottom: 16px; display: block;">{{ quoteIsEdit ? '编辑报价' : '录入报价' }}</text>
          <form @submit="handleQuoteSubmit">
            <view class="form-group">
              <input class="form-input" v-model="quoteForm.product_name" placeholder="商品名称" />
            </view>
            <view class="form-group">
              <input class="form-input" v-model="quoteForm.price" placeholder="报价 (¥)" />
            </view>
            <view class="form-group">
              <input class="form-input" v-model="quoteForm.note" placeholder="备注" />
            </view>
            <button class="submit-btn" form-type="submit" :loading="quoteSubmitting">
              {{ quoteSubmitting ? '提交中...' : (quoteIsEdit ? '保存' : '确认录入') }}
            </button>
          </form>
        </scroll-view>
      </view>
    </view>

    <!-- 导入报价弹窗 -->
    <view class="popup-overlay" v-if="importVisible" @click="importVisible = false">
      <view class="popup-dialog" @click.stop>
        <text style="font-size: 16px; font-weight: 600; margin-bottom: 12px; display: block;">批量导入报价</text>
        <button class="mini-btn mini-btn-primary" @click="downloadTemplate" style="margin-bottom: 12px;">📥 下载模板</button>
        <text style="font-size: 12px; color: #999; margin-bottom: 8px; display: block;">按模板格式填写，商品名称必须与系统中一致</text>
        <button class="mini-btn" @click="chooseImportFile">{{ importFileName || '选择文件 (.xlsx)' }}</button>
        <view style="display: flex; gap: 12px; margin-top: 16px;">
          <button class="submit-btn" @click="handleImport" style="flex: 1;">确认导入</button>
          <button class="submit-btn submit-btn-cancel" @click="importVisible = false" style="flex: 1;">取消</button>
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

const supplierId = ref(null)
const supplier = ref({})
const quotes = ref([])
const loading = ref(false)

async function fetchSupplier() {
  try {
    supplier.value = await api.get(`/suppliers/${supplierId.value}`)
  } catch (e) { showToast('加载供货商信息失败') }
}

async function fetchQuotes() {
  loading.value = true
  try {
    const res = await api.get('/supplier-products', { params: { supplier_id: supplierId.value } })
    quotes.value = res || []
  } catch (e) { showToast('加载报价失败') }
  finally { loading.value = false }
}

function formatTime(t) {
  if (!t) return '-'
  const d = new Date(t)
  return `${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')} ${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
}

function goBack() { uni.navigateBack() }

// --- 报价弹窗 ---
const quoteDialogVisible = ref(false)
const quoteIsEdit = ref(false)
const quoteEditingId = ref(null)
const quoteSubmitting = ref(false)
const quoteForm = ref({ product_name: '', price: null, note: '' })

function showAddQuote() {
  quoteIsEdit.value = false
  quoteEditingId.value = null
  quoteForm.value = { product_name: '', price: null, note: '' }
  quoteDialogVisible.value = true
}

function showEditQuote(q) {
  quoteIsEdit.value = true
  quoteEditingId.value = q.id
  quoteForm.value = {
    product_name: q.product_name || '',
    price: q.price || 0,
    note: q.note || ''
  }
  quoteDialogVisible.value = true
}

async function handleQuoteSubmit() {
  if (!quoteForm.value.product_name || !quoteForm.value.price) return
  quoteSubmitting.value = true
  try {
    const payload = {
      supplier_id: Number(supplierId.value),
      product_name: quoteForm.value.product_name,
      price: Number(quoteForm.value.price) || 0,
      note: quoteForm.value.note
    }
    if (quoteIsEdit.value) {
      await api.put(`/supplier-products/${quoteEditingId.value}`, payload)
      showToast('报价已更新')
    } else {
      await api.post('/supplier-products', payload)
      showToast('报价已录入')
    }
    quoteDialogVisible.value = false
    fetchQuotes()
  } catch (e) { showToast(e.response?.data?.error || '操作失败') }
  finally { quoteSubmitting.value = false }
}

// --- 批量选择 ---
const selectMode = ref(false)
function enterSelectMode() { selectMode.value = true; quotes.value.forEach(q => q._checked = false) }
function exitSelectMode() { selectMode.value = false; quotes.value.forEach(q => q._checked = false) }
function toggleSelect(q) { q._checked = !q._checked }
const selectedIds = computed(() => quotes.value.filter(q => q._checked).map(q => q.id))

async function handleBatchDelete() {
  const ids = selectedIds.value
  if (ids.length === 0) return
  try {
    await showConfirm('批量删除', `确定删除选中的 ${ids.length} 条报价吗？`)
    await api.post('/supplier-products/batch-delete', { ids })
    showToast(`已删除 ${ids.length} 条报价`)
    exitSelectMode()
    fetchQuotes()
  } catch (e) { showToast(e.response?.data?.error || '批量删除失败') }
}

async function handleDeleteQuote(q) {
  try {
    await showConfirm('确认删除', `确定删除这条报价吗？`)
    await api.delete(`/supplier-products/${q.id}`)
    showToast('已删除')
    fetchQuotes()
  } catch (e) { showToast('删除失败') }
}

// --- 导入 ---
const importVisible = ref(false)
const importFile = ref(null)
const importFileName = ref('')

function showImport() { importFile.value = null; importFileName.value = ''; importVisible.value = true }

async function chooseImportFile() {
  try {
    const res = await uni.chooseFile({ count: 1, extension: ['.xlsx'] })
    if (res.tempFilePaths && res.tempFilePaths.length > 0) {
      importFile.value = res.tempFilePaths[0]
      importFileName.value = res.tempFiles?.[0]?.name || '已选择文件'
    }
  } catch (e) { /* 取消 */ }
}

async function downloadTemplate() {
  try {
    const filePath = await api.download('/supplier-products/template', '报价导入模板.xlsx')
    uni.openDocument({ filePath, success: () => {} })
  } catch (e) { showToast('下载模板失败') }
}

async function handleImport() {
  if (!importFile.value) { showToast('请选择文件'); return }
  try {
    const res = await api.upload('/supplier-products/import', importFile.value, { supplier_id: supplierId.value })
    showToast(res.message || '导入完成')
    importVisible.value = false
    fetchQuotes()
  } catch (e) { showToast(e.response?.data?.error || '导入失败') }
}

onLoad((options) => {
  supplierId.value = options.id
  fetchSupplier()
  fetchQuotes()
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
.action-btn-success { background: #fff; color: #07c160; border: 1px solid #07c160; }
.quote-item {
  display: flex; align-items: center; background: #fff; border-radius: 8px;
  padding: 12px 16px; margin-bottom: 6px;
}
.quote-icon {
  width: 44px; height: 44px; border-radius: 6px; background: #f5f5f5;
  display: flex; align-items: center; justify-content: center; font-size: 20px; color: #ccc;
  margin-right: 10px; flex-shrink: 0;
}
.quote-price { font-size: 16px; font-weight: 600; color: #c91623; flex-shrink: 0; }
.mini-btn {
  display: inline-flex; align-items: center; justify-content: center;
  padding: 4px 10px; font-size: 12px; border: 1px solid #ccc; border-radius: 4px;
  background: #fff; color: #333;
}
.mini-btn-primary { color: #fff; background: #c91623; border-color: #c91623; }
.mini-btn-danger { color: #fff; background: #ee0a24; border-color: #ee0a24; }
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
</style>
