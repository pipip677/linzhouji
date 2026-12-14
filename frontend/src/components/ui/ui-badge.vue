<template>
  <view class="ui-badge" :class="tone">
    <view v-if="dot" class="dot" />
    <text><slot /></text>
  </view>
</template>
<script setup lang="ts">
withDefaults(
  defineProps<{
    tone?: 'success' | 'muted' | 'warm' | 'danger'
    dot?: boolean
  }>(),
  { tone: 'success', dot: false },
)
</script>
<style scoped>
.ui-badge {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 8rpx;
  padding: 7rpx 14rpx;
  border-radius: 12rpx;
  color: var(--ui-primary);
  background: var(--ui-primary-soft);
  font-size: 21rpx;
  line-height: 1.4;
  font-weight: 500;
}
.muted {
  color: var(--ui-secondary);
  background: var(--ui-inset);
}
.warm {
  color: var(--ui-warm);
  background: var(--ui-warm-soft);
}
.danger {
  color: var(--ui-danger);
  background: var(--ui-danger-soft);
}
.dot {
  width: 8rpx;
  height: 8rpx;
  border-radius: 50%;
  background: currentColor;
}
</style>
