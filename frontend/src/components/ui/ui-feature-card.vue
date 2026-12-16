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
    tone?: 'forest' | 'sage' | 'midnight'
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
/* 三种主题共享卡片结构；新增主题必须加进这里，否则会丢 padding/圆角/裁切。 */
.feature-card.forest,
.feature-card.sage,
.feature-card.midnight {
  --feature-secondary: #bfd7ca;
  position: relative;
  overflow: hidden;
  padding: 34rpx;
  color: #fff;
  background: linear-gradient(145deg, rgba(58, 115, 85, 0.98), rgba(17, 58, 43, 0.99));
  border: 1px solid rgba(221, 245, 229, 0.46);
  border-radius: 42rpx;
  -webkit-backdrop-filter: blur(14px) saturate(135%);
  backdrop-filter: blur(14px) saturate(135%);
  box-shadow: inset 0 2rpx 0 rgba(255, 255, 255, 0.28), 0 18rpx 46rpx rgba(20, 62, 49, 0.16);
}
.feature-card::before {
  position: absolute;
  inset: 0;
  border-radius: inherit;
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.15), transparent 38%, transparent 78%, rgba(255, 255, 255, 0.055));
  pointer-events: none;
  content: '';
}
.feature-card.sage {
  --feature-secondary: #607c6b;
  color: var(--ui-primary-dark);
  background: linear-gradient(145deg, rgba(255, 255, 247, 0.95), rgba(221, 237, 216, 0.88));
  border-color: rgba(255, 255, 255, 0.94);
  box-shadow: inset 0 2rpx 0 #fff, 0 18rpx 46rpx rgba(27, 57, 38, 0.1);
}
.feature-card.midnight {
  --feature-secondary: #c7b78f;
  color: #f7efdd;
  background:
    radial-gradient(ellipse at 82% 18%, rgba(214, 173, 83, 0.18), transparent 48%),
    linear-gradient(145deg, #1b2542 0%, #0b1124 62%, #080d1c 100%);
  border-color: rgba(222, 192, 126, 0.38);
  box-shadow: inset 0 2rpx 0 rgba(255, 244, 206, 0.16), 0 18rpx 46rpx rgba(10, 16, 34, 0.24);
}
.feature-card.is-focused {
  box-shadow: inset 0 2rpx 0 rgba(255, 255, 255, 0.38), inset 0 -1rpx 0 rgba(255, 255, 255, 0.09), 0 22rpx 44rpx rgba(20, 62, 49, 0.19);
}
.feature-card.sage.is-preview {
  background: linear-gradient(155deg, #f4faee, #cbdcc1);
  border-color: #b1c7a6;
  box-shadow: inset 0 3rpx 0 rgba(255, 255, 255, 0.95), 0 7rpx 24rpx rgba(43, 78, 40, 0.1);
}
.feature-card.forest.is-preview {
  background: linear-gradient(155deg, #5e8c70, #355c47);
  border-color: #6d927a;
}
.feature-card.midnight.is-preview {
  background: linear-gradient(155deg, #283351, #11182d);
  border-color: rgba(222, 192, 126, 0.28);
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
.forest .feature-grip,
.midnight .feature-grip {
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
.midnight .feature-dot {
  background: #d8b873;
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
  background: linear-gradient(145deg, rgba(245, 255, 233, 0.96), rgba(217, 239, 197, 0.9));
  border: 1px solid rgba(255, 255, 255, 0.58);
  box-shadow: inset 0 2rpx 0 rgba(255, 255, 255, 0.84), 0 6rpx 16rpx rgba(8, 40, 25, 0.08);
  border-radius: 24rpx;
  font-size: 28rpx;
  font-weight: 600;
}
.sage .feature-action {
  color: #fff;
  background: linear-gradient(145deg, #4c8868, #20543d);
  border-color: rgba(229, 248, 232, 0.36);
  box-shadow: inset 0 2rpx 0 rgba(255, 255, 255, 0.23), 0 6rpx 18rpx rgba(31, 76, 48, 0.12);
}
.midnight .feature-action {
  color: #2c2413;
  background: linear-gradient(145deg, #f0d99c, #cda554);
  border-color: rgba(255, 241, 196, 0.62);
  box-shadow: inset 0 2rpx 0 rgba(255, 250, 226, 0.7), 0 6rpx 18rpx rgba(0, 0, 0, 0.22);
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
