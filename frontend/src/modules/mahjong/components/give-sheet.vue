<template>
  <view class="sheet-mask" @click.stop.prevent="close">
    <view class="sheet" @click.stop.prevent>
      <view class="sheet-head">
        <text class="sheet-title">给分</text>
        <view class="me-tag">我是 {{ me.nickname }}</view>
        <text class="sheet-close" @click="close">✕</text>
      </view>

      <!-- 收款人 -->
      <view class="section">
        <text class="label">转给谁</text>
        <view class="chips">
          <view
            v-for="p in others"
            :key="p.playerId"
            class="chip"
            :class="{ on: toId === p.playerId }"
            @click="toId = p.playerId"
          >
            <text class="chip-name">{{ p.nickname }}</text>
          </view>
        </view>
      </view>

      <!-- 分数 -->
      <view class="section">
        <text class="label">转多少分</text>
        <input
          class="amount-input"
          type="number"
          :value="amountText"
          placeholder="自定义分数"
          placeholder-class="ph"
          @input="onInput"
        />
      </view>

      <!-- 龙 -->
      <view class="section dragon-row" :class="{ on: isDragon }" @click="isDragon = !isDragon">
        <view class="dragon-left">
          <text class="dragon-icon">🐉</text>
          <view class="dragon-text">
            <text class="dragon-name">龙</text>
          </view>
        </view>
        <view class="switch" :class="{ on: isDragon }">
          <view class="knob" :class="{ on: isDragon }"></view>
        </view>
      </view>

      <!-- 确认 -->
      <view class="confirm" :class="{ dragon: isDragon }" @click="submit">
        <text v-if="!isDragon">确认给分</text>
        <text v-else>🐉 确认给分</text>
      </view>
    </view>
  </view>
</template>

<script lang="ts">
export default {
  name: 'GiveSheet',
  props: {
    room: { type: Object, default: null },
    me: { type: Object, default: null },
    preselectId: { type: [String, Number], default: '' },
  },
  emits: ['close', 'give'],
  data() {
    return {
      toId: '' as string | number,
      amount: 0,
      isDragon: false,
    }
  },
  computed: {
    others(): Array<{ playerId: number; nickname: string }> {
      if (!this.room) return []
      return this.room.order
        .map((id: number) => this.room.players[id])
        .filter((p: { playerId: number }) => p && p.playerId !== this.me.playerId)
    },
    amountText() {
      return this.amount > 0 ? String(this.amount) : ''
    },
  },
  watch: {
    preselectId: {
      immediate: true,
      handler(v) {
        if (v) this.toId = v
      },
    },
  },
  created() {
    if (!this.toId && this.others.length) this.toId = this.others[0].playerId
  },
  methods: {
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    onInput(e: any) {
      const v = String(e?.detail?.value || '').replace(/\D/g, '')
      this.amount = v ? parseInt(v, 10) : 0
    },
    close() {
      this.$emit('close')
    },
    submit() {
      const n = Math.round(Number(this.amount))
      if (!this.toId) return uni.showToast({ title: '请选择收款人', icon: 'none' })
      if (!Number.isInteger(n) || n <= 0) return uni.showToast({ title: '请输入正整数分数', icon: 'none' })
      if (n > 10000) return uni.showToast({ title: '单次最多 10000 分', icon: 'none' })
      this.$emit('give', { toId: this.toId, amount: n, type: this.isDragon ? 'dragon' : 'normal' })
      // 不立即关闭，等待页面传回结果
    },
  },
}
</script>

<style scoped>
.sheet-mask {
  position: fixed;
  left: 0;
  top: 0;
  right: 0;
  bottom: 0;
  z-index: 900;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: flex-end;
  animation: fadeIn 0.2s both;
}

.sheet {
  width: 100%;
  background: #fff;
  border-radius: 32rpx 32rpx 0 0;
  padding: 36rpx 32rpx calc(40rpx + env(safe-area-inset-bottom));
  box-sizing: border-box;
  animation: rise 0.25s ease-out both;
  max-height: 82vh;
  overflow-y: auto;
}

