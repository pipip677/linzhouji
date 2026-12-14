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
  border: 1px solid transparent;
  border-radius: 24rpx;
  background: var(--ui-primary);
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
  background: var(--ui-primary-soft);
}
.ghost {
  color: var(--ui-secondary);
  background: transparent;
}
.light {
  color: var(--ui-primary-dark);
  background: #fff;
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
}
</style>
