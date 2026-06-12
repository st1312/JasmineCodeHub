<template>
  <view class="tab-bar">
    <view
      v-for="tab in tabs"
      :key="tab.key"
      class="tab-item"
      :class="{ active: current === tab.key }"
      @click="onTabClick(tab)"
    >
      <text class="tab-icon">{{ tab.icon }}</text>
      <text class="tab-label">{{ tab.label }}</text>
    </view>
  </view>
</template>

<script setup>
const props = defineProps({
  current: { type: String, default: 'home' }
})

const emit = defineEmits(['change'])

const tabs = [
  { key: 'home', label: '我的账单', icon: '📋', page: '/pages/customer/home' },
  { key: 'profile', label: '我的', icon: '👤', page: '/pages/customer/profile' }
]

function onTabClick(tab) {
  if (tab.key === props.current) return
  emit('change', tab)
  uni.reLaunch({ url: tab.page })
}
</script>

<style scoped>
.tab-bar {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  display: flex;
  background: #fff;
  border-top: 1px solid #ebedf0;
  z-index: 1000;
  padding-bottom: env(safe-area-inset-bottom);
}
.tab-item {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 6px 0;
  cursor: pointer;
}
.tab-icon {
  font-size: 20px;
  margin-bottom: 2px;
}
.tab-label {
  font-size: 11px;
  color: #969799;
}
.tab-item.active .tab-label {
  color: #c91623;
}
</style>
