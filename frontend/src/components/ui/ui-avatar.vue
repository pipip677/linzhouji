<template>
  <view class="ui-avatar" :class="[size, tone]" @click="emit('click')">
    <image v-if="src" :src="src" mode="aspectFill" />
    <text v-else>{{ initial }}</text>
  </view>
</template>
<script setup lang="ts">
import { computed } from 'vue'
const props = withDefaults(
  defineProps<{
    name: string
    src?: string
    size?: 'normal' | 'small' | 'large'
    tone?: 'green' | 'warm'
  }>(),
  { size: 'normal', tone: 'green' },
)
const emit = defineEmits<{ (e: 'click'): void }>()
const initial = computed(() => Array.from(props.name.trim())[0] || '人')
</script>
<style scoped>
.ui-avatar {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 84rpx;
  height: 84rpx;
  border-radius: 27rpx;
  color: var(--ui-primary);
  background: var(--ui-primary-soft);
  font-size: 34rpx;
  font-weight: 600;
  overflow: hidden;
}
.ui-avatar image {
  width: 100%;
  height: 100%;
}
.small {
  width: 64rpx;
  height: 64rpx;
  font-size: 28rpx;
  border-radius: 22rpx;
}
.large {
  width: 116rpx;
  height: 116rpx;
  font-size: 44rpx;
  border-radius: 38rpx;
}
.warm {
  color: var(--ui-warm);
  background: var(--ui-warm-soft);
}
</style>
