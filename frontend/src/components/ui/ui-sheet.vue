<template>
  <view class="ui-theme overlay" @click="close">
    <view class="sheet" @click.stop>
      <view class="handle" />
      <view class="head">
        <view class="titles">
          <text class="title">{{ title }}</text>
          <text v-if="description" class="description">{{ description }}</text>
        </view>
        <button class="close" :disabled="busy" @click="close">×</button>
      </view>
      <scroll-view v-if="scrollable" scroll-y class="scroll-body">
        <view class="body"><slot /></view>
      </scroll-view>
      <view v-else class="body"><slot /></view>
    </view>
  </view>
</template>
<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    title: string
    description?: string
    busy?: boolean
    scrollable?: boolean
  }>(),
  { busy: false, scrollable: false },
)
const emit = defineEmits<{ (e: 'close'): void }>()
function close() {
  if (!props.busy) emit('close')
}
</script>
<style>
@import './theme.css';
</style>
<style scoped>
.overlay {
  position: fixed;
  inset: 0;
  z-index: 200;
  display: flex;
  align-items: flex-end;
  justify-content: center;
  background: rgba(17, 35, 26, 0.42);
}
.sheet {
  width: 100%;
  max-width: 560px;
  padding: 16rpx 0 calc(24rpx + env(safe-area-inset-bottom));
  border-radius: 36rpx 36rpx 0 0;
  background: var(--ui-surface);
}
.handle {
  width: 64rpx;
  height: 8rpx;
  margin: 0 auto 24rpx;
  border-radius: 8rpx;
  background: var(--ui-border);
}
.head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 20rpx;
  padding: 0 32rpx 28rpx;
}
.titles {
  flex: 1;
  min-width: 0;
}
.title {
  display: block;
  color: var(--ui-text);
  font-size: 36rpx;
  font-weight: 650;
  line-height: 1.5;
}
.description {
  display: block;
  margin-top: 8rpx;
  color: var(--ui-secondary);
  font-size: 25rpx;
  line-height: 1.6;
}
.close {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 60rpx;
  height: 60rpx;
  margin: 0;
  padding: 0;
  color: var(--ui-secondary);
  font-size: 42rpx;
  line-height: 1;
  border-radius: 50%;
  background: var(--ui-inset);
}
.close::after {
  border: 0;
}
.body {
  padding: 0 32rpx;
}
.scroll-body {
  height: 62vh;
}
</style>
