<template>
  <view class="page-content" style="padding-bottom: 70px;">
    <view class="page-title-row">
      <text style="font-size: 16px; font-weight: 600;">👥 客户管理</text>
      <view style="display: flex; gap: 6px; align-items: center;">
        <button class="mini-btn mini-btn-primary" @click="showAddDialog">添加客户</button>
      </view>
    </view>

    <view class="search-bar">
      <input class="search-input" v-model="keyword" placeholder="搜索客户姓名或电话" @confirm="onSearch" />
      <text class="search-btn" @click="onSearch">搜索</text>
    </view>

    <scroll-view scroll-y class="list-scroll" @scrolltolower="loadMore">
      <view v-for="item in list" :key="item.id" class="customer-item" @click="goDetail(item)">
        <view style="flex: 1;">
          <view style="display: flex; align-items: center; gap: 8px;">
            <text style="font-size: 15px; font-weight: 500;">{{ item.name }}</text>
            <text v-if="item.has_account" class="role-tag role-customer">已开通</text>
            <text v-else style="color: #969799; font-size: 12px;">未开通</text>
          </view>
          <text style="font-size: 13px; color: #969799;">📱 {{ item.phone }}</text>
        </view>
        <text style="color: #ccc; font-size: 16px;">›</text>
      </view>
    </scroll-view>

    <view v-if="!loading && list.length === 0 && !refreshing" class="empty-state">
      <view class="empty-icon">👥</view>
      <text>暂无客户，点击右上角添加</text>
    </view>

    <!-- 添加客户弹窗 -->
    <view class="modal-overlay" v-if="dialogVisible" @click="dialogVisible = false" @touchmove.stop.prevent>
      <view class="modal-content" @click.stop @touchmove.stop>
        <text style="font-size: 16px; font-weight: 600; margin-bottom: 16px; display: block;">添加客户</text>
        <text style="position: absolute; top: 16px; right: 16px; font-size: 20px; color: #999; z-index: 1;" @click="dialogVisible = false">×</text>
        <view class="form-group">
          <input class="form-input" v-model="addForm.name" placeholder="客户姓名" />
        </view>
        <view class="form-group">
          <input class="form-input" v-model="addForm.phone" placeholder="手机号" />
        </view>
        <view class="form-group">
          <input class="form-input" v-model="addForm.address" placeholder="地址" />
        </view>
        <view class="form-group">
          <input class="form-input" v-model="addForm.password" placeholder="登录密码（留空则不创建账号）" password />
        </view>
        <button class="submit-btn" @click="handleAddCustomer" :loading="submitting" :disabled="submitting">
          {{ submitting ? '提交中...' : '确认添加' }}
        </button>
        <view style="height: 40px;"></view>
      </view>
    </view>

    <MerchantTabBar current="customers" />
  </view>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { onPullDownRefresh } from '@dcloudio/uni-app'
import api from '@/utils/api'
import { showToast, showConfirm } from '@/utils/toast'
import MerchantTabBar from '@/components/MerchantTabBar.vue'

const list = ref([])
const keyword = ref('')
const page = ref(1)
const loading = ref(false)
const refreshing = ref(false)
const dialogVisible = ref(false)
const submitting = ref(false)
const addForm = ref({ name: '', phone: '', address: '', password: '' })

async function loadCustomers() {
  loading.value = true
  try {
    const res = await api.get('/customers', {
      data: { keyword: keyword.value, page: page.value, page_size: 10 }
    })
    if (page.value === 1) list.value = res.data || []
    else list.value = [...list.value, ...(res.data || [])]
    page.value++
  } catch (e) { showToast('加载失败') }
  finally { loading.value = false; refreshing.value = false }
}

function loadMore() {
  if (!loading.value) loadCustomers()
}

function onSearch() { page.value = 1; list.value = []; loadCustomers() }

function goDetail(item) {
  uni.navigateTo({ url: '/pages/merchant/customer-detail?id=' + item.id })
}

function showAddDialog() {
  Object.assign(addForm, { name: '', phone: '', address: '', password: '' })
  dialogVisible.value = true
}

async function handleAddCustomer() {
  if (!addForm.value.name || !addForm.value.phone) { showToast('请填写姓名和手机号'); return }
  submitting.value = true
  try {
    await api.post('/customers', addForm.value)
    showToast('添加成功')
    dialogVisible.value = false
    onSearch()
  } catch (e) {
    showToast(e.response?.data?.error || '添加失败')
  } finally {
    submitting.value = false
  }
}

async function handleDelete(item) {
  try {
    await showConfirm('确认删除', `确定要删除客户「${item.name}」吗？`)
    await api.delete(`/customers/${item.id}`)
    showToast('删除成功')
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
.customer-item {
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
  padding: 6px 12px; font-size: 12px; border: 1px solid #ccc; border-radius: 4px;
  background: #fff; color: #333;
}
.mini-btn-primary { color: #fff; background: #c91623; border-color: #c91623; }
.form-group { margin-bottom: 12px; }
.form-input {
  background: #f7f8fa; border-radius: 4px; padding: 12px 14px; font-size: 15px; width: 100%;
  border: none; outline: none; box-sizing: border-box; height: 44px;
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
.popup-content {
  background: #fff; border-radius: 16px 16px 0 0; width: 100%; overflow: hidden;
}
/* 添加/编辑弹窗 */
.modal-overlay {
  position: fixed; top: 0; left: 0; right: 0; bottom: 0;
  background: rgba(0,0,0,0.5); z-index: 999;
  display: flex; align-items: flex-end; justify-content: center;
}
.modal-content {
  background: #fff; border-radius: 16px 16px 0 0; width: 100%;
  max-height: 65vh; overflow-y: auto;
  padding: 16px; position: relative;
  -webkit-overflow-scrolling: touch;
}
</style>
