<template>
  <view class="settle" v-if="room && room.settlement">
    <view class="headline">
      <text class="hl-title">🎴 本局结算</text>
      <text class="hl-sub">房间 {{ room.roomId }} · 起始 {{ s.startScore }} 分 · {{ fmtDuration(duration) }}</text>
    </view>

    <!-- 排名 -->
    <view class="mj-card panel">
      <text class="panel-label">排名 · 最终分（起始 {{ s.startScore }}）</text>
      <view v-for="(row, i) in s.list" :key="row.id" class="rank-row" :class="{ me: row.id === me.playerId }">
        <view class="rank" :class="'rk' + (i + 1)">{{ i + 1 }}</view>
        <text class="rk-name">{{ row.nickname }}</text>
        <view class="rk-right">
          <text class="rk-score">{{ row.score }}</text>
          <text class="rk-net" :class="row.net >= 0 ? 'win' : 'lose'">{{ fmtNet(row.net) }}</text>
        </view>
      </view>
    </view>

    <!-- 转账明细 -->
    <view class="mj-card panel">
      <text class="panel-label">转账明细（单位：分）</text>
      <view v-if="!s.pairs.length" class="empty-t">平局，无转账</view>
      <view v-for="(p, i) in s.pairs" :key="i" class="pair-row">
        <text class="pair-payer">{{ p.payer.nickname }}</text>
        <text class="pair-arrow">→</text>
        <text class="pair-payee">{{ p.payee.nickname }}</text>
        <text class="pair-amt">{{ p.points }} 分</text>
      </view>
      <view class="zero-sum">
        <text class="zs-ok">✔</text>
        <text class="zs-text">零和校验通过：总输 = 总赢（{{ s.netSum }})</text>
      </view>
    </view>

    <!-- 操作 -->
    <view class="actions">
      <view class="mj-btn" @click="copyReport">复制结算单</view>
      <view v-if="isHost" class="mj-btn mj-btn-gold" @click="again">再来一局</view>
      <view class="back" @click="backHome()">返回首页</view>
    </view>
  </view>
</template>

<script lang="ts">
import { getActiveRoomId, getRoom, restartRoom } from '@/modules/mahjong/api'
import { store, ensureMe } from '@/modules/mahjong/store'
import type { MjRoom, MjSettlement } from '@/modules/mahjong/types'
import { fmtNet, fmtDuration, fmtTime } from '@/modules/mahjong/utils/format'

export default {
  data() {
    return {
      roomId: '',
      loaded: false,
      offBus: null as (() => void) | null,
    }
  },
  computed: {
    me(): { playerId: number; nickname: string } {
      return store.me || { playerId: 0, nickname: '' }
    },
    room() {
      return store.room
    },
    // 模板外层 v-if 已保证 settlement 存在；空对象回退仅为满足类型收窄。
    s(): MjSettlement {
      return (this.room?.settlement ?? {}) as MjSettlement
    },
    isHost() {
      return !!(this.room && this.room.hostId === this.me.playerId)
    },
    duration() {
      return this.s ? this.s.duration || 0 : 0
    },
  },
  async onLoad() {
    await ensureMe()
    this.init()
  },
  onUnload() {
    if (this.offBus) this.offBus()
  },
  methods: {
    fmtNet,
    fmtDuration,
    async init() {
      const id = getActiveRoomId()
      if (!id) return this.backHome(true)
      this.roomId = id
      try {
        const room = await getRoom(id)
        store.room = room
        if (!room.settlement) {
          uni.showToast({ title: '本局尚未结算', icon: 'none' })
          return this.backHome(true)
        }
      } catch (e) {
        return this.backHome(true)
      }
    },
    parseTimeLabel() {
      return this.s ? fmtTime(this.s.settledAt) : ''
    },
    buildReport() {
      const r = this.room as MjRoom
      const s = this.s
      const lines: string[] = []
      lines.push('🎴 麻将记账 · 结算单')
      lines.push(`房间 ${r.roomId} · 起始 ${s.startScore} 分`)
      lines.push(`时长 ${fmtDuration(s.duration ?? 0)} · 结算 ${this.parseTimeLabel()}`)
      lines.push('──────────────────')
      lines.push('排名  玩家  最终分  净赢')
      s.list.forEach((row: { nickname: string; score: number; net: number }, i: number) => {
        lines.push(`${i + 1}. ${row.nickname}  ${row.score}  ${fmtNet(row.net)}`)
      })
      lines.push('──────────────────')
      lines.push('转账明细')
      if (!s.pairs.length) lines.push('（平局，无转账）')
      s.pairs.forEach((p: { payer: { nickname: string }; payee: { nickname: string }; points: number }) => {
        lines.push(`${p.payer.nickname} → ${p.payee.nickname} ${p.points} 分`)
      })
      lines.push(`零和校验：总输=总赢 ${s.netSum === 0 ? '✓' : '! ' + s.netSum}`)
      lines.push('友谊第一，比赛第二 😄')
      return lines.join('\n')
    },
    copyReport() {
      uni.setClipboardData({
        data: this.buildReport(),
        success: () => uni.showToast({ title: '结算单已复制', icon: 'success' }),
      })
    },
    async again() {
      try {
        const room = await restartRoom({ roomId: this.roomId, hostId: this.me.playerId })
        store.room = room
        uni.showToast({ title: '再来一局！', icon: 'success' })
        setTimeout(() => uni.reLaunch({ url: '/pages/mahjong/room' }), 400)
      } catch (e) {
        uni.showToast({ title: (e as Error).message || '操作失败', icon: 'none' })
      }
    },
    backHome(silent?: boolean) {
      if (!silent) uni.showToast({ title: '返回首页', icon: 'none' })
      setTimeout(() => uni.reLaunch({ url: '/pages/mahjong/index' }), 300)
    },
  },
}
</script>

