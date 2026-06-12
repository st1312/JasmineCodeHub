<template>
  <div class="page-content">
    <van-nav-bar title="供货商详情" left-arrow @click-left="$router.back()" />

    <!-- 供货商信息 -->
    <div class="stat-card" v-if="supplier.name">
      <div style="font-size: 18px; font-weight: bold;">{{ supplier.name }}</div>
      <div style="font-size: 13px; color: #969799; margin-top: 4px;">
        <span>联系人：{{ supplier.contact || '-' }}</span>
      </div>
      <div style="font-size: 13px; color: #969799;">
        <span>📱 {{ supplier.phone || '-' }}</span>
        <span style="margin-left: 12px;">📍 {{ supplier.address || '-' }}</span>
      </div>
    </div>

    <!-- 添加报价按钮 -->
    <van-button type="primary" block icon="plus" style="margin-bottom: 8px;" @click="showAddQuote">
      录入报价
    </van-button>
    <van-button plain block type="warning" icon="down" style="margin-bottom: 12px;" @click="importVisible = true">
      批量导入报价
    </van-button>

    <!-- 报价列表 -->
    <div style="display: flex; align-items: center; justify-content: space-between; margin-bottom: 8px;">
      <h4>📋 报价清单</h4>
      <div v-if="selectMode" style="display: flex; gap: 6px; align-items: center;">
        <span style="font-size: 12px; color: #999;">已选 {{ selectedIds.length }}</span>
        <van-button size="small" plain type="danger" :disabled="selectedIds.length === 0" @click="handleBatchDelete">删除选中</van-button>
        <van-button size="small" plain @click="exitSelectMode">取消</van-button>
      </div>
      <van-button v-else size="small" @click="enterSelectMode">选择</van-button>
    </div>
    <div v-if="quotes.length === 0 && !loading" class="empty-state">
      <div class="empty-icon">📋</div>
      <p>暂无报价记录</p>
    </div>

    <van-swipe-cell v-for="q in quotes" :key="q.id">
      <van-cell :title="q.product_name || '商品'" size="large"
        :label="'备注：' + (q.note || '无') + ' | ' + formatTime(q.created_at)"
        @click="selectMode ? toggleSelect(q.id) : showEditQuote(q)">
        <template #icon>
          <div v-if="selectMode" style="margin-right: 8px;">
            <van-checkbox v-model="q._checked" @click.stop />
          </div>
          <div v-else-if="q.image" style="margin-right: 10px;">
            <van-image :src="q.image" width="44" height="44" radius="6" fit="cover" />
          </div>
          <div v-else style="margin-right: 10px; width: 44px; height: 44px; border-radius: 6px; background: #f5f5f5; display: flex; align-items: center; justify-content: center; font-size: 20px; color: #ccc;">
            📦
          </div>
        </template>
        <template #value>
          <span class="amount" style="font-size: 16px; color: #c91623;">
            ¥{{ q.price?.toFixed(2) }}
          </span>
        </template>
      </van-cell>
      <template #right>
        <div style="display: flex; flex-direction: column; height: 100%; border-radius: 0;">
          <van-button style="flex: 1; width: 64px; border-radius: 0;" type="danger" text="删除" @click="handleDeleteQuote(q)" />
        </div>
      </template>
    </van-swipe-cell>

    <!-- 录入/编辑报价弹窗 -->
    <van-popup v-model:show="quoteDialogVisible" position="bottom" :style="{ height: '60%' }" round>
      <div style="padding: 16px; overflow-y: auto; height: 100%;">
        <h3 style="margin-bottom: 16px;">{{ quoteIsEdit ? '编辑报价' : '录入报价' }}</h3>
        <van-form @submit="handleQuoteSubmit">
          <van-cell-group inset>
            <van-field v-model="quoteForm.product_name" label="商品名称" placeholder="请输入商品名称"
              :rules="[{ required: true, message: '请输入商品名称' }]" />
            <van-field v-model.number="quoteForm.price" label="报价 (¥)" placeholder="0.00" type="number"
              :rules="[{ required: true, message: '请输入报价' }]" />
            <van-field v-model="quoteForm.note" label="备注" placeholder="报价备注" />
          </van-cell-group>
          <div style="margin: 16px;">
            <van-button round block type="primary" native-type="submit" :loading="quoteSubmitting">
              {{ quoteIsEdit ? '保存' : '确认录入' }}
            </van-button>
          </div>
        </van-form>
      </div>
    </van-popup>

    <!-- 导入报价弹窗 -->
    <van-dialog v-model:show="importVisible" title="批量导入报价" show-cancel-button
      @confirm="handleImport">
      <div style="padding: 16px;">
        <van-button size="small" plain type="primary" @click="downloadTemplate" style="margin-bottom: 12px;">
          📥 下载模板
        </van-button>
        <p style="font-size: 12px; color: #999; margin-bottom: 8px;">
          按模板格式填写，商品名称必须与系统中一致
        </p>
        <van-uploader v-model="importFiles" :max-count="1" accept=".xlsx"
          :after-read="onImportRead" />
      </div>
    </van-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { showToast } from '../../utils/toast'
