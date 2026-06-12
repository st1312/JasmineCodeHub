<template>
  <view class="page-content" style="padding-bottom: 70px;">
    <view class="page-title-row">
      <text style="font-size: 16px; font-weight: 600;">📦 商品管理</text>
      <view style="display: flex; gap: 6px; align-items: center; flex-wrap: wrap;">
        <template v-if="selectMode">
          <text style="font-size: 12px; color: #999;">已选 {{ selectedIds.length }}</text>
          <button class="mini-btn mini-btn-danger" :disabled="selectedIds.length === 0" @click="handleBatchDelete">删除选中</button>
          <button class="mini-btn" @click="exitSelectMode">取消</button>
        </template>
        <template v-else>
          <button class="mini-btn" @click="enterSelectMode">选择</button>
          <button class="mini-btn mini-btn-success" @click="handleDownloadTemplate">模板</button>
          <button class="mini-btn mini-btn-primary" @click="showAddDialog">添加</button>
          <button class="mini-btn mini-btn-warning" @click="showImport">导入</button>
        </template>
      </view>
    </view>

    <!-- 搜索栏 -->
    <view class="search-bar">
      <input class="search-input" v-model="keyword" placeholder="搜索商品名称" @input="onSearch" />
    </view>

    <!-- 商品列表 -->
    <scroll-view scroll-y class="list-scroll" @scrolltolower="loadMore">
      <view v-for="item in list" :key="item.id" class="product-item" @click="selectMode ? toggleSelect(item) : showEditDialog(item)">
        <view class="product-left">
          <checkbox v-if="selectMode" :checked="item._checked" style="transform: scale(0.8);" @click.stop="toggleSelect(item)" />
          <view class="product-img" v-if="item.image">
            <image :src="item.image" mode="aspectFill" style="width: 48px; height: 48px; border-radius: 6px;" />
          </view>
          <view v-else class="product-img product-img-placeholder">📦</view>
          <view class="product-info">
            <text class="product-name">{{ item.name }}</text>
            <view class="product-meta">
              <text>单位：{{ item.unit || '-' }}</text>
              <text class="price-buy">进价：¥{{ formatPrice(item.buy_price) }}</text>
              <text class="price-sell">售价：¥{{ formatPrice(item.sell_price) }}</text>
              <text>库存：{{ item.stock }}</text>
              <text v-if="item.location">📍 {{ item.location }}</text>
              <text style="display: block; font-size: 11px; color: #bbb;">📅 {{ formatEntryTime(item) }}</text>
            </view>
          </view>
        </view>
        <view class="product-right">
          <text class="price-buy" style="font-size: 16px;">¥{{ formatPrice(item.buy_price) }}&nbsp;</text>
          <text style="font-size: 11px; color: #969799; text-align: right;">利润 ¥{{ formatPrice(calcProfit(item)) }}</text>
          <view style="display: flex; gap: 4px; margin-top: 4px;">
            <text class="tag-action" @click.stop="showPriceCompare(item)">🔍 比价</text>
            <text class="tag-action tag-blue" @click.stop="showStockOut(item)">📤 出库</text>
          </view>
        </view>
      </view>

      <view v-if="loading" style="text-align: center; padding: 20px; color: #999;">
        <text>加载中...</text>
      </view>
      <view v-if="finished && list.length > 0" style="text-align: center; padding: 16px; color: #ccc; font-size: 13px;">
        <text>没有更多了</text>
      </view>
    </scroll-view>

    <view v-if="!loading && list.length === 0" class="empty-state">
      <view class="empty-icon">📦</view>
      <text>暂无商品，点击右上角添加</text>
    </view>

    <!-- 添加/编辑弹窗 -->
    <view class="modal-overlay" v-if="dialogVisible" @click="dialogVisible = false" @touchmove.stop.prevent>
      <view class="modal-content" @click.stop @touchmove.stop>
        <text style="font-size: 16px; font-weight: 600; margin-bottom: 16px; display: block;">{{ isEdit ? '编辑商品' : '添加商品' }}</text>
        <text style="position: absolute; top: 16px; right: 16px; font-size: 20px; color: #999; z-index: 1;" @click="dialogVisible = false">×</text>
        <!-- 商品图片 -->
        <view style="padding: 12px 0; display: flex; align-items: center; justify-content: space-between;">
          <text style="font-size: 14px; color: #323233;">商品图片</text>
          <button class="mini-btn mini-btn-primary" @click="chooseImage">选择图片</button>
        </view>
        <image v-if="form.image" :src="form.image" mode="aspectFill" style="width: 80px; height: 80px; border-radius: 6px; margin-bottom: 12px;" />
        
        <view class="form-group">
          <input class="form-input" v-model="form.name" placeholder="商品名称" />
        </view>
        <view class="form-group">
          <input class="form-input" v-model="form.unit" placeholder="单位（斤/箱/个）" />
        </view>
        <view class="form-group">
          <input class="form-input" v-model="form.buy_price" placeholder="进价 (¥)" type="digit" />
        </view>
        <view class="form-group">
          <input class="form-input" v-model="form.sell_price" placeholder="售价 (¥)" type="digit" />
        </view>
        <view class="form-group">
          <input class="form-input" v-model="form.stock" placeholder="库存" type="number" />
        </view>
        <view class="form-group">
          <input class="form-input" v-model="form.location" placeholder="仓库位置（如：A区-3排-12号）" />
        </view>
        <view class="form-group">
          <picker mode="date" :value="form.entry_date" @change="onDateChange">
            <view class="form-input form-picker">{{ formatEntryDateTime() }}</view>
          </picker>
        </view>
        <view class="form-group">
          <textarea class="form-textarea" v-model="form.description" placeholder="描述/备注" />
        </view>
        
        <button class="submit-btn" @click="handleSubmit" :loading="submitting" :disabled="submitting">
          {{ submitting ? '提交中...' : (isEdit ? '保存修改' : '确认添加') }}
        </button>
        <button v-if="isEdit" class="submit-btn submit-btn-danger" @click="handleDeleteForm" style="margin-top: 8px;">
          删除此商品
        </button>
      </view>
    </view>

    <!-- 比价弹窗 -->
    <view class="popup-overlay" v-if="compareVisible" @click="compareVisible = false">
      <view class="popup-content popup-content-half" @click.stop>
        <scroll-view scroll-y style="height: 100%; padding: 16px;">
          <text style="font-size: 16px; font-weight: 600; margin-bottom: 12px; display: block;">🔍 {{ compareProduct?.name }} - 比价</text>
          <view style="margin-bottom: 12px; font-size: 13px; color: #999;">
            <text>本店进价：</text><text style="color: #ff4d4f;">¥{{ formatPrice(compareProduct?.buy_price) }}</text>
            <text> 售价：</text><text style="color: #52c41a;">¥{{ formatPrice(compareProduct?.sell_price) }}</text>
          </view>

          <view v-if="compareQuotes.length === 0" class="empty-state">
            <view class="empty-icon">📋</view>
            <text>暂无供货商报价</text>
          </view>

          <view v-for="(q, idx) in compareQuotes" :key="q.id" class="quote-item">
            <view style="flex: 1;">
              <view style="font-weight: 600;">
                <text>{{ q.supplier?.name || '供货商#' + q.supplier_id }}</text>
                <text v-if="idx === 0" class="lowest-badge">最低价</text>
              </view>
              <view style="font-size: 12px; color: #999; margin-top: 2px;">
                <text>{{ q.product_name || q.product?.name || '-' }}</text>
                <text v-if="q.quantity"> | 数量 {{ q.quantity }}</text>
                <text v-if="q.note"> | {{ q.note }}</text>
              </view>
            </view>
            <text class="quote-price">¥{{ q.price?.toFixed(2) }}</text>
          </view>
        </scroll-view>
      </view>
    </view>

    <!-- 出库弹窗 -->
    <view class="popup-overlay" v-if="stockOutVisible" @click="stockOutVisible = false">
      <view class="popup-dialog" @click.stop>
        <text style="font-size: 16px; font-weight: 600; margin-bottom: 12px; display: block;">出库</text>
        <view style="margin-bottom: 12px; font-size: 14px;">
          <text>商品：</text><text style="font-weight: 600;">{{ stockOutProduct?.name }}</text>
          <text>\n当前库存：</text><text style="font-weight: 600;">{{ stockOutProduct?.stock }}</text>
        </view>
        <input class="form-input" v-model="stockOutQuantity" placeholder="请输入出库数量" />
        <view style="display: flex; gap: 12px; margin-top: 16px;">
          <button class="submit-btn" @click="handleStockOut" style="flex: 1;">确认</button>
          <button class="submit-btn submit-btn-cancel" @click="stockOutVisible = false" style="flex: 1;">取消</button>
        </view>
      </view>
    </view>

    <!-- 导入弹窗 -->
    <view class="popup-overlay" v-if="importVisible" @click="importVisible = false">
      <view class="popup-dialog" @click.stop>
        <text style="font-size: 16px; font-weight: 600; margin-bottom: 12px; display: block;">导入商品</text>
        <button class="mini-btn mini-btn-primary" @click="handleDownloadTemplate" style="margin-bottom: 12px;">📥 下载模板</button>
        <text style="font-size: 12px; color: #999; margin-bottom: 8px; display: block;">下载模板后填写，然后上传文件</text>
        <button class="mini-btn" @click="chooseImportFile">{{ importFileName || '选择文件 (.xlsx)' }}</button>
        <view style="display: flex; gap: 12px; margin-top: 16px;">
          <button class="submit-btn" @click="handleImport" style="flex: 1;">确认导入</button>
          <button class="submit-btn submit-btn-cancel" @click="importVisible = false" style="flex: 1;">取消</button>
        </view>
      </view>
    </view>

    <MerchantTabBar current="products" />
  </view>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { onPullDownRefresh } from '@dcloudio/uni-app'
