<template>
  <view class="dice-cup" :class="[`skin-${skin}`, `size-${size}`, { shaking }]" aria-hidden="true">
    <view class="cup-body">
      <view class="cup-fluting" />
      <view class="cup-highlight" />
      <view class="cup-collar" />
      <view class="cup-seal"><view class="seal-diamond" /></view>
    </view>
    <view class="cup-base"><view class="base-line" /></view>
    <view class="cup-top"><view class="top-inset" /><view class="top-glint" /></view>
  </view>
</template>

<script setup lang="ts">
import type { CupSkin } from '../dice'
withDefaults(defineProps<{ skin: CupSkin; size?: 'table' | 'preview' | 'mini'; shaking?: boolean }>(), {
  size: 'table',
  shaking: false,
})
</script>

<style scoped>
/* 使用同一模型的百分比结构，让设置预览与桌面材质保持一致。 */
.dice-cup {
  position: relative;
  width: 410rpx;
  height: 440rpx;
  transform-origin: 50% 88%;
  pointer-events: none;
}
.size-preview { width: 164rpx; height: 176rpx; }
.size-mini { width: 76rpx; height: 82rpx; }
.cup-body {
  position: absolute;
  top: 7%;
  right: 3%;
  bottom: 8%;
  left: 3%;
  overflow: hidden;
  border: 1rpx solid var(--cup-edge);
  border-radius: 14% 14% 15% 15% / 4% 4% 7% 7%;
  background:
    linear-gradient(90deg, rgba(20, 12, 3, 0.28), transparent 12%, rgba(255, 255, 255, 0.24) 29%, rgba(255, 255, 255, 0.03) 50%, rgba(0, 20, 8, 0.1) 84%, rgba(0, 20, 8, 0.26)),
    linear-gradient(180deg, var(--cup-light), var(--cup-mid) 48%, var(--cup-dark));
  box-shadow:
    inset 10rpx 0 16rpx rgba(255, 255, 255, 0.1),
    inset -22rpx 0 28rpx rgba(0, 20, 8, 0.15),
    inset 0 2rpx 1rpx rgba(255, 255, 255, 0.34),
    inset 0 -16rpx 22rpx rgba(0, 20, 8, 0.14);
}
.cup-fluting {
  position: absolute;
  inset: 0;
  opacity: 0.2;
  background: repeating-linear-gradient(90deg, transparent 0%, transparent 6%, rgba(255, 255, 255, 0.09) 6.5%, rgba(0, 25, 10, 0.06) 7%, transparent 8%);
}
.cup-highlight {
  position: absolute;
  top: 7%;
  bottom: 16%;
  left: 18%;
  width: 11%;
  border-radius: 50%;
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.26), rgba(255, 255, 255, 0.08) 58%, transparent);
}
.cup-collar {
  position: absolute;
  top: 47%;
  right: 0.5%;
  left: 0.5%;
  z-index: 3;
  height: 16%;
  border-top: 1rpx solid rgba(255, 255, 255, 0.2);
  border-bottom: 1rpx solid rgba(0, 20, 8, 0.2);
  border-radius: 50%;
  background: linear-gradient(90deg, var(--band-dark), var(--band-light) 35%, var(--band-mid) 66%, var(--band-dark));
  box-shadow: 0 4rpx 7rpx rgba(0, 20, 8, 0.14), inset 0 1rpx 0 rgba(255, 255, 255, 0.18);
}
.cup-seal {
  position: absolute;
  top: 51%;
  left: 50%;
  z-index: 4;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 15%;
  height: 8%;
  transform: translateX(-50%);
  border: 1rpx solid var(--seal-edge);
  border-radius: 50%;
  background: linear-gradient(135deg, var(--seal-light), var(--seal-dark));
  box-shadow: inset 0 2rpx 2rpx rgba(255, 255, 255, 0.32), 0 3rpx 5rpx rgba(0, 20, 8, 0.18);
}
.seal-diamond { width: 26%; height: 42%; border: 1rpx solid var(--seal-mark); border-radius: 2rpx; transform: rotate(45deg); }
.cup-base {
  position: absolute;
  right: 1%;
  bottom: 0;
  left: 1%;
  z-index: 3;
  height: 12%;
  overflow: hidden;
  border: 1rpx solid var(--cup-edge);
  border-radius: 50%;
  background: linear-gradient(180deg, var(--cup-light), var(--cup-mid) 40%, var(--cup-dark));
  box-shadow: inset 0 3rpx 2rpx rgba(255, 255, 255, 0.24), inset 0 -6rpx 8rpx rgba(0, 20, 8, 0.2), 0 8rpx 10rpx rgba(41, 73, 43, 0.1);
}
.base-line { position: absolute; top: 20%; right: 4%; bottom: 24%; left: 4%; border-bottom: 1rpx solid rgba(255, 255, 255, 0.28); border-radius: 50%; }
.cup-top {
  position: absolute;
  top: 0;
  right: 0;
  left: 0;
  z-index: 3;
  height: 14%;
  border: 2rpx solid var(--cup-edge);
  border-radius: 50%;
  background: linear-gradient(90deg, var(--cup-mid), var(--cup-light) 38%, var(--cup-mid) 74%, var(--cup-dark));
  box-shadow: inset 0 4rpx 3rpx rgba(255, 255, 255, 0.35), 0 6rpx 6rpx rgba(0, 20, 8, 0.16);
}
.top-inset {
  position: absolute;
  top: 18%;
  right: 8%;
  bottom: 22%;
  left: 8%;
  border: 1rpx solid rgba(255, 255, 255, 0.24);
  border-radius: 50%;
  background: linear-gradient(90deg, var(--cup-mid), var(--cup-light) 44%, var(--cup-mid));
  box-shadow: inset 0 3rpx 4rpx rgba(0, 20, 8, 0.12);
}
.top-glint { position: absolute; top: 15%; left: 18%; width: 44%; height: 14%; border-radius: 50%; background: linear-gradient(90deg, transparent, rgba(255, 255, 255, 0.52), transparent); }
.skin-gold {
  --cup-light: #eddbac;
  --cup-mid: #c8ab70;
  --cup-dark: #99804e;
  --cup-edge: #e1d0a4;
  --band-light: #65806a;
  --band-mid: #4d6855;
  --band-dark: #354e3d;
  --seal-light: #f1dfb2;
  --seal-dark: #bc9a5b;
  --seal-edge: #e5cb91;
  --seal-mark: #806d42;
}
.skin-jade {
  --cup-light: #a5c4ad;
  --cup-mid: #749c83;
  --cup-dark: #416f57;
  --cup-edge: #bdd0b8;
  --band-light: #527660;
  --band-mid: #365c47;
  --band-dark: #254735;
  --seal-light: #e5d7aa;
  --seal-dark: #baa16b;
  --seal-edge: #e5d5a7;
  --seal-mark: #797047;
}
.skin-cinnabar {
  --cup-light: #d9a393;
  --cup-mid: #b57565;
  --cup-dark: #884e43;
  --cup-edge: #e3baa4;
  --band-light: #975f51;
  --band-mid: #794b40;
  --band-dark: #603a33;
  --seal-light: #efdbad;
  --seal-dark: #c0a06a;
  --seal-edge: #ead1a2;
  --seal-mark: #8c7046;
}
.skin-midnight {
  --cup-light: #a4b0ad;
  --cup-mid: #758680;
  --cup-dark: #495d55;
  --cup-edge: #bdc8bf;
  --band-light: #5d7068;
  --band-mid: #40574c;
  --band-dark: #304439;
  --seal-light: #dde3d5;
  --seal-dark: #a4b6a3;
  --seal-edge: #d4ddc9;
  --seal-mark: #64775f;
}
.shaking { animation: cup-shake 900ms ease-in-out both; }
@keyframes cup-shake {
  0%, 100% { transform: translate(0, 0) rotate(0deg); }
  13% { transform: translate(-20rpx, -12rpx) rotate(-7deg); }
  27% { transform: translate(22rpx, 3rpx) rotate(7deg); }
  41% { transform: translate(-18rpx, -8rpx) rotate(-6deg); }
  55% { transform: translate(19rpx, 4rpx) rotate(5deg); }
  69% { transform: translate(-13rpx, -4rpx) rotate(-4deg); }
  84% { transform: translate(9rpx, 1rpx) rotate(2deg); }
}
@media (prefers-reduced-motion: reduce) { .shaking { animation: none; } }
</style>
