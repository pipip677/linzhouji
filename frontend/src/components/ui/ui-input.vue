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
  background: var(--ui-inset);
  border: 1px solid var(--ui-border);
  border-radius: 22rpx;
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
