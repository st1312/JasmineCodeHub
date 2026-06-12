<template>
  <div class="page-content">
    <div style="display: flex; align-items: center; justify-content: space-between; margin-bottom: 12px;">
      <h3>🚚 供货商管理</h3>
      <van-button type="primary" size="small" icon="plus" @click="showAddDialog">添加</van-button>
    </div>

    <van-search v-model="keyword" placeholder="搜索供货商" @search="onSearch" @clear="onSearch" />

    <van-pull-refresh v-model="refreshing" @refresh="onRefresh">
      <van-list v-model:loading="loading" :finished="finished" finished-text="没有更多了" @load="loadData">
        <van-swipe-cell v-for="item in list" :key="item.id">
          <van-cell :title="item.name" is-link @click="goDetail(item)">
            <template #label>
              <div style="font-size: 12px;">
                联系人：{{ item.contact || '-' }} | 电话：{{ item.phone || '-' }}
              </div>
            </template>
          </van-cell>
          <template #right>
            <van-button square type="warning" text="编辑" @click="showEditDialog(item)" />
            <van-button square type="danger" text="删除" @click="handleDelete(item)" />
          </template>
        </van-swipe-cell>
      </van-list>
    </van-pull-refresh>

    <div v-if="!loading && list.length === 0 && !refreshing" class="empty-state">
      <div class="empty-icon">🚚</div>
      <p>暂无供货商</p>
    </div>

    <!-- 添加/编辑弹窗 -->
    <van-popup v-model:show="dialogVisible" position="bottom" :style="{ height: '65%' }" round>
      <div style="padding: 16px;">
        <h3 style="margin-bottom: 16px;">{{ isEdit ? '编辑供货商' : '添加供货商' }}</h3>
        <van-form @submit="handleSubmit">
          <van-cell-group inset>
            <van-field v-model="form.name" label="名称" placeholder="供货商名称"
              :rules="[{ required: true, message: '请输入名称' }]" />
            <van-field v-model="form.contact" label="联系人" placeholder="联系人姓名" />
            <van-field v-model="form.phone" label="电话" placeholder="联系电话" />
            <van-field v-model="form.address" label="地址" placeholder="地址" />
          </van-cell-group>
          <div style="margin: 16px;">
            <van-button round block type="primary" native-type="submit" :loading="submitting">
              {{ isEdit ? '保存' : '添加' }}
            </van-button>
          </div>
        </van-form>
      </div>
    </van-popup>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { showConfirmDialog } from 'vant'
import { showToast } from '../../utils/toast'
import api from '../../utils/api'

const router = useRouter()
const list = ref([])
const keyword = ref('')
const page = ref(1)
const loading = ref(false)
const finished = ref(false)
const refreshing = ref(false)
const dialogVisible = ref(false)
const isEdit = ref(false)
const editingId = ref(null)
const submitting = ref(false)
const form = reactive({ name: '', contact: '', phone: '', address: '' })

async function loadData() {
  if (refreshing.value) { page.value = 1; finished.value = false }
  loading.value = true
  try {
    const res = await api.get('/suppliers', {
      params: { keyword: keyword.value, page: page.value, page_size: 20 }
    })
    if (refreshing.value) list.value = res.data || []
    else list.value = [...list.value, ...(res.data || [])]
    finished.value = list.value.length >= res.total
    page.value++
  } catch (e) { showToast('加载失败') }
  finally { loading.value = false; refreshing.value = false }
}

function onSearch() { list.value = []; page.value = 1; finished.value = false; loadData() }
function onRefresh() { refreshing.value = true; onSearch() }
function goDetail(item) { router.push(`/merchant/suppliers/${item.id}`) }

function showAddDialog() {
  isEdit.value = false; editingId.value = null
  Object.assign(form, { name: '', contact: '', phone: '', address: '' })
  dialogVisible.value = true
}
function showEditDialog(item) {
  isEdit.value = true; editingId.value = item.id
  Object.assign(form, { name: item.name, contact: item.contact, phone: item.phone, address: item.address })
  dialogVisible.value = true
}
async function handleSubmit() {
  if (!form.name) return
  submitting.value = true
  try {
    if (isEdit.value) {
      await api.put(`/suppliers/${editingId.value}`, form)
      showToast('保存成功')
    } else {
      await api.post('/suppliers', form)
      showToast('添加成功')
    }
    dialogVisible.value = false
    onRefresh()
  } catch (e) { showToast(e.response?.data?.error || '操作失败') }
  finally { submitting.value = false }
}

async function handleDelete(item) {
  try {
    await showConfirmDialog({ title: '确认删除', message: `确定删除「${item.name}」？` })
    await api.delete(`/suppliers/${item.id}`)
    showToast('已删除')
    onRefresh()
  } catch (e) { /* 取消 */ }
}
</script>
