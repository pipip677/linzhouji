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
  position: relative;
  padding: 32rpx;
  color: var(--ui-text);
  background: var(--ui-glass-fill);
  border: 1px solid var(--ui-glass-edge);
  border-radius: var(--ui-card-radius);
  -webkit-backdrop-filter: blur(12px) saturate(130%);
  backdrop-filter: blur(12px) saturate(130%);
  box-shadow: var(--ui-glass-shadow);
}
.primary {
  color: #fff;
  background: linear-gradient(145deg, rgba(48, 105, 78, 0.96), rgba(18, 61, 45, 0.99));
  border-color: rgba(207, 233, 216, 0.38);
  box-shadow: inset 0 2rpx 0 rgba(255, 255, 255, 0.22), 0 16rpx 36rpx rgba(20, 62, 49, 0.14);
}
.soft {
  background: linear-gradient(145deg, rgba(239, 249, 242, 0.94), rgba(218, 234, 223, 0.74));
}
.warm {
  background: linear-gradient(145deg, rgba(255, 251, 240, 0.95), rgba(248, 234, 210, 0.78));
}
.compact {
  padding: 24rpx;
  border-radius: 28rpx;
}
</style>
