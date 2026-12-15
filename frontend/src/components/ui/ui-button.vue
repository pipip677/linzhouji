<template>
  <button
    class="ui-button"
    :class="[variant, size, { block, 'is-disabled': disabled || loading }]"
    :disabled="disabled || loading"
    :loading="loading"
    :open-type="openType"
    @click="emit('click')"
  >
    <slot />
  </button>
</template>
<script setup lang="ts">
withDefaults(
  defineProps<{
    variant?: 'primary' | 'secondary' | 'ghost' | 'light' | 'danger'
    size?: 'normal' | 'small'
    block?: boolean
    disabled?: boolean
    loading?: boolean
    openType?: 'share'
  }>(),
  {
    variant: 'primary',
    size: 'normal',
    block: true,
    disabled: false,
    loading: false,
  },
)
const emit = defineEmits<{ (e: 'click'): void }>()
</script>
<style scoped>
.ui-button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 10rpx;
  min-height: 94rpx;
  margin: 0;
  padding: 0 30rpx;
  color: #fff;
  font-size: 29rpx;
  font-weight: 600;
  line-height: 1.4;
  border: 1px solid rgba(240, 255, 245, 0.28);
  border-radius: 24rpx;
  background: linear-gradient(145deg, #438465, #1c5945);
  box-shadow: inset 0 2rpx 0 rgba(255, 255, 255, 0.25), 0 8rpx 22rpx rgba(29, 79, 52, 0.12);
  transition: transform 150ms ease, opacity 150ms ease;
}
.ui-button::after {
  border: 0;
}
.block {
  display: flex;
  width: 100%;
}
.small {
  min-height: 66rpx;
  padding: 0 22rpx;
  font-size: 24rpx;
  border-radius: 18rpx;
}
.secondary {
  color: var(--ui-primary);
  background: linear-gradient(145deg, rgba(250, 255, 251, 0.92), rgba(218, 236, 224, 0.84));
  border-color: var(--ui-glass-edge);
  box-shadow: inset 0 2rpx 0 #fff, 0 5rpx 15rpx rgba(33, 73, 51, 0.055);
}
.ghost {
  color: var(--ui-secondary);
  background: transparent;
  border-color: transparent;
  box-shadow: none;
}
.light {
  color: var(--ui-primary-dark);
  background: var(--ui-glass-fill);
  border-color: var(--ui-glass-edge);
  box-shadow: var(--ui-glass-shadow);
}
.danger {
  color: var(--ui-danger);
  background: var(--ui-danger-soft);
}
.ui-button.is-disabled {
  opacity: 0.45;
}
.ui-button:active {
  opacity: 0.8;
  transform: scale(0.98);
}
</style>
