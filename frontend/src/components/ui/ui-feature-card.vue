<template>
  <view class="feature-card" :class="[tone, { disabled, 'is-focused': focused, 'is-preview': preview }]" @click="select">
    <view v-if="preview" class="feature-grip" aria-hidden="true" />
    <view class="feature-top">
      <view class="feature-eyebrow">
        <view class="feature-dot" />
        <text>{{ eyebrow }}</text>
      </view>
      <text class="feature-arrow">↗</text>
    </view>
    <view class="feature-main">
      <view class="feature-copy">
        <text class="feature-title">{{ title }}</text>
        <text class="feature-description">{{ description }}</text>
      </view>
      <view class="feature-art"><slot name="art" /></view>
    </view>
    <view class="feature-action">
      <text>{{ disabled ? '即将开放' : actionText }}</text>
      <text v-if="!disabled">→</text>
    </view>
    <text v-if="note" class="feature-note">{{ note }}</text>
  </view>
</template>

<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    title: string
    eyebrow: string
    description: string
    actionText: string
    note?: string
    tone?: 'forest' | 'sage'
    disabled?: boolean
    focused?: boolean
    preview?: boolean
  }>(),
  { tone: 'forest', disabled: false },
)
const emit = defineEmits<{ (e: 'click'): void }>()

function select() {
  if (!props.disabled) emit('click')
}
</script>

<style scoped>
.feature-card.forest,
.feature-card.sage {
  --feature-secondary: #bfd7ca;
  position: relative;
  overflow: hidden;
  padding: 34rpx;
  color: #fff;
  background: var(--ui-primary-dark);
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 42rpx;
  box-shadow: 0 14rpx 32rpx rgba(20, 62, 49, 0.09);
}
.feature-card.sage {
  --feature-secondary: #607c6b;
  color: var(--ui-primary-dark);
  background: #f0f5ed;
  border-color: #e3ebde;
  box-shadow: 0 8rpx 24rpx rgba(27, 57, 38, 0.04);
}
.feature-card.is-focused {
  box-shadow: 0 18rpx 36rpx rgba(20, 62, 49, 0.2);
  border-color: rgba(36, 99, 76, 0.18);
}
.feature-card.sage.is-preview {
  background: #dce8d4;
  border-color: #bdcfb2;
}
.feature-card.forest.is-preview {
  background: #426d58;
  border-color: #6d927a;
}
.is-preview .feature-top,
.is-preview .feature-main,
.is-preview .feature-action,
.is-preview .feature-note {
  visibility: hidden;
}
.feature-grip {
  position: absolute;
  top: 22rpx;
  left: 50%;
  width: 56rpx;
  height: 6rpx;
  transform: translateX(-50%);
  border-radius: 8rpx;
  background: rgba(31, 77, 52, 0.26);
}
.feature-grip::after {
  position: absolute;
  top: 12rpx;
  left: 8rpx;
  right: 8rpx;
  height: 5rpx;
  border-radius: 8rpx;
  background: inherit;
  content: '';
}
.forest .feature-grip {
  background: rgba(237, 247, 224, 0.5);
}
.feature-top,
.feature-action {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.feature-eyebrow {
  display: flex;
  align-items: center;
  gap: 12rpx;
  color: var(--feature-secondary);
  font-size: 23rpx;
}
.feature-dot {
  width: 9rpx;
  height: 9rpx;
  border-radius: 50%;
  background: #bed7a7;
}
.sage .feature-dot {
  background: #729275;
}
.feature-arrow {
  color: var(--feature-secondary);
  font-size: 36rpx;
  line-height: 1;
}
.feature-main {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20rpx;
  min-height: 224rpx;
  padding: 28rpx 0;
}
.feature-copy {
  flex: 1;
  min-width: 0;
}
.feature-title {
  display: block;
  font-size: 48rpx;
  font-weight: 650;
  letter-spacing: -1rpx;
  line-height: 1.4;
}
.feature-description {
  display: block;
  margin-top: 16rpx;
  color: var(--feature-secondary);
  font-size: 26rpx;
  line-height: 1.7;
}
.feature-art {
  display: flex;
  flex: 0 0 154rpx;
  align-items: center;
  justify-content: center;
  min-height: 176rpx;
}
.feature-action {
  min-height: 88rpx;
  padding: 20rpx 26rpx;
  color: var(--ui-primary-dark);
  background: #e4f0d8;
  border-radius: 24rpx;
  font-size: 28rpx;
  font-weight: 600;
}
.sage .feature-action {
  color: #fff;
  background: var(--ui-primary);
}
.feature-note {
  display: block;
  margin-top: 20rpx;
  color: var(--feature-secondary);
  font-size: 22rpx;
  line-height: 1.5;
  text-align: center;
}
.disabled {
  opacity: 0.6;
}
</style>
