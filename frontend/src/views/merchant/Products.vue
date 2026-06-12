<template>
  <div class="page-content">
    <div style="display: flex; align-items: center; justify-content: space-between; margin-bottom: 12px;">
      <h3>📦 商品管理</h3>
      <div style="display: flex; gap: 6px; align-items: center;">
        <template v-if="selectMode">
          <span style="font-size: 12px; color: #999;">已选 {{ selectedIds.length }}</span>
          <van-button size="small" plain type="danger" :disabled="selectedIds.length === 0" @click="handleBatchDelete">删除选中</van-button>
          <van-button size="small" plain @click="exitSelectMode">取消</van-button>
        </template>
        <template v-else>
          <van-button size="small" @click="enterSelectMode">选择</van-button>
          <van-button type="success" size="small" icon="down" @click="handleDownloadTemplate" plain>模板</van-button>
          <van-button type="primary" size="small" icon="plus" @click="showAddDialog">添加</van-button>
          <van-button type="warning" size="small" @click="importVisible = true">导入</van-button>
        </template>
      </div>
    </div>

    <!-- 搜索栏 -->
    <van-search
      v-model="keyword"
      placeholder="搜索商品名称"
      @search="onSearch"
      @clear="onSearch"
    >
      <template #action>
        <div @click="onSearch" style="color: #c91623; font-size: 14px; padding: 0 8px; line-height: 54px; white-space: nowrap;">搜索</div>
      </template>
    </van-search>

    <!-- 商品列表 -->
    <van-pull-refresh v-model="refreshing" @refresh="onRefresh">
      <van-list
        v-model:loading="loading"
        :finished="finished"
        finished-text="没有更多了"
        @load="loadProducts"
      >
        <van-swipe-cell v-for="item in list" :key="item.id">
          <van-cell :title="item.name" @click="selectMode ? toggleSelect(item.id) : showEditDialog(item)">
            <template #icon>
              <div v-if="selectMode" style="margin-right: 8px;">
                <van-checkbox v-model="item._checked" @click.stop />
              </div>
              <div v-if="item.image" style="margin-right: 10px;">
                <van-image
                  :src="item.image"
                  width="48" height="48"
                  radius="6"
                  fit="cover"
                  :show-error="true"
                />
              </div>
              <div v-else style="margin-right: 10px; width: 48px; height: 48px; border-radius: 6px; background: #f5f5f5; display: flex; align-items: center; justify-content: center; font-size: 22px; color: #ccc;">
                📦
              </div>
            </template>
            <template #label>
              <div style="display: flex; gap: 12px; margin-top: 4px; font-size: 12px;flex-wrap: wrap;">
                <span>单位：{{ item.unit || '-' }}</span>
                <span style="color: #ff4d4f;">进价：¥{{ formatPrice(item.buy_price) }}</span>
                <span style="color: #52c41a;">售价：¥{{ formatPrice(item.sell_price) }}</span>
                <span>库存：{{ item.stock }}</span>
                <span v-if="item.location">📍 {{ item.location }}</span>
              </div>
            </template>
            <template #value>
              <span class="amount amount-income" style="font-size: 16px;">
                ¥{{ formatPrice(item.sell_price) }}
              </span>
              <span style="display: block; text-align: right; font-size: 11px; color: #969799;">
                利润 ¥{{ formatPrice(calcProfit(item)) }}
              </span>
              <div style="display: flex; gap: 4px; margin-top: 4px;">
                <span @click.stop="showPriceCompare(item)"
                  style="font-size: 11px; color: #c91623; border: 1px solid #c91623; border-radius: 10px; padding: 1px 6px;">
                  🔍 比价
                </span>
                <span @click.stop="showStockOut(item)"
                  style="font-size: 11px; color: #1677ff; border: 1px solid #1677ff; border-radius: 10px; padding: 1px 6px;">
                  📤 出库
                </span>
              </div>
            </template>
          </van-cell>
          <template #right>
            <van-button square type="primary" text="出库" @click="showStockOut(item)" />
            <van-button square type="danger" text="删除" @click="handleDelete(item)" />
          </template>
        </van-swipe-cell>
      </van-list>
    </van-pull-refresh>

    <!-- 空状态 -->
    <div v-if="!loading && list.length === 0 && !refreshing" class="empty-state">
      <div class="empty-icon">📦</div>
      <p>暂无商品，点击右上角添加</p>
    </div>

    <!-- 添加/编辑弹窗 -->
    <van-popup v-model:show="dialogVisible" position="bottom" :style="{ height: '80%' }" round>
      <div style="padding: 16px; height: 100%; overflow-y: auto;">
        <h3 style="margin-bottom: 16px;">{{ isEdit ? '编辑商品' : '添加商品' }}</h3>
        <van-form @submit="handleSubmit">
          <van-cell-group inset>
            <!-- 商品图片 -->
            <div style="padding: 12px 16px; display: flex; align-items: center; justify-content: space-between;">
              <span style="font-size: 14px; color: #323233;">商品图片</span>
              <van-uploader
                v-model="uploaderFiles"
                :max-count="1"
                :after-read="afterRead"
                :before-delete="beforeDelete"
                accept="image/*"
              />
            </div>

            <van-field v-model="form.name" label="商品名称" placeholder="请输入商品名称"
              :rules="[{ required: true, message: '请输入商品名称' }]" />
            <van-field v-model="form.unit" label="单位" placeholder="斤/箱/个" />
            <van-field v-model.number="form.buy_price" label="进价 (¥)" placeholder="0.00"
              type="number" />
            <van-field v-model.number="form.sell_price" label="售价 (¥)" placeholder="0.00"
              type="number" />
            <van-field v-model.number="form.stock" label="库存" placeholder="0"
              type="number" />
            <van-field v-model="form.location" label="仓库位置" placeholder="如：A区-3排-12号" />
            <van-field v-model="form.description" label="描述" placeholder="备注信息"
              type="textarea" rows="2" autosize />
          </van-cell-group>
          <div style="margin: 16px 0 8px;">
            <van-button round block type="primary" native-type="submit" :loading="submitting">
              {{ isEdit ? '保存修改' : '确认添加' }}
            </van-button>
          </div>
          <div v-if="isEdit" style="margin-bottom: 40px;">
            <van-button round block plain type="danger" @click="handleDeleteForm">
              删除此商品
            </van-button>
          </div>
        </van-form>
      </div>
    </van-popup>

    <!-- 比价弹窗 -->
    <van-popup v-model:show="compareVisible" position="bottom" :style="{ height: '60%' }" round>
      <div style="padding: 16px; height: 100%; overflow-y: auto;">
        <h3 style="margin-bottom: 12px;">🔍 {{ compareProduct?.name }} - 比价</h3>
        <div style="margin-bottom: 12px; font-size: 13px; color: #999;">
          本店进价：<span style="color: #ff4d4f;">¥{{ formatPrice(compareProduct?.buy_price) }}</span>
          &nbsp;&nbsp;售价：<span style="color: #52c41a;">¥{{ formatPrice(compareProduct?.sell_price) }}</span>
        </div>

        <div v-if="compareQuotes.length === 0" class="empty-state">
          <div class="empty-icon">📋</div>
          <p>暂无供货商报价</p>
        </div>

        <div v-for="(q, idx) in compareQuotes" :key="q.id"
          style="display: flex; align-items: center; padding: 12px; margin-bottom: 8px; background: #f7f8fa; border-radius: 8px;">
          <div style="flex: 1;">
            <div style="font-weight: 600;">
              {{ q.supplier?.name || '供货商#' + q.supplier_id }}
              <span v-if="idx === 0" style="display: inline-block; background: #c91623; color: #fff; font-size: 10px; padding: 1px 6px; border-radius: 8px; margin-left: 6px;">最低价</span>
            </div>
            <div style="font-size: 12px; color: #999; margin-top: 2px;">
              {{ q.product_name || q.product?.name || '-' }}
              <span v-if="q.quantity"> | 数量 {{ q.quantity }}</span>
              <span v-if="q.note"> | {{ q.note }}</span>
            </div>
          </div>
          <div style="font-size: 18px; font-weight: 600; color: #c91623;">
            ¥{{ q.price?.toFixed(2) }}
          </div>
        </div>
      </div>
    </van-popup>

    <!-- 出库弹窗 -->
    <van-dialog v-model:show="stockOutVisible" title="出库" show-cancel-button
      @confirm="handleStockOut">
      <div style="padding: 16px;">
        <div style="margin-bottom: 12px; font-size: 14px;">
          商品：<strong>{{ stockOutProduct?.name }}</strong>
          <br/>
          当前库存：<strong>{{ stockOutProduct?.stock }}</strong>
        </div>
        <van-field v-model.number="stockOutQuantity" label="出库数量" placeholder="请输入数量"
          type="number" :rules="[{ required: true, message: '请输入数量' }]" />
      </div>
    </van-dialog>

    <!-- 导入弹窗 -->
    <van-dialog v-model:show="importVisible" title="导入商品" show-cancel-button
      @confirm="handleImport">
      <div style="padding: 16px;">
        <van-button type="primary" size="small" plain @click="handleDownloadTemplate" style="margin-bottom: 12px;">
          📥 下载模板
        </van-button>
        <p style="font-size: 12px; color: #999; margin-bottom: 8px;">
          下载模板后填写商品信息，然后上传文件
        </p>
        <van-uploader v-model="importFiles" :max-count="1" accept=".xlsx"
          :after-read="afterImportRead" />
      </div>
    </van-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed } from 'vue'