import { useRoute } from 'vue-router'
import api from '../../utils/api'

const route = useRoute()
const supplierId = computed(() => route.params.id)

const supplier = ref({})
const quotes = ref([])
const loading = ref(false)

async function fetchSupplier() {
  try {
    const res = await api.get(`/suppliers/${supplierId.value}`)
    supplier.value = res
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
  return new Date(t).toLocaleString('zh-CN', {
    month: '2-digit', day: '2-digit',
    hour: '2-digit', minute: '2-digit'
  })
}

// --- 报价弹窗 ---
const quoteDialogVisible = ref(false)
const quoteIsEdit = ref(false)
const quoteEditingId = ref(null)
const quoteSubmitting = ref(false)
const quoteForm = reactive({ product_name: '', price: null, note: '' })

function showAddQuote() {
  quoteIsEdit.value = false
  quoteEditingId.value = null
  Object.assign(quoteForm, { product_name: '', price: null, note: '' })
  quoteDialogVisible.value = true
}

function showEditQuote(q) {
  quoteIsEdit.value = true
  quoteEditingId.value = q.id
  Object.assign(quoteForm, {
    product_name: q.product_name || '',
    price: q.price || 0,
    note: q.note || ''
  })
  quoteDialogVisible.value = true
}

async function handleQuoteSubmit() {
  if (!quoteForm.product_name || !quoteForm.price) return
  quoteSubmitting.value = true
  try {
    const payload = {
      supplier_id: Number(supplierId.value),
      product_name: quoteForm.product_name,
      price: Number(quoteForm.price) || 0,
      note: quoteForm.note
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
  } catch (e) {
    showToast(e.response?.data?.error || '操作失败')
  } finally {
    quoteSubmitting.value = false
  }
}

// --- 批量选择 ---
const selectMode = ref(false)

function enterSelectMode() {
  selectMode.value = true
  quotes.value.forEach(q => q._checked = false)
}
function exitSelectMode() { selectMode.value = false; quotes.value.forEach(q => q._checked = false) }

const selectedIds = computed(() => quotes.value.filter(q => q._checked).map(q => q.id))

async function handleBatchDelete() {
  const ids = selectedIds.value
  if (ids.length === 0) return
  try {
    await api.post('/supplier-products/batch-delete', { ids })
    showToast(`已删除 ${ids.length} 条报价`)
    exitSelectMode()
    fetchQuotes()
  } catch (e) {
    showToast(e.response?.data?.error || '批量删除失败')
  }
}

async function handleDeleteQuote(q) {
  try {
    await api.delete(`/supplier-products/${q.id}`)
    showToast('已删除')
    fetchQuotes()
  } catch (e) { showToast('删除失败') }
}

// --- 批量导入 ---
const importVisible = ref(false)
const importFiles = ref([])
let importFileBlob = null

async function downloadTemplate() {
  try {
    const blob = await api.get('/supplier-products/template', { responseType: 'blob' })
    const url = window.URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url; a.download = '报价导入模板.xlsx'
    document.body.appendChild(a); a.click(); a.remove()
    window.URL.revokeObjectURL(url)
  } catch (e) { showToast('下载模板失败') }
}

function onImportRead(file) {
  importFileBlob = file.file
}

async function handleImport() {
  if (!importFileBlob) { showToast('请选择文件'); return }
  const fd = new FormData()
  fd.append('file', importFileBlob)
  fd.append('supplier_id', supplierId.value)
  try {
    const res = await api.post('/supplier-products/import', fd, {
      headers: { 'Content-Type': 'multipart/form-data' }
    })
    showToast(res.message || '导入完成')
    importVisible.value = false
    importFiles.value = []
    importFileBlob = null
    fetchQuotes()
  } catch (e) {
    showToast(e.response?.data?.error || '导入失败')
  }
}

onMounted(() => {
  fetchSupplier()
  fetchQuotes()
})
</script>