import api from '@/utils/api'
import { showToast, showConfirm } from '@/utils/toast'
import MerchantTabBar from '@/components/MerchantTabBar.vue'

const list = ref([])
const keyword = ref('')
const page = ref(1)
const loading = ref(false)
const finished = ref(false)

function formatPrice(val) {
  return val ? Number(val).toFixed(2) : '0.00'
}
const formatEntryTime = (item) => {
  if (item.entry_date) {
    return '录入：' + item.entry_date + (item.entry_time ? ' ' + item.entry_time : '')
  }
  if (item.created_at) {
    const t = item.created_at.substring(0, 16).replace('T', ' ')
    return '录入：' + t
  }
  return ''
}
function calcProfit(item) {
  return (item.sell_price || 0) - (item.buy_price || 0)
}

async function loadProducts() {
  loading.value = true
  try {
    const res = await api.get('/products', {
      data: { keyword: keyword.value, page: page.value, page_size: 10 }
    })
    if (page.value === 1) list.value = res.data || []
    else list.value = [...list.value, ...(res.data || [])]
    finished.value = list.value.length >= (res.total || 0)
    page.value++
  } catch (e) { showToast('加载失败') }
  finally { loading.value = false }
}

function loadMore() {
  if (!loading.value && !finished.value) loadProducts()
}