import { showConfirmDialog } from 'vant'
import { showToast } from '../../utils/toast'
import api from '../../utils/api'

const list = ref([])
const keyword = ref('')
const page = ref(1)
const loading = ref(false)
const finished = ref(false)
const refreshing = ref(false)

function formatPrice(val) {
  return val ? Number(val).toFixed(2) : '0.00'
}
function calcProfit(item) {
  return (item.sell_price || 0) - (item.buy_price || 0)
}

async function loadProducts() {
  if (refreshing.value) { page.value = 1; finished.value = false }
  loading.value = true
  try {
    const res = await api.get('/products', {
      params: { keyword: keyword.value, page: page.value, page_size: 10 }
    })
    if (refreshing.value) list.value = res.data || []
    else list.value = [...list.value, ...(res.data || [])]
    finished.value = list.value.length >= res.total
    page.value++
  } catch (e) { showToast('加载失败') }
  finally { loading.value = false; refreshing.value = false }
}

function onSearch() { list.value = []; page.value = 1; finished.value = false; loadProducts() }
function onRefresh() { refreshing.value = true; onSearch() }

// --- 批量选择 ---
const selectMode = ref(false)
const selectedIds = computed(() => list.value.filter(i => i._checked).map(i => i.id))

function enterSelectMode() {
  selectMode.value = true
  list.value.forEach(i => i._checked = false)
}
function exitSelectMode() { selectMode.value = false; list.value.forEach(i => i._checked = false) }

