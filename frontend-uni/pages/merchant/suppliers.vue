<template>
  <view class="page-content" style="padding-bottom: 70px;">
    <view class="page-title-row">
      <text style="font-size: 16px; font-weight: 600;">🚚 供货商管理</text>
      <view style="display: flex; gap: 6px; align-items: center;">
        <button class="mini-btn mini-btn-primary" @click="showAddDialog">添加</button>
      </view>
    </view>

    <view class="search-bar">
      <input class="search-input" v-model="keyword" placeholder="搜索供货商" @confirm="onSearch" />
      <text class="search-btn" @click="onSearch">搜索</text>
    </view>

    <scroll-view scroll-y class="list-scroll" @scrolltolower="loadMore">
      <view v-for="item in list" :key="item.id" class="supplier-item" @click="goDetail(item)">
        <view style="flex: 1;">
          <text style="font-size: 15px; font-weight: 500;">{{ item.name }}</text>
          <view style="font-size: 12px; color: #969799; margin-top: 4px;">
            <text>联系人：{{ item.contact || '-' }} | 电话：{{ item.phone || '-' }}</text>
          </view>
        </view>
        <view style="display: flex; gap: 4px; align-items: center; flex-shrink: 0;">
          <button class="mini-btn" style="border-color: #fa8c16; color: #fa8c16;" @click.stop="showEditDialog(item)">编辑</button>
          <text style="color: #ccc; font-size: 16px; margin-left: 4px;">›</text>
        </view>
      </view>
    </scroll-view>

    <view v-if="!loading && list.length === 0" class="empty-state">
      <view class="empty-icon">🚚</view>
      <text>暂无供货商</text>
    </view>

    <!-- 添加/编辑弹窗 -->
    <view class="popup-overlay" v-if="dialogVisible" @click="dialogVisible = false">
      <view class="popup-content" style="height: 60%;" @click.stop>
        <scroll-view scroll-y style="height: 100%; padding: 16px;">
          <text style="font-size: 16px; font-weight: 600; margin-bottom: 16px; display: block;">{{ isEdit ? '编辑供货商' : '添加供货商' }}</text>
          <form @submit="handleSubmit">
            <view class="form-group">
              <input class="form-input" v-model="form.name" placeholder="供货商名称" />
            </view>
            <view class="form-group">
              <input class="form-input" v-model="form.contact" placeholder="联系人" />
            </view>
            <view class="form-group">
              <input class="form-input" v-model="form.phone" placeholder="联系电话" />
            </view>
            <view class="form-group">
              <input class="form-input" v-model="form.address" placeholder="地址" />
            </view>
            <button class="submit-btn" form-type="submit" :loading="submitting">
              {{ submitting ? '提交中...' : (isEdit ? '保存' : '添加') }}
            </button>
          </form>
        </scroll-view>
      </view>
    </view>

    <MerchantTabBar current="suppliers" />
  </view>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { onPullDownRefresh } from '@dcloudio/uni-app'
import api from '@/utils/api'
import { showToast, showConfirm } from '@/utils/toast'
import MerchantTabBar from '@/components/MerchantTabBar.vue'

const list = ref([])
const keyword = ref('')
const page = ref(1)
const loading = ref(false)
const dialogVisible = ref(false)
const isEdit = ref(false)
const editingId = ref(null)
const submitting = ref(false)
const form = reactive({ name: '', contact: '', phone: '', address: '' })

async function loadData() {
  loading.value = true
  try {
    const res = await api.get('/suppliers', {
      data: { keyword: keyword.value, page: page.value, page_size: 20 }
    })
    if (page.value === 1) list.value = res.data || []
    else list.value = [...list.value, ...(res.data || [])]
    page.value++
  } catch (e) { showToast('加载失败') }
  finally { loading.value = false }
}

function loadMore() {
  if (!loading.value) loadData()
}

function onSearch() { page.value = 1; list.value = []; loadData() }

function goDetail(item) {
  uni.navigateTo({ url: '/pages/merchant/supplier-detail?id=' + item.id })
}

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
    onSearch()
  } catch (e) { showToast(e.response?.data?.error || '操作失败') }
  finally { submitting.value = false }
}
async function handleDelete(item) {
  try {
    await showConfirm('确认删除', `确定删除「${item.name}」？`)
    await api.delete(`/suppliers/${item.id}`)
    showToast('已删除')
    onSearch()
  } catch (e) { /* 取消 */ }
}

onMounted(onSearch)

// 下拉刷新
onPullDownRefresh(() => {
  onSearch()
  uni.stopPullDownRefresh()
})
</script>

<style scoped>
.list-scroll { height: calc(100vh - 180px); }
.supplier-item {
  display: flex; align-items: center; justify-content: space-between;
  background: #fff; border-radius: 8px; padding: 14px 16px; margin-bottom: 8px;
}
.search-bar {
  display: flex; align-items: center; background: #fff; border-radius: 4px; padding: 0 8px; margin-bottom: 12px;
}
.search-input { flex: 1; padding: 10px 8px; font-size: 14px; border: none; outline: none; }
.search-btn { padding: 0 8px; color: #c91623; font-size: 14px; white-space: nowrap; }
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
  width: 100%; height: 44px; border-radius: 22px; font-size: 15px; letter-spacing: 2px;
  color: #fff; background: linear-gradient(135deg, #e2231a, #c91623); border: none;
}
.popup-overlay {
  position: fixed; top: 0; left: 0; right: 0; bottom: 0; background: rgba(0,0,0,0.5);
  z-index: 999; display: flex; align-items: flex-end;
}
.popup-content { background: #fff; border-radius: 16px 16px 0 0; width: 100%; overflow: hidden; }
</style>