let searchTimer = null
function onSearch() {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(() => {
    page.value = 1; list.value = []; loadProducts()
  }, 300)
}

onMounted(onSearch)

// 下拉刷新
onPullDownRefresh(() => {
  onSearch()
  uni.stopPullDownRefresh()
})

// --- 批量选择 ---
const selectMode = ref(false)
const selectedIds = computed(() => list.value.filter(i => i._checked).map(i => i.id))

function enterSelectMode() {
  selectMode.value = true
  list.value.forEach(i => i._checked = false)
}
function exitSelectMode() { selectMode.value = false; list.value.forEach(i => i._checked = false) }
function toggleSelect(item) { item._checked = !item._checked }

async function handleBatchDelete() {
  const ids = selectedIds.value
  if (ids.length === 0) return
  try {
    await showConfirm('批量删除', `确定要删除选中的 ${ids.length} 个商品吗？`)
    await api.post('/products/batch-delete', { ids })
    showToast(`已删除 ${ids.length} 个商品`)
    exitSelectMode()
    onSearch()
  } catch (e) { /* 取消 */ }
}

// --- 图片上传 ---
async function chooseImage() {
  try {
    const res = await uni.chooseImage({ count: 1 })
    if (res.tempFilePaths && res.tempFilePaths.length > 0) {
      const uploadRes = await api.upload('/upload', res.tempFilePaths[0])
      form.image = uploadRes.url
      showToast('图片已上传')
    }
  } catch (e) {
    if (e.errMsg !== 'chooseImage:fail cancel') {
      showToast('上传失败')
    }
  }
}

// --- 添加/编辑 ---
const dialogVisible = ref(false)
const isEdit = ref(false)
const editingId = ref(null)
const submitting = ref(false)
const form = ref({ name: '', unit: '', buy_price: '', sell_price: '', stock: '', location: '', entry_date: '', entry_time: '', description: '', image: '' })