async function handleBatchDelete() {
  const ids = selectedIds.value
  if (ids.length === 0) return
  try {
    await showConfirmDialog({
      title: '批量删除',
      message: `确定要删除选中的 ${ids.length} 个商品吗？`
    })
    await api.post('/products/batch-delete', { ids })
    showToast(`已删除 ${ids.length} 个商品`)
    exitSelectMode()
    onRefresh()
  } catch (e) { /* 取消 */ }
}

// --- 图片上传 ---
const uploaderFiles = ref([])

async function afterRead(file) {
  const formData = new FormData()
  formData.append('file', file.file)

  try {
    const res = await api.post('/upload', formData, {
      headers: { 'Content-Type': 'multipart/form-data' }
    })
    form.image = res.url
    showToast('图片已上传')
  } catch (e) {
    showToast(e.response?.data?.error || '上传失败')
    uploaderFiles.value = []
  }
}

function beforeDelete() {
  form.image = ''
  return true
}

// --- 添加/编辑 ---
const dialogVisible = ref(false)
const isEdit = ref(false)
const editingId = ref(null)
const submitting = ref(false)

const defaultForm = () => ({
  name: '', unit: '', buy_price: null, sell_price: null, stock: null, location: '', description: '', image: ''
})
const form = reactive(defaultForm())