.sheet-head {
  display: flex;
  align-items: center;
  margin-bottom: 22rpx;
}

.sheet-title {
  font-size: 38rpx;
  font-weight: 800;
  color: #1f2d26;
}

.me-tag {
  margin-left: 20rpx;
  font-size: 24rpx;
  color: #7ba08d;
  background: #eef6f1;
  border-radius: 10rpx;
  padding: 4rpx 14rpx;
}

.sheet-close {
  margin-left: auto;
  font-size: 36rpx;
  color: #9aa7a0;
  padding: 4rpx 8rpx;
}

.section {
  margin-top: 26rpx;
}

.label {
  font-size: 26rpx;
  color: #6b7a72;
  display: block;
  margin-bottom: 14rpx;
}

.chips {
  display: flex;
  flex-wrap: wrap;
  gap: 14rpx;
}

.chip {
  display: flex;
  align-items: center;
  gap: 8rpx;
  padding: 14rpx 24rpx;
  border-radius: 16rpx;
  background: #f1f5f2;
  border: 2rpx solid transparent;
  font-size: 28rpx;
  color: #33453b;
}

.chip.on {
  background: #eaf7ee;
  border-color: #2f9e63;
  color: #1f7a49;
  font-weight: 600;
}

.chip-seat {
  font-size: 22rpx;
  width: 34rpx;
  height: 34rpx;
  line-height: 34rpx;
  text-align: center;
  border-radius: 50%;
  background: #22723f;
  color: #fff;
  flex-shrink: 0;
}

.chip-num {
  min-width: 96rpx;
  justify-content: center;
  font-weight: 700;
}

.amount-input {
  margin-top: 16rpx;
  height: 92rpx;
  border-radius: 16rpx;
  background: #f7f9f8;
  border: 2rpx solid #e3e9e5;
  font-size: 34rpx;
  text-align: center;
  font-weight: 700;
  color: #1f2d26;
}

.ph {
  color: #b6c0ba;
  font-weight: 400;
}

.dragon-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 22rpx 24rpx;
  border-radius: 18rpx;
  background: #fbf7ec;
  border: 2rpx solid #f0e3c0;
}

.dragon-row.on {
  background: #fff7de;
  border-color: #f6c453;
  box-shadow: 0 0 0 4rpx rgba(246, 196, 83, 0.18);
}

.dragon-left {
  display: flex;
  align-items: center;
  gap: 16rpx;
}

.dragon-icon {
  font-size: 44rpx;
}

.dragon-text {
  display: flex;
  flex-direction: column;
}

.dragon-name {
  font-size: 30rpx;
  font-weight: 700;
  color: #8a6d1d;
}

.dragon-desc {
  font-size: 22rpx;
  color: #b09b5e;
  margin-top: 2rpx;
}

.switch {
  width: 92rpx;
  height: 52rpx;
  border-radius: 26rpx;
  background: #ddd;
  position: relative;
  transition: background 0.2s;
}

.switch.on {
  background: #f6c453;
}

.knob {
  position: absolute;
  left: 4rpx;
  top: 4rpx;
  width: 44rpx;
  height: 44rpx;
  border-radius: 50%;
  background: #fff;
  transition: transform 0.2s;
  box-shadow: 0 2rpx 6rpx rgba(0, 0, 0, 0.2);
}

.knob.on {
  transform: translateX(40rpx);
}

.confirm {
  margin-top: 34rpx;
  height: 96rpx;
  border-radius: 20rpx;
  background: linear-gradient(135deg, #2f9e63, #1f7a49);
  color: #fff;
  font-size: 34rpx;
  font-weight: 700;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 8rpx 20rpx rgba(31, 122, 73, 0.35);
}

.confirm.dragon {
  background: linear-gradient(135deg, #f6c453, #e8942f);
  color: #5b3d06;
  box-shadow: 0 8rpx 20rpx rgba(232, 148, 47, 0.4);
}

@keyframes rise {
  from {
    transform: translateY(60%);
  }
  to {
    transform: translateY(0);
  }
}

@keyframes fadeIn {
  from {
    opacity: 0;
  }
  to {
    opacity: 1;
  }
}
</style>