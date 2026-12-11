<template>
  <view v-if="visible" class="dragon-overlay">
    <view class="rays"></view>
    <view class="rays rays2"></view>
    <view class="wrap">
      <text class="dragon-emoji">🐉</text>
      <view class="dragon-title">龍！</view>
      <view class="dragon-sub">{{ event?.fromName }} 给你</view>
      <view class="dragon-amount">+{{ event?.amount }} 分</view>
      <view class="dragon-ok" @click="close">确定</view>
    </view>
  </view>
</template>

<script lang="ts">
import { watch } from 'vue'
import { store } from '../store'

export default {
  name: 'DragonEffect',
  data() {
    return { visible: false }
  },
  computed: {
    event() {
      return store.dragon
    },
  },
  watch: {
    event(val: unknown) {
      if (val) this.visible = true
    },
  },
  methods: {
    close() {
      this.visible = false
      store.dragon = null
    },
  },
}
</script>

<style scoped>
.dragon-overlay {
  position: fixed;
  left: 0;
  top: 0;
  right: 0;
  bottom: 0;
  z-index: 9999;
  background: radial-gradient(circle at 50% 42%, rgba(46, 104, 66, 0.92) 0%, rgba(8, 38, 24, 0.97) 70%);
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}

/* 金光旋转射线 */
.rays {
  position: absolute;
  left: 50%;
  top: 42%;
  width: 900rpx;
  height: 900rpx;
  margin: -450rpx 0 0 -450rpx;
  background: repeating-conic-gradient(rgba(246, 196, 83, 0.16) 0deg 12deg, transparent 12deg 24deg);
  border-radius: 50%;
  animation: spin 14s linear infinite;
}
.rays2 {
  animation: spin 7s linear infinite reverse;
  opacity: 0.6;
}

.wrap {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  animation: pop 0.45s cubic-bezier(0.2, 1.4, 0.4, 1) both;
}

.dragon-emoji {
  font-size: 220rpx;
  line-height: 1;
  filter: drop-shadow(0 0 30rpx rgba(246, 196, 83, 0.9));
  animation: floaty 1.6s ease-in-out infinite;
}

.dragon-title {
  font-size: 160rpx;
  font-weight: 900;
  color: #f6c453;
  margin: -20rpx 0 0;
  text-shadow: 0 0 40rpx rgba(246, 196, 83, 0.8), 0 6rpx 0 rgba(120, 80, 10, 0.6);
  letter-spacing: 8rpx;
}

.dragon-sub {
  margin-top: 30rpx;
  font-size: 34rpx;
  color: rgba(255, 255, 255, 0.92);
}

.dragon-amount {
  margin-top: 14rpx;
  font-size: 72rpx;
  font-weight: 800;
  color: #ffe9a8;
  text-shadow: 0 0 30rpx rgba(246, 196, 83, 0.7);
}

.dragon-ok {
  margin-top: 46rpx;
  min-width: 260rpx;
  height: 88rpx;
  line-height: 88rpx;
  text-align: center;
  border-radius: 20rpx;
  background: linear-gradient(135deg, #f6c453, #e8942f);
  color: #5b3d06;
  font-size: 34rpx;
  font-weight: 800;
  box-shadow: 0 8rpx 24rpx rgba(232, 148, 47, 0.45);
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

@keyframes pop {
  from {
    transform: scale(0.4);
    opacity: 0;
  }
  to {
    transform: scale(1);
    opacity: 1;
  }
}

@keyframes floaty {
  0%,
  100% {
    transform: translateY(0) rotate(-3deg);
  }
  50% {
    transform: translateY(-26rpx) rotate(3deg);
  }
}
</style>