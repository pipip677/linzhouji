<template>
  <view class="page" v-if="snapshot">
    <view class="room-head lz-card">
      <text class="room-title">{{ displayTitle }}</text>
      <text class="room-code">房号 {{ code }}</text>
      <text v-if="locationText" class="room-loc">📍 {{ locationText }}</text>
    </view>

    <view class="lz-card">
      <view class="card-title">统计</view>
      <view v-if="score?.rankCards.length" class="rank-grid">
        <view v-for="c in score.rankCards" :key="c.kind" class="rank-item">
          <text class="rank-title">{{ c.title }}</text>
          <text class="rank-value">{{ c.nickname ? c.nickname + '·' : '' }}{{ c.valueText }}</text>
        </view>
      </view>
      <text v-else class="hint">还没有记分，等房主开场</text>
    </view>

    <view class="lz-card">
      <view class="card-title">成员记分</view>
      <view v-for="m in score?.members ?? snapshot.members" :key="m.userId" class="member-row">
        <view class="member-id">
          <text class="member-name">{{ m.nickname }}</text>
          <text class="member-role">{{ roleText(m.role) }}</text>
        </view>
        <text class="member-balance">{{ balanceText(m) }}</text>
      </view>
    </view>

    <view class="lz-card">
      <view class="card-title">最新流水</view>
      <text v-if="!records.length" class="hint">暂无流水</text>
      <view v-for="r in records" :key="r.id" class="record-row">
        <text class="record-main">
          {{ r.operatorNickname }} 给 {{ r.targetNickname }}
          <text :class="r.delta > 0 ? 'plus' : 'minus'">
            {{ r.delta > 0 ? '+' : '' }}{{ r.delta }}
          </text>
        </text>
        <text v-if="r.revoked" class="revoked">已撤销</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { getRoom } from '@/modules/room/api'
import { getScoreboard, listRecords } from '@/modules/drink/api'
import { formatBalance } from '@/modules/drink/domain'
import type {
  DrinkRecord,
  MemberScore,
  RoomMember,
  RoomSnapshot,
  ScoreView,
} from '@/types/api'

const code = ref('')
const snapshot = ref<RoomSnapshot | null>(null)
const score = ref<ScoreView | null>(null)
const records = ref<DrinkRecord[]>([])

const displayTitle = computed(() => {
  const t = snapshot.value?.room.settings.title
  return t || '麟州集聚会'
})
const locationText = computed(() => snapshot.value?.room.location.name || '')

onLoad(async (query) => {
  code.value = String(query?.code ?? '').toUpperCase()
  if (!code.value) {
    uni.showToast({ icon: 'none', title: '缺少房间号' })
    return
  }
  await loadAll()
})

async function loadAll() {
  try {
    snapshot.value = await getRoom(code.value)
    const [board, recordPage] = await Promise.all([
      getScoreboard(code.value),
      listRecords(code.value, 0, 10),
    ])
    score.value = board
    records.value = recordPage.records
  } catch (e) {
    uni.showToast({ icon: 'none', title: (e as Error).message })
  }
}

function roleText(role: string): string {
  return role === 'owner' ? '房主' : role === 'admin' ? '管理员' : '成员'
}

function balanceText(m: MemberScore | RoomMember): string {
  // 快照成员无余额字段时显示占位；记分板成员有 balance。
  if ('balance' in m) {
    const size = snapshot.value?.room.settings.bottleSize ?? 20
    return formatBalance((m as MemberScore).balance, size)
  }
  return '—'
}
</script>

<style scoped>
.page {
  padding: 24rpx;
}
.lz-card {
  margin-bottom: 24rpx;
}
.room-title {
  display: block;
  font-size: 38rpx;
  font-weight: 800;
  color: var(--lz-text);
}
.room-code {
  display: block;
  margin-top: 10rpx;
  color: var(--lz-primary);
  font-size: 28rpx;
  letter-spacing: 4rpx;
  font-weight: 600;
}
.room-loc {
  display: block;
  margin-top: 8rpx;
  color: var(--lz-text-sub);
  font-size: 26rpx;
}
.card-title {
  font-size: 30rpx;
  font-weight: 700;
  margin-bottom: 20rpx;
  color: var(--lz-text);
}
.rank-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
}
.rank-item {
  width: calc(50% - 8rpx);
  background: var(--lz-primary-bg);
  border-radius: 16rpx;
  padding: 22rpx 20rpx;
}
.rank-title {
  display: block;
  font-size: 24rpx;
  color: var(--lz-text-sub);
}
.rank-value {
  display: block;
  margin-top: 8rpx;
  font-size: 28rpx;
  font-weight: 700;
  color: var(--lz-primary);
}
.member-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 22rpx 0;
  border-bottom: 2rpx solid var(--lz-border);
}
.member-name {
  font-size: 30rpx;
  color: var(--lz-text);
}
.member-role {
  margin-left: 12rpx;
  font-size: 22rpx;
  color: var(--lz-gold-text);
  background: var(--lz-gold-bg);
  border-radius: 8rpx;
  padding: 4rpx 12rpx;
}
.member-balance {
  font-weight: 700;
  color: var(--lz-primary);
}
.record-row {
  padding: 18rpx 0;
  font-size: 28rpx;
  border-bottom: 2rpx solid var(--lz-border);
  color: var(--lz-text);
}
.plus {
  color: var(--lz-plus);
  font-weight: 700;
}
.minus {
  color: var(--lz-minus);
  font-weight: 700;
}
.revoked {
  margin-left: 12rpx;
  font-size: 22rpx;
  color: var(--lz-text-muted);
}
.hint {
  color: var(--lz-text-muted);
  font-size: 26rpx;
}
</style>
