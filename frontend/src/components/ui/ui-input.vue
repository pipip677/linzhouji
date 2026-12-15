<template>
  <view class="ui-input-wrap">
    <text v-if="label" class="label">{{ label }}</text>
    <input
      class="ui-input"
      :class="{ monospace }"
      :value="modelValue"
      :type="type"
      :placeholder="placeholder"
      :maxlength="maxlength"
      :disabled="disabled"
      placeholder-style="color:#89988f"
      @input="onInput"
      @confirm="emit('confirm')"
    />
  </view>
</template>
<script setup lang="ts">
withDefaults(
  defineProps<{
    modelValue: string
    label?: string
    type?: 'text' | 'number'
    placeholder?: string
    maxlength?: number
    disabled?: boolean
    monospace?: boolean
  }>(),
  { type: 'text', maxlength: 140, disabled: false, monospace: false },
)
const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
  (e: 'confirm'): void
}>()
function onInput(event: Event & { detail?: { value: string } }) {
  emit('update:modelValue', String(event.detail?.value ?? ''))
}
</script>
<style scoped>
.label {
  display: block;
  margin-bottom: 16rpx;
  color: var(--ui-secondary);
  font-size: 25rpx;
  font-weight: 500;
}
.ui-input {
  width: 100%;
  height: 98rpx;
  padding: 0 24rpx;
  color: var(--ui-text);
  font-size: 29rpx;
  background: linear-gradient(145deg, rgba(255, 255, 255, 0.92), rgba(233, 242, 237, 0.72));
  border: 1px solid var(--ui-border);
  border-radius: 22rpx;
  box-shadow: inset 0 2rpx 4rpx rgba(45, 83, 58, 0.035), 0 1rpx 0 rgba(255, 255, 255, 0.9);
}
.monospace {
  height: 112rpx;
  text-align: center;
  font-family: 'SFMono-Regular', Consolas, monospace;
  font-size: 40rpx;
  font-weight: 600;
  letter-spacing: 8rpx;
}
</style>