function getNowDate() {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}
function getNowTime() {
  const d = new Date()
  return `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
}

const defaultForm = () => ({ name: '', unit: '', buy_price: '', sell_price: '', stock: '', location: '', entry_date: getNowDate(), entry_time: getNowTime(), description: '', image: '' })

function onDateChange(e) {
  form.value.entry_date = e.detail.value
  form.value.entry_time = getNowTime()
}
function formatEntryDateTime() {
  if (!form.value.entry_date) return '选择录入日期'
  return form.value.entry_date + ' ' + (form.value.entry_time || getNowTime())
}

function showAddDialog() {
  isEdit.value = false
  editingId.value = null
  form.value = defaultForm()
  dialogVisible.value = true
}

function showEditDialog(item) {
  isEdit.value = true
  editingId.value = item.id
  form.value = {
    name: item.name,
    unit: item.unit,
    buy_price: item.buy_price,
    sell_price: item.sell_price,
    stock: item.stock,
    location: item.location || '',
    entry_date: item.entry_date || '',
    entry_time: item.entry_time || '',
    description: item.description,
    image: item.image || ''
  }
  dialogVisible.value = true
}

async function handleSubmit() {
  if (!form.value.name.trim()) return
  const payload = {
    ...form.value,
    buy_price: Number(form.value.buy_price || 0),
    sell_price: Number(form.value.sell_price || 0),
    stock: Number(form.value.stock || 0)
  }
  submitting.value = true
  try {
    if (isEdit.value) {
      await api.put(`/products/${editingId.value}`, payload)
      showToast('修改成功')
    } else {
      await api.post('/products', payload)
      showToast('添加成功')
    }
    dialogVisible.value = false
    onSearch()
  } catch (e) {
    showToast(e.response?.data?.error || '操作失败')
  } finally {
    submitting.value = false
  }
}

// --- 出库 ---
const stockOutVisible = ref(false)
const stockOutProduct = ref(null)
const stockOutQuantity = ref(0)

function showStockOut(product) {
  stockOutProduct.value = product
  stockOutQuantity.value = null
  stockOutVisible.value = true
}

async function handleStockOut() {
  const qty = Number(stockOutQuantity.value)
  if (!qty || qty <= 0) { showToast('请输入有效的出库数量'); return }
  if (qty > (stockOutProduct.value?.stock || 0)) { showToast('库存不足'); return }
  try {
    await api.put(`/products/${stockOutProduct.value.id}/stock-out`, { quantity: qty })
    showToast('出库成功')
    stockOutVisible.value = false
    onSearch()
  } catch (e) {
    showToast(e.response?.data?.error || '出库失败')
  }
}

// --- 导入 ---
const importVisible = ref(false)
const importFile = ref(null)
const importFileName = ref('')

function showImport() {
  importFile.value = null
  importFileName.value = ''
  importVisible.value = true
}

async function chooseImportFile() {
  try {
    const res = await uni.chooseFile({ count: 1, extension: ['.xlsx'] })
    if (res.tempFilePaths && res.tempFilePaths.length > 0) {
      importFile.value = res.tempFilePaths[0]
      importFileName.value = res.tempFiles?.[0]?.name || '已选择文件'
    }
  } catch (e) { /* 取消 */ }
}

async function handleDownloadTemplate() {
  try {
    const filePath = await api.download('/products/template', '商品导入模板.xlsx')
    uni.openDocument({ filePath, success: () => {} })
  } catch (e) {
    showToast('下载模板失败')
  }
}

async function handleImport() {
  if (!importFile.value) { showToast('请选择文件'); return }
  try {
    const res = await api.upload('/products/import', importFile.value)
    showToast(res.message || '导入完成')
    importVisible.value = false
    onSearch()
  } catch (e) {
    showToast(e.response?.data?.error || '导入失败')
  }
}

// --- 比价 ---
const compareVisible = ref(false)
const compareProduct = ref(null)
const compareQuotes = ref([])

async function showPriceCompare(product) {
  compareProduct.value = product
  compareQuotes.value = []
  compareVisible.value = true
  try {
    const res = await api.get('/supplier-products', { data: { product_id: product.id } })
    compareQuotes.value = res || []
  } catch (e) {
    showToast('加载报价失败')
  }
}

// --- 删除 ---
async function handleDelete(item) {
  try {
    await showConfirm('确认删除', `确定要删除商品「${item.name}」吗？`)
    await api.delete(`/products/${item.id}`)
    showToast('删除成功')
    onSearch()
  } catch (e) { /* 取消 */ }
}

async function handleDeleteForm() {
  dialogVisible.value = false
  await handleDelete({ id: editingId.value, name: form.value.name })
}
</script>

<style scoped>
.list-scroll {
  height: calc(100vh - 180px);
}
.product-item {
  background: #fff;
  border-radius: 8px;
  padding: 12px;
  margin-bottom: 8px;
  display: flex;
  justify-content: space-between;
}
.product-left {
  flex: 1;
  display: flex;
  gap: 10px;
  align-items: flex-start;
}
.product-img {
  width: 48px; height: 48px; border-radius: 6px; background: #f5f5f5;
  display: flex; align-items: center; justify-content: center; font-size: 22px; color: #ccc;
  flex-shrink: 0;
}
.product-info { flex: 1; }
.product-name { font-size: 15px; font-weight: 500; }
.product-meta { display: flex; gap: 8px; margin-top: 4px; font-size: 12px; color: #969799; flex-wrap: wrap; }
.product-right { text-align: right; flex-shrink: 0; margin-left: 8px; }
.price-buy { color: #ff4d4f; }
.price-sell { color: #52c41a; }
.tag-action {
  font-size: 11px; color: #c91623; border: 1px solid #c91623; border-radius: 10px; padding: 1px 6px;
}
.tag-blue { color: #1677ff; border-color: #1677ff; }
.search-bar {
  display: flex; align-items: center; background: #fff; border-radius: 4px; padding: 0 8px; margin-bottom: 12px;
}
.search-input { flex: 1; padding: 10px 8px; font-size: 14px; border: none; outline: none; }
.search-btn { padding: 0 8px; color: #c91623; font-size: 14px; white-space: nowrap; }
.mini-btn {
  display: inline-flex; align-items: center; justify-content: center;
  padding: 4px 10px; font-size: 12px; border: 1px solid #ccc; border-radius: 4px;
  background: #fff; color: #333; margin-left: 4px;
}
.mini-btn-primary { color: #fff; background: #c91623; border-color: #c91623; }
.mini-btn-danger { color: #fff; background: #ee0a24; border-color: #ee0a24; }
.mini-btn-success { color: #07c160; border-color: #07c160; }
.mini-btn-warning { color: #fa8c16; border-color: #fa8c16; }
.form-group { margin-bottom: 12px; }
.form-input {
  background: #f7f8fa; border-radius: 4px; padding: 12px 14px; font-size: 15px; width: 100%;
  border: none; outline: none; box-sizing: border-box; height: 44px;
}
.form-picker {
  color: #999; display: flex; align-items: center;
}
.form-textarea {
  background: #f7f8fa; border-radius: 4px; padding: 12px 14px; font-size: 15px; width: 100%;
  border: none; outline: none; box-sizing: border-box; min-height: 60px;
}
.submit-btn {
  display: flex; align-items: center; justify-content: center;
  width: 100%; height: 44px; border-radius: 22px; font-size: 15px; letter-spacing: 2px;
  color: #fff; background: linear-gradient(135deg, #e2231a, #c91623); border: none;
}
.submit-btn-cancel { background: #fff; color: #333; border: 1px solid #ccc; }
.submit-btn-danger { background: #fff; color: #ee0a24; border: 1px solid #ee0a24; }
.popup-overlay {
  position: fixed; top: 0; left: 0; right: 0; bottom: 0; background: rgba(0,0,0,0.5);
  z-index: 999; display: flex; align-items: flex-end;
}
.popup-content {
  background: #fff; border-radius: 16px 16px 0 0; height: 80%;
  width: 100%; overflow: hidden;
}
.popup-content-half { height: 60%; }

/* 添加/编辑弹窗 - 独立样式避免 overflow 和 input 冲突 */
.modal-overlay {
  position: fixed; top: 0; left: 0; right: 0; bottom: 0;
  background: rgba(0,0,0,0.5); z-index: 999;
  display: flex; align-items: flex-end; justify-content: center;
  padding-bottom: 80px;
}
.modal-content {
  background: #fff; border-radius: 16px 16px 0 0; width: 100%;
  max-height: 70vh; overflow-y: auto;
  padding: 16px 16px 24px; position: relative;
  -webkit-overflow-scrolling: touch;
}
.popup-dialog {
  background: #fff; border-radius: 12px; padding: 24px 20px; margin: 0 24px 80px;
  width: calc(100% - 48px); max-height: 60%;
}
.quote-item {
  display: flex; align-items: center; padding: 12px; margin-bottom: 8px;
  background: #f7f8fa; border-radius: 8px;
}
.quote-price { font-size: 18px; font-weight: 600; color: #c91623; }
.lowest-badge {
  display: inline-block; background: #c91623; color: #fff; font-size: 10px;
  padding: 1px 6px; border-radius: 8px; margin-left: 6px;
}
</style>
