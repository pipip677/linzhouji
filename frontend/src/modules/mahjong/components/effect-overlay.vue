<template>
  <view v-if="ev" class="fx" :class="'fx-' + ev.type">
    <!-- 金龙：飞入 + 喷火 -->
    <template v-if="ev.type === 'dragon'">
      <view class="ray"></view>
      <view class="glow"></view>
      <image class="dragon-img" src="/static/effects/dragon.png" mode="aspectFit" />
      <image class="flame-img" src="/static/effects/flame.png" mode="aspectFit" />
      <view class="flash"></view>
      <view v-for="(p, i) in embers" :key="'em' + i" class="ember" :style="p"></view>
    </template>

    <!-- 柿子糊脸 -->
    <template v-else-if="ev.type === 'persimmon'">
      <image class="per per1" src="/static/effects/persimmon.png" mode="aspectFit" />
      <image class="per per2" src="/static/effects/persimmon.png" mode="aspectFit" />
      <image class="per per3" src="/static/effects/persimmon.png" mode="aspectFit" />
      <image class="per per4" src="/static/effects/persimmon.png" mode="aspectFit" />
      <image class="splat" src="/static/effects/splat.png" mode="aspectFit" />
      <view v-for="(j, i) in juice" :key="'j' + i" class="juice-wrap" :style="j.wrap">
        <view class="juice" :style="j.dot"></view>
      </view>
    </template>

    <!-- 炸弹：蘑菇云 -->
    <template v-else-if="ev.type === 'bomb'">
      <image class="bomb-img" src="/static/effects/bomb.png" mode="aspectFit" />
      <image class="mush" src="/static/effects/mushroom.png" mode="aspectFit" />
      <view class="flash"></view>
      <view v-for="(d, i) in debris" :key="'d' + i" class="debris-wrap" :style="d.wrap">
        <view class="debris" :style="d.dot"></view>
      </view>
    </template>

    <!-- 恭喜发财：财神 + 金花树 -->
    <template v-else-if="ev.type === 'wealth'">
      <view class="glow wealth-glow"></view>
      <image class="tree" src="/static/effects/tree.png" mode="aspectFit" />
      <image class="caishen" src="/static/effects/caishen.png" mode="aspectFit" />
      <view v-for="(c, i) in coins" :key="'c' + i" class="coin-wrap" :style="c.wrap">
        <view class="coin" :style="c.dot"></view>
      </view>
    </template>

    <view class="fx-text" :class="'text-' + ev.type">
      <text class="fx-title">{{ title }}</text>
      <text class="fx-sub">{{ ev.fromName }} 给你</text>
      <text class="fx-amt">+{{ ev.amount }} 分</text>
      <view class="fx-ok" @click="close">确定</view>
    </view>
  </view>
</template>

<script lang="ts">
import { store, type EffectEvent } from '../store'

const TITLES: Record<string, string> = {
  dragon: '龍',
  persimmon: '柿子糊脸！',
  bomb: '轰！！',
  wealth: '恭喜发财',
}

export default {
  name: 'EffectOverlay',
  data() {
    const embers: Array<Record<string, string>> = []
    for (let i = 0; i < 12; i++) {
      embers.push({
        left: 52 + (i % 6) * 7 + 'rpx',
        top: 44 + (i % 4) * 5 + '%',
        width: 8 + (i % 3) * 4 + 'rpx',
        height: 8 + (i % 3) * 4 + 'rpx',
        animationDelay: (1.0 + (i % 6) * 0.12).toFixed(2) + 's',
      })
    }
    const juice: Array<{ wrap: Record<string, string>; dot: Record<string, string> }> = []
    for (let i = 0; i < 12; i++) {
      juice.push({
        wrap: { transform: 'rotate(' + i * 30 + 'deg)' },
        dot: { animationDelay: (0.75 + (i % 4) * 0.04).toFixed(2) + 's' },
      })
    }
    const debris: Array<{ wrap: Record<string, string>; dot: Record<string, string> }> = []
    for (let i = 0; i < 12; i++) {
      debris.push({
        wrap: { transform: 'rotate(' + (-80 + i * 16) + 'deg)' },
        dot: { animationDelay: (0.55 + (i % 4) * 0.03).toFixed(2) + 's' },
      })
    }
    const coins: Array<{ wrap: Record<string, string>; dot: Record<string, string> }> = []
    for (let i = 0; i < 10; i++) {
      coins.push({
        wrap: { transform: 'rotate(' + (-70 + i * 15) + 'deg)' },
        dot: { animationDelay: (0.7 + (i % 5) * 0.05).toFixed(2) + 's' },
      })
    }
    return { embers, juice, debris, coins }
  },
  computed: {
    ev(): EffectEvent | null {
      return store.effect
    },
    title(): string {
      return this.ev ? TITLES[this.ev.type] || '特效' : ''
    },
  },
  methods: {
    close() {
      store.effect = null
    },
  },
}
</script>

