<template>
  <view></view>
</template>

<script setup>
import { onLaunch } from '@dcloudio/uni-app'
import { useAuthStore } from '@/stores/auth'

onLaunch(() => {
  // 初始化时从存储中恢复登录状态
  const authStore = useAuthStore()
  authStore.restore()
})
</script>

<style>
/* 全局样式 */
page {
  height: 100%;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', sans-serif;
  background-color: #f5f5f5;
  color: #333;
  -webkit-font-smoothing: antialiased;
}

/* 角色标签 */
.role-tag {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 2px;
  font-size: 11px;
}
.role-merchant {
  background: #fff2f2;
  color: #c91623;
}
.role-customer {
  background: #f0f0f0;
  color: #666;
}

/* 清账标签 */
.settled-tag {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 2px;
  font-size: 11px;
}
.settled-yes {
  background: #f0f0f0;
  color: #999;
}
.settled-no {
  background: #fff2f2;
  color: #c91623;
}

/* 金额 */
.amount {
  font-family: 'DIN', 'Menlo', 'Monaco', monospace;
  font-weight: 600;
}
.amount-income {
  color: #c91623;
}
.amount-expense {
  color: #333;
}

/* 页面通用 */
.page-content {
  padding: 12px;
  padding-bottom: 60px;
}
.page-content-no-tab {
  padding: 12px;
}

/* 统计卡片 */
.stat-card {
  background: #fff;
  border-radius: 8px;
  padding: 16px;
  margin-bottom: 10px;
}
.stat-card .stat-label {
  font-size: 13px;
  color: #999;
  margin-bottom: 4px;
}
.stat-card .stat-value {
  font-size: 24px;
  font-weight: 600;
  color: #333;
}

/* 空状态 */
.empty-state {
  text-align: center;
  padding: 48px 20px;
  color: #ccc;
}
.empty-state .empty-icon {
  font-size: 48px;
  margin-bottom: 12px;
}

/* 列表卡片样式 */
.list-card {
  background: #fff;
  border-radius: 8px;
  margin-bottom: 8px;
  overflow: hidden;
}

/* 按钮主题色 */
.btn-primary {
  background: linear-gradient(135deg, #e2231a, #c91623);
  color: #fff;
  border: none;
}
.btn-primary[plain] {
  background: transparent;
  color: #c91623;
  border: 1px solid #c91623;
}

/* 表单输入样式 */
.uni-input {
  background: #f7f8fa;
  border-radius: 4px;
  padding: 12px 14px;
  font-size: 15px;
  width: 100%;
  border: none;
  outline: none;
}

/* 页面标题 */
.page-title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}
.page-title-row h3 {
  font-size: 16px;
  font-weight: 600;
}
</style>
