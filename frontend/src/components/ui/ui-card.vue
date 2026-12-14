<template>
  <view class="ui-card" :class="[tone, { compact }]" @click="emit('click')">
    <slot />
  </view>
</template>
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
  border-radius: 32rpx;
}
.primary {
  color: #fff;
  background: var(--ui-primary-dark);
  border-color: transparent;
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
  border-radius: 24rpx;
}
</style>
