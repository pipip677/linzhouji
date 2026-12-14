<template>
  <view class="ui-empty">
    <view class="symbol"><text>○</text></view>
    <text class="title">{{ title }}</text>
    <text v-if="description" class="description">{{ description }}</text>
    <view class="action"><slot /></view>
  </view>
</template>
<script setup lang="ts">
defineProps<{ title: string; description?: string }>()
</script>
<style scoped>
.ui-empty {
  padding: 52rpx 24rpx;
  text-align: center;
}
.symbol {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 92rpx;
  height: 92rpx;
  margin: 0 auto 24rpx;
  color: var(--ui-primary);
  background: var(--ui-primary-soft);
  border-radius: 32rpx;
  font-size: 64rpx;
  line-height: 1;
}
.title {
  display: block;
  color: var(--ui-text);
  font-size: 30rpx;
  font-weight: 600;
}
.description {
  display: block;
  margin-top: 14rpx;
  color: var(--ui-secondary);
  font-size: 25rpx;
  line-height: 1.7;
}
.action {
  margin-top: 28rpx;
}
</style>