function showAddDialog() {
  isEdit.value = false
  editingId.value = null
  Object.assign(form, defaultForm())
  uploaderFiles.value = []
  dialogVisible.value = true
}

function showEditDialog(item) {
  isEdit.value = true
  editingId.value = item.id
  Object.assign(form, {
    name: item.name,
    unit: item.unit,
    buy_price: item.buy_price,
    sell_price: item.sell_price,
    stock: item.stock,
    location: item.location || '',
    description: item.description,
    image: item.image || ''
  })
  uploaderFiles.value = item.image ? [{ url: item.image, isImage: true }] : []
  dialogVisible.value = true
}

async function handleSubmit() {
  if (!form.name.trim()) return
  // 空价格转为 0
  const payload = { ...form, buy_price: Number(form.buy_price || 0), sell_price: Number(form.sell_price || 0), stock: Number(form.stock || 0) }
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
    onRefresh()
  } catch (e) {
    const msg = e.response?.data?.error || '操作失败'
    showToast(msg)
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
  if (!qty || qty <= 0) {
    showToast('请输入有效的出库数量'); return
  }
  if (stockOutQuantity.value > (stockOutProduct.value?.stock || 0)) {
    showToast('库存不足'); return
  }
  try {
    const res = await api.put(`/products/${stockOutProduct.value.id}/stock-out`, {
      quantity: qty
    })
    showToast(`出库成功，剩余库存 ${res.stock}`)
    stockOutVisible.value = false
    onRefresh()
  } catch (e) {
    showToast(e.response?.data?.error || '出库失败')
  }
}

// --- 导入 ---
const importVisible = ref(false)
const importFiles = ref([])
let importFileReady = null

async function handleDownloadTemplate() {
  try {
    const blob = await api.get('/products/template', { responseType: 'blob' })
    const url = window.URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = '商品导入模板.xlsx'
    document.body.appendChild(a)
    a.click()
    a.remove()
    window.URL.revokeObjectURL(url)
  } catch (e) {
    showToast('下载模板失败')
  }
}

function afterImportRead(file) {
  importFileReady = file.file
}

async function handleImport() {
  if (!importFileReady) { showToast('请选择文件'); return }
  const formData = new FormData()
  formData.append('file', importFileReady)
  try {
    const res = await api.post('/products/import', formData, {
      headers: { 'Content-Type': 'multipart/form-data' }
    })
    showToast(res.message || '导入完成')
    importVisible.value = false
    importFiles.value = []
    importFileReady = null
    onRefresh()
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
    const res = await api.get('/supplier-products', { params: { product_id: product.id } })
    compareQuotes.value = res || []
  } catch (e) {
    showToast('加载报价失败')
  }
}

// --- 删除 ---
async function handleDelete(item) {
  try {
    await showConfirmDialog({
      title: '确认删除',
      message: `确定要删除商品「${item.name}」吗？`
    })
    await api.delete(`/products/${item.id}`)
    showToast('删除成功')
    onRefresh()
  } catch (e) { /* 取消 */ }
}

// 编辑弹窗内的删除按钮
async function handleDeleteForm() {
  dialogVisible.value = false
  await handleDelete({ id: editingId.value, name: form.name })
}
</script>
