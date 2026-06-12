<template>
  <div class="page-content">
    <div style="display: flex; align-items: center; justify-content: space-between; margin-bottom: 12px;">
      <h3>👥 客户管理</h3>
      <van-button type="primary" size="small" icon="plus" @click="showAddDialog">添加客户</van-button>
    </div>

    <van-search v-model="keyword" placeholder="搜索客户姓名或电话" @search="onSearch" @clear="onSearch" />

    <van-pull-refresh v-model="refreshing" @refresh="onRefresh">
      <van-list v-model:loading="loading" :finished="finished" finished-text="没有更多了" @load="loadCustomers">
        <van-swipe-cell v-for="item in list" :key="item.id">
          <van-cell :title="item.name" :label="'电话：' + item.phone" is-link @click="goDetail(item)">
            <template #value>
              <span v-if="item.has_account" class="role-tag role-customer">已开通</span>
              <span v-else style="color: #969799; font-size: 12px;">未开通</span>
            </template>
          </van-cell>
          <template #right>
            <van-button square type="danger" text="删除" @click="handleDelete(item)" />
          </template>
        </van-swipe-cell>
      </van-list>
    </van-pull-refresh>

    <div v-if="!loading && list.length === 0 && !refreshing" class="empty-state">
      <div class="empty-icon">👥</div>
      <p>暂无客户，点击右上角添加</p>
    </div>

    <!-- 添加客户弹窗 -->
    <van-popup v-model:show="dialogVisible" position="bottom" :style="{ height: '70%' }" round>
      <div style="padding: 16px;">
        <h3 style="margin-bottom: 16px;">添加客户</h3>
        <van-form @submit="handleAddCustomer">
          <van-cell-group inset>
            <van-field v-model="addForm.name" label="客户姓名" placeholder="请输入姓名"
              :rules="[{ required: true, message: '请输入客户姓名' }]" />
            <van-field v-model="addForm.phone" label="手机号" placeholder="请输入手机号"
              :rules="[{ required: true, message: '请输入手机号' }]" />
            <van-field v-model="addForm.address" label="地址" placeholder="请输入地址" />
            <van-field v-model="addForm.password" label="登录密码" placeholder="留空则不创建登录账号"
              type="password" />
          </van-cell-group>
          <div style="margin: 16px;">
            <van-button round block type="primary" native-type="submit" :loading="submitting">
              确认添加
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
const submitting = ref(false)

const addForm = reactive({ name: '', phone: '', address: '', password: '' })

async function loadCustomers() {
  if (refreshing.value) { page.value = 1; finished.value = false }
  loading.value = true
  try {
    const res = await api.get('/customers', {
      params: { keyword: keyword.value, page: page.value, page_size: 10 }
    })
    if (refreshing.value) list.value = res.data || []
    else list.value = [...list.value, ...(res.data || [])]
    finished.value = list.value.length >= res.total
    page.value++
  } catch (e) {
    showToast('加载失败')
  } finally {
    loading.value = false
    refreshing.value = false
  }
}

function onSearch() { list.value = []; page.value = 1; finished.value = false; loadCustomers() }
function onRefresh() { refreshing.value = true; onSearch() }
function goDetail(item) { router.push(`/merchant/customers/${item.id}`) }

function showAddDialog() {
  Object.assign(addForm, { name: '', phone: '', address: '', password: '' })
  dialogVisible.value = true
}

async function handleAddCustomer() {
  if (!addForm.name || !addForm.phone) return
  submitting.value = true
  try {
    await api.post('/customers', addForm)
    showToast('添加成功')
    dialogVisible.value = false
    onRefresh()
  } catch (e) {
    showToast(e.response?.data?.error || '添加失败')
  } finally {
    submitting.value = false
  }
}

async function handleDelete(item) {
  try {
    await showConfirmDialog({
      title: '确认删除',
      message: `确定要删除客户「${item.name}」吗？`
    })
    await api.delete(`/customers/${item.id}`)
    showToast('删除成功')
    onRefresh()
  } catch (e) { /* 取消 */ }
}
</script>