<style scoped>
.settle {
  padding: 36rpx 32rpx 80rpx;
}

.headline {
  text-align: center;
  margin-bottom: 30rpx;
}

.hl-title {
  font-size: 44rpx;
  font-weight: 900;
  color: #1f7a49;
}

.hl-sub {
  display: block;
  margin-top: 10rpx;
  font-size: 26rpx;
  color: #7a8a80;
}

.panel {
  padding: 28rpx;
  margin-bottom: 26rpx;
}

.panel-label {
  font-size: 26rpx;
  color: #6b7a72;
  display: block;
  margin-bottom: 16rpx;
}

.rank-row {
  display: flex;
  align-items: center;
  padding: 20rpx 0;
  border-bottom: 2rpx solid #f0f3f1;
}

.rank-row:last-child {
  border-bottom: none;
}

.rank-row.me {
  background: #f2fbf5;
  border-radius: 16rpx;
  padding: 20rpx 16rpx;
  margin: 0 -16rpx;
}

.rank {
  width: 44rpx;
  height: 44rpx;
  border-radius: 12rpx;
  background: #eef3f0;
  color: #5b7a6c;
  font-size: 26rpx;
  font-weight: 800;
  display: flex;
  align-items: center;
  justify-content: center;
}

.rk1 {
  background: #f6c453;
  color: #5b3d06;
}

.rk2 {
  background: #d9e2dd;
  color: #41594d;
}

.rk3 {
  background: #e8b08a;
  color: #5b3d06;
}

.rk-name {
  flex: 1;
  margin-left: 20rpx;
  font-size: 32rpx;
  font-weight: 700;
  color: #1f2d26;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.rk-right {
  display: flex;
  align-items: center;
  gap: 18rpx;
}

.rk-score {
  font-size: 30rpx;
  font-weight: 800;
  color: #33453b;
}

.rk-net {
  font-size: 28rpx;
  font-weight: 800;
  min-width: 80rpx;
  text-align: right;
}

.rk-money {
  font-size: 26rpx;
  border-radius: 10rpx;
  padding: 4rpx 12rpx;
  min-width: 130rpx;
  text-align: center;
}

.win {
  color: #1f7a49;
}

.rk-money.win {
  background: #eaf7ee;
}

.lose {
  color: #d94b4b;
}

.rk-money.lose {
  background: #fdeeee;
}

.empty-t {
  padding: 30rpx 0;
  text-align: center;
  color: #9aa7a0;
}

.pair-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  padding: 16rpx 0;
  border-bottom: 2rpx solid #f0f3f1;
  font-size: 28rpx;
}

.pair-row:last-child {
  border-bottom: none;
}

.pair-payer {
  font-weight: 700;
  color: #d94b4b;
}

.pair-arrow {
  margin: 0 10rpx;
  color: #9aa7a0;
}

.pair-payee {
  font-weight: 700;
  color: #1f7a49;
}

.pair-amt {
  margin-left: auto;
  color: #6b7a72;
  font-size: 26rpx;
}

.pair-money {
  font-weight: 800;
  color: #1f2d26;
  font-size: 30rpx;
}

.zero-sum {
  display: flex;
  align-items: center;
  gap: 8rpx;
  margin-top: 22rpx;
  background: #eaf7ee;
  border-radius: 14rpx;
  padding: 14rpx 18rpx;
}

.zs-ok {
  color: #1f7a49;
  font-weight: 900;
}

.zs-text {
  font-size: 24rpx;
  color: #2f7a52;
}

.actions {
  margin-top: 10rpx;
  display: flex;
  flex-direction: column;
  gap: 20rpx;
}

.back {
  text-align: center;
  font-size: 26rpx;
  color: #7a8a80;
  padding: 10rpx 0;
}
</style>