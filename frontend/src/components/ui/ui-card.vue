<template>
  <view class="ui-card" :class="[tone, { compact }]" @click="emit('click')">
    <slot />
  </view>
</template>
<script lang="ts">
export default { options: { virtualHost: true, addGlobalClass: true } }
</script>
<script setup lang="ts">
withDefaults(
  defineProps<{
    tone?: 'default' | 'primary' | 'soft' | 'warm'
    compact?: boolean
  }>(),
  { tone: 'default', compact: false },
)
const emit = defineEmits<{ (e: 'click'): void }>()
</script>
<style scoped>
.ui-card {
  padding: 32rpx;
  color: var(--ui-text);
  background: var(--ui-surface);
  border: 1px solid var(--ui-border);
  border-radius: var(--ui-card-radius);
  box-shadow: 0 4rpx 20rpx rgba(23, 51, 36, 0.035);
}
.primary {
  color: #fff;
  background: var(--ui-primary-dark);
  border-color: transparent;
  box-shadow: 0 12rpx 28rpx rgba(20, 62, 49, 0.08);
}
.soft {
  background: var(--ui-primary-soft);
  border-color: transparent;
}
.warm {
  background: var(--ui-warm-soft);
  border-color: transparent;
}
.compact {
  padding: 24rpx;
  border-radius: 28rpx;
}
</style>
