<template>
  <view class="ui-theme ui-page" :class="{ 'has-tabs': activeTab }">
    <view class="ui-container"><slot /></view>
    <view v-if="activeTab" class="ui-tabbar">
      <button
        class="tab"
        :class="{ active: activeTab === 'home' }"
        @click="navigate('home')"
      >
        <view class="tab-dot" />
        <text>首页</text>
      </button>
      <button
        class="tab"
        :class="{ active: activeTab === 'mine' }"
        @click="navigate('mine')"
      >
        <view class="tab-dot" />
        <text>我的</text>
      </button>
    </view>
  </view>
</template>
<script setup lang="ts">
import { onMounted } from 'vue'

const props = withDefaults(defineProps<{ activeTab?: 'home' | 'mine' }>(), {})
onMounted(() => {
  // 使用原生标签页路由保留页面状态，底栏继续沿用公共组件外观。
  if (props.activeTab) uni.hideTabBar({ animation: false })
})
function navigate(tab: 'home' | 'mine') {
  if (tab === props.activeTab) return
  uni.switchTab({ url: tab === 'home' ? '/pages/index/index' : '/pages/mine/index' })
}
</script>
<style>
@import './theme.css';
</style>
<style scoped>
.ui-page {
  min-height: 100vh;
  background:
    radial-gradient(ellipse at 0% 0%, rgba(215, 235, 220, 0.8), transparent 46%),
    radial-gradient(ellipse at 100% 35%, rgba(245, 237, 214, 0.46), transparent 42%),
    var(--ui-bg);
  padding-bottom: calc(48rpx + env(safe-area-inset-bottom));
}
.ui-container {
  width: 100%;
  max-width: 560px;
  margin: 0 auto;
  padding: 36rpx 32rpx;
}
.has-tabs {
  padding-bottom: calc(156rpx + env(safe-area-inset-bottom));
}
.ui-tabbar {
  position: fixed;
  left: 50%;
  bottom: calc(24rpx + env(safe-area-inset-bottom));
  z-index: 60;
  display: flex;
  width: calc(100% - 64rpx);
  max-width: 496px;
  padding: 12rpx;
  transform: translateX(-50%);
  border: 1px solid var(--ui-glass-edge);
  border-radius: 34rpx;
  background: linear-gradient(145deg, rgba(255, 255, 255, 0.92), rgba(240, 248, 243, 0.76));
  -webkit-backdrop-filter: blur(18px) saturate(150%);
  backdrop-filter: blur(18px) saturate(150%);
  box-shadow: var(--ui-glass-shadow), 0 10rpx 38rpx rgba(25, 58, 42, 0.09);
}
.tab {
  display: flex;
  flex: 1;
  align-items: center;
  justify-content: center;
  gap: 14rpx;
  margin: 0;
  padding: 0;
  height: 76rpx;
  color: var(--ui-secondary);
  font-size: 28rpx;
  font-weight: 600;
  background: transparent;
  border-radius: 24rpx;
  transition: color 180ms ease, background 180ms ease, box-shadow 180ms ease;
}
.tab::after {
  border: 0;
}
.tab.active {
  color: var(--ui-primary);
  background: linear-gradient(145deg, rgba(221, 239, 226, 0.94), rgba(227, 240, 231, 0.62));
  box-shadow: inset 0 2rpx 0 rgba(255, 255, 255, 0.9), 0 4rpx 12rpx rgba(31, 78, 53, 0.06);
}
.tab-dot {
  width: 10rpx;
  height: 10rpx;
  border-radius: 50%;
  background: currentColor;
  opacity: 0.35;
}
.active .tab-dot {
  opacity: 1;
}
</style>