<style scoped>
.fx {
  position: fixed;
  left: 0;
  top: 0;
  right: 0;
  bottom: 0;
  z-index: 9999;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;
}

/* ---------- 通用文字 ---------- */
.fx-text {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 70rpx;
  z-index: 30;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 24rpx 0 12rpx;
  background: linear-gradient(180deg, rgba(0, 0, 0, 0) 0%, rgba(0, 0, 0, 0.42) 55%, rgba(0, 0, 0, 0.6) 100%);
  animation: textIn 0.5s ease forwards;
  opacity: 0;
}
.text-dragon .fx-text,
.text-persimmon .fx-text,
.text-bomb .fx-text,
.text-wealth .fx-text {
  animation-delay: 1.05s;
}
.fx-title {
  font-size: 92rpx;
  font-weight: 900;
  letter-spacing: 6rpx;
  line-height: 1.1;
  color: #ffd45e;
  text-shadow: 0 0 30rpx rgba(255, 190, 60, 0.75), 0 6rpx 0 rgba(90, 50, 0, 0.45);
}
.fx-sub {
  margin-top: 12rpx;
  font-size: 30rpx;
  color: rgba(255, 255, 255, 0.92);
}
.fx-amt {
  margin-top: 4rpx;
  font-size: 76rpx;
  font-weight: 900;
  color: #ffe9a8;
  text-shadow: 0 0 26rpx rgba(246, 196, 83, 0.8);
}
.fx-ok {
  margin-top: 30rpx;
  width: 320rpx;
  height: 88rpx;
  line-height: 88rpx;
  text-align: center;
  border-radius: 18rpx;
  background: linear-gradient(135deg, #f6c453, #e8942f);
  color: #5b3d06;
  font-size: 34rpx;
  font-weight: 800;
  box-shadow: 0 10rpx 26rpx rgba(232, 148, 47, 0.45);
}

/* ---------- 龙 ---------- */
.fx-dragon {
  background: radial-gradient(circle at 52% 42%, #14452f 0%, #04100a 72%);
}
.fx-dragon .ray {
  position: absolute;
  left: 50%;
  top: 40%;
  width: 1500rpx;
  height: 1500rpx;
  margin: -750rpx 0 0 -750rpx;
  border-radius: 50%;
  background: linear-gradient(45deg, rgba(255, 200, 80, 0.12), rgba(255, 200, 80, 0) 60%);
  animation: spin 18s linear infinite;
}
.fx-dragon .glow {
  position: absolute;
  left: 50%;
  top: 38%;
  width: 900rpx;
  height: 900rpx;
  margin: -450rpx 0 0 -450rpx;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(255, 196, 70, 0.3), rgba(255, 196, 70, 0) 65%);
}
.dragon-img {
  position: absolute;
  width: 620rpx;
  height: 620rpx;
  left: 65rpx;
  top: 190rpx;
  z-index: 5;
  animation: dragonIn 0.9s cubic-bezier(0.15, 0.85, 0.2, 1) forwards;
  opacity: 0;
}
.flame-img {
  position: absolute;
  width: 470rpx;
  height: 330rpx;
  left: 410rpx;
  top: 372rpx;
  z-index: 12;
  transform-origin: 0% 50%;
  animation: breathe 1.6s ease-out 0.75s forwards;
  opacity: 0;
}
.fx-dragon .flash {
  position: absolute;
  left: 0;
  right: 0;
  top: 0;
  bottom: 0;
  background: #fff6d8;
  opacity: 0;
  animation: flash 1.3s ease-out 0.8s forwards;
  z-index: 20;
}
.ember {
  position: absolute;
  border-radius: 50%;
  background: #ffcc55;
  box-shadow: 0 0 14rpx #ff9d1c;
  opacity: 0;
  z-index: 9;
  animation: emberUp 1.4s ease-out forwards;
}

/* ---------- 柿子 ---------- */
.fx-persimmon {
  background: radial-gradient(circle at 50% 35%, #3d1e07 0%, #120802 75%);
}
.per {
  position: absolute;
  width: 210rpx;
  height: 210rpx;
  z-index: 5;
  opacity: 0;
}
.per1 {
  left: 20rpx;
  top: 120rpx;
  animation: per1 1.6s cubic-bezier(0.25, 0.6, 0.3, 1) 0.1s forwards;
}
.per2 {
  right: 30rpx;
  top: 80rpx;
  animation: per2 1.6s cubic-bezier(0.25, 0.6, 0.3, 1) 0.22s forwards;
}
.per3 {
  left: 10rpx;
  top: 460rpx;
  animation: per3 1.6s cubic-bezier(0.25, 0.6, 0.3, 1) 0.34s forwards;
}
.per4 {
  right: 20rpx;
  top: 420rpx;
  animation: per4 1.6s cubic-bezier(0.25, 0.6, 0.3, 1) 0.46s forwards;
}
.splat {
  position: absolute;
  left: 50%;
  top: 52%;
  width: 520rpx;
  height: 520rpx;
  margin: -260rpx 0 0 -260rpx;
  z-index: 6;
  opacity: 0;
  animation: splatIn 1.5s ease-out 0.85s forwards;
}
.juice-wrap {
  position: absolute;
  left: 50%;
  top: 46%;
  width: 0;
  height: 0;
  z-index: 7;
}
.juice {
  width: 26rpx;
  height: 26rpx;
  border-radius: 50%;
  background: radial-gradient(circle at 35% 35%, #ffbe55, #f26a1b 60%, #b8430a);
  opacity: 0;
  animation: juiceOut 0.8s ease-out forwards;
}
.fx-persimmon .fx-title {
  color: #ffb347;
  text-shadow: 0 0 32rpx rgba(255, 140, 0, 0.85), 0 6rpx 0 rgba(90, 40, 0, 0.5);
}

/* ---------- 炸弹 ---------- */
.fx-bomb {
  background: radial-gradient(circle at 50% 50%, #2b1604 0%, #080400 78%);
}
.bomb-img {
  position: absolute;
  left: 50%;
  top: 54%;
  width: 320rpx;
  height: 320rpx;
  margin: -160rpx 0 0 -160rpx;
  z-index: 6;
  opacity: 0;
  animation: bombDrop 1.7s cubic-bezier(0.5, 0, 0.9, 0.4) forwards;
}
.mush {
  position: absolute;
  left: 50%;
  top: 46%;
  width: 660rpx;
  height: 660rpx;
  margin: -330rpx 0 0 -330rpx;
  z-index: 5;
  opacity: 0;
  animation: mushIn 1.8s ease-out 0.6s forwards;
}
.fx-bomb .flash {
  position: absolute;
  left: 0;
  right: 0;
  top: 0;
  bottom: 0;
  background: #fff;
  opacity: 0;
  z-index: 20;
  animation: bombFlash 1.2s ease-out 0.55s forwards;
}
.debris-wrap {
  position: absolute;
  left: 50%;
  top: 46%;
  width: 0;
  height: 0;
  z-index: 7;
}
.debris {
  width: 16rpx;
  height: 16rpx;
  background: #ffb347;
  opacity: 0;
  animation: debrisOut 0.9s ease-out forwards;
}
.fx-bomb .fx-title {
  color: #ffd166;
  text-shadow: 0 0 34rpx rgba(255, 150, 20, 0.95), 0 6rpx 0 rgba(60, 20, 0, 0.6);
}

/* ---------- 恭喜发财 ---------- */
.fx-wealth {
  background: radial-gradient(circle at 50% 42%, #4a1206 0%, #140302 78%);
}
.wealth-glow {
  position: absolute;
  left: 50%;
  top: 45%;
  width: 900rpx;
  height: 900rpx;
  margin: -450rpx 0 0 -450rpx;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(255, 120, 40, 0.28), rgba(255, 120, 40, 0) 65%);
}
.tree {
  position: absolute;
  left: 20rpx;
  bottom: 380rpx;
  width: 340rpx;
  height: 480rpx;
  z-index: 5;
  transform-origin: 50% 100%;
  opacity: 0;
  animation: treeGrow 1.6s ease-out 0.1s forwards;
}
.caishen {
  position: absolute;
  right: 10rpx;
  bottom: 360rpx;
  width: 380rpx;
  height: 540rpx;
  z-index: 6;
  opacity: 0;
  animation: caiRun 1.4s cubic-bezier(0.2, 0.9, 0.25, 1) 0.05s forwards;
}
.coin-wrap {
  position: absolute;
  left: 50%;
  bottom: 560rpx;
  width: 0;
  height: 0;
  z-index: 8;
}
.coin {
  width: 44rpx;
  height: 44rpx;
  border-radius: 50%;
  background: radial-gradient(circle at 35% 30%, #fff3b0, #ffc93c 55%, #b8791a);
  border: 3rpx solid #9a6a0f;
  opacity: 0;
  animation: coinUp 1.1s ease-out forwards;
}
.fx-wealth .fx-title {
  color: #ffd45e;
  text-shadow: 0 0 30rpx rgba(255, 200, 60, 0.85), 0 6rpx 0 rgba(120, 50, 0, 0.5);
}

/* ---------- 动画 ---------- */
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
@keyframes textIn {
  from {
    opacity: 0;
    transform: translateY(24rpx);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}
@keyframes dragonIn {
  0% {
    opacity: 0;
    transform: translate(-520rpx, 300rpx) scale(0.5) rotate(-18deg);
  }
  55% {
    opacity: 1;
    transform: translate(0, 0) scale(1) rotate(0deg);
  }
  100% {
    opacity: 1;
    transform: translate(0, 0) scale(1) rotate(0deg);
  }
}
@keyframes breathe {
  0% {
    opacity: 0;
    transform: scaleX(0.05) scaleY(0.4);
  }
  25% {
    opacity: 1;
    transform: scaleX(0.5) scaleY(0.9);
  }
  55% {
    opacity: 1;
    transform: scaleX(1.05) scaleY(1.05);
  }
  100% {
    opacity: 1;
    transform: scaleX(1.1) scaleY(1);
  }
}
@keyframes flash {
  0% {
    opacity: 0;
  }
  12% {
    opacity: 0.28;
  }
  100% {
    opacity: 0;
  }
}
@keyframes emberUp {
  0% {
    opacity: 0;
    transform: translate(0, 0) scale(0.6);
  }
  20% {
    opacity: 1;
  }
  100% {
    opacity: 0;
    transform: translate(120rpx, -220rpx) scale(1.1);
  }
}
@keyframes per1 {
  0% {
    opacity: 0;
    transform: translate(-260rpx, -80rpx) scale(0.15) rotate(0deg);
  }
  18% {
    opacity: 1;
  }
  80% {
    opacity: 1;
    transform: translate(220rpx, 260rpx) scale(1.35) rotate(320deg);
  }
  100% {
    opacity: 0;
    transform: translate(260rpx, 300rpx) scale(1.4) rotate(340deg);
  }
}
@keyframes per2 {
  0% {
    opacity: 0;
    transform: translate(260rpx, -60rpx) scale(0.15) rotate(0deg);
  }
  18% {
    opacity: 1;
  }
  80% {
    opacity: 1;
    transform: translate(-220rpx, 240rpx) scale(1.3) rotate(-300deg);
  }
  100% {
    opacity: 0;
    transform: translate(-260rpx, 280rpx) scale(1.35) rotate(-320deg);
  }
}
@keyframes per3 {
  0% {
    opacity: 0;
    transform: translate(-240rpx, 140rpx) scale(0.15) rotate(0deg);
  }
  18% {
    opacity: 1;
  }
  80% {
    opacity: 1;
    transform: translate(240rpx, -120rpx) scale(1.3) rotate(280deg);
  }
  100% {
    opacity: 0;
    transform: translate(280rpx, -160rpx) scale(1.35) rotate(300deg);
  }
}
@keyframes per4 {
  0% {
    opacity: 0;
    transform: translate(240rpx, 160rpx) scale(0.15) rotate(0deg);
  }
  18% {
    opacity: 1;
  }
  80% {
    opacity: 1;
    transform: translate(-240rpx, -160rpx) scale(1.3) rotate(-260deg);
  }
  100% {
    opacity: 0;
    transform: translate(-280rpx, -200rpx) scale(1.35) rotate(-280deg);
  }
}
@keyframes splatIn {
  0% {
    opacity: 0;
    transform: scale(0.2);
  }
  20% {
    opacity: 0.95;
    transform: scale(1);
  }
  60% {
    opacity: 0.85;
    transform: scale(1.12);
  }
  100% {
    opacity: 0;
    transform: scale(1.3);
  }
}
@keyframes juiceOut {
  0% {
    opacity: 0;
    transform: translateX(0) scale(0.4);
  }
  15% {
    opacity: 1;
  }
  100% {
    opacity: 0;
    transform: translateX(300rpx) scale(1);
  }
}
@keyframes bombDrop {
  0% {
    opacity: 0;
    transform: translateY(-620rpx) rotate(-30deg);
  }
  40% {
    opacity: 1;
  }
  55% {
    opacity: 1;
    transform: translateY(0) rotate(4deg);
  }
  62% {
    opacity: 0;
    transform: translateY(0) rotate(4deg);
  }
  100% {
    opacity: 0;
  }
}
@keyframes mushIn {
  0% {
    opacity: 0;
    transform: translateY(60rpx) scale(0.15);
  }
  25% {
    opacity: 1;
    transform: translateY(0) scale(0.75);
  }
  60% {
    opacity: 1;
    transform: translateY(-16rpx) scale(1.05);
  }
  100% {
    opacity: 0.95;
    transform: translateY(-24rpx) scale(1.12);
  }
}
@keyframes bombFlash {
  0% {
    opacity: 0;
  }
  8% {
    opacity: 0.95;
  }
  35% {
    opacity: 0;
  }
  100% {
    opacity: 0;
  }
}
@keyframes debrisOut {
  0% {
    opacity: 0;
    transform: translateX(0) rotate(0deg);
  }
  15% {
    opacity: 1;
  }
  100% {
    opacity: 0;
    transform: translateX(420rpx) rotate(300deg);
  }
}
@keyframes treeGrow {
  0% {
    opacity: 0;
    transform: scaleY(0.05) scaleX(0.6);
  }
  40% {
    opacity: 1;
    transform: scaleY(0.75) scaleX(0.95);
  }
  100% {
    opacity: 1;
    transform: scaleY(1) scaleX(1);
  }
}
@keyframes caiRun {
  0% {
    opacity: 0;
    transform: translateX(620rpx) rotate(8deg);
  }
  45% {
    opacity: 1;
    transform: translateX(0) translateY(-16rpx) rotate(-4deg);
  }
  70% {
    opacity: 1;
    transform: translateX(0) translateY(0) rotate(0deg);
  }
  100% {
    opacity: 1;
    transform: translateX(0) translateY(0) rotate(0deg);
  }
}
@keyframes coinUp {
  0% {
    opacity: 0;
    transform: translateX(0) scale(0.4);
  }
  15% {
    opacity: 1;
  }
  100% {
    opacity: 0;
    transform: translateX(320rpx) translateY(-80rpx) scale(1);
  }
}
</style>
