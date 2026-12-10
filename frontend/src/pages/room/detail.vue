<template>
  <view class="page" v-if="snapshot">
    <view class="room-head card">
      <text class="room-title">{{ displayTitle }}</text>
      <text class="room-code">房号 {{ code }}</text>
      <text v-if="locationText" class="room-loc">📍 {{ locationText }}</text>
    </view>

    <view class="card">
      <view class="card-title">统计</view>
      <view v-if="score?.rankCards.length" class="rank-grid">
        <view v-for="c in score.rankCards" :key="c.kind" class="rank-item">
          <text class="rank-title">{{ c.title }}</text>
          <text class="rank-value">{{ c.nickname ? c.nickname + '·' : '' }}{{ c.valueText }}</text>
        </view>
      </view>
      <text v-else class="hint">还没有记分，等房主开场</text>
    </view>

    <view class="card">
      <view class="card-title">成员记分</view>
      <view v-for="m in score?.members ?? snapshot.members" :key="m.userId" class="member-row">
        <view class="member-id">
          <text class="member-name">{{ m.nickname }}</text>
          <text class="member-role">{{ roleText(m.role) }}</text>
        </view>
        <text class="member-balance">{{ balanceText(m) }}</text>
      </view>
    </view>

    <view class="card">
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
.card {
  background: #fff;
  border-radius: 20rpx;
  padding: 28rpx;
  margin-bottom: 24rpx;
}
.room-title {
  display: block;
  font-size: 38rpx;
  font-weight: 700;
}
.room-code {
  display: block;
  margin-top: 10rpx;
  color: #8b2e1f;
  font-size: 28rpx;
  letter-spacing: 4rpx;
}
.room-loc {
  display: block;
  margin-top: 8rpx;
  color: #7a6657;
  font-size: 26rpx;
}
.card-title {
  font-size: 30rpx;
  font-weight: 600;
  margin-bottom: 20rpx;
}
.rank-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
}
.rank-item {
  width: calc(50% - 8rpx);
  background: #f7f3ec;
  border-radius: 14rpx;
  padding: 20rpx;
}
.rank-title {
  display: block;
  font-size: 24rpx;
  color: #7a6657;
}
.rank-value {
  display: block;
  margin-top: 8rpx;
  font-size: 28rpx;
  font-weight: 600;
}
.member-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20rpx 0;
  border-bottom: 2rpx solid #f3ece2;
}
.member-name {
  font-size: 30rpx;
}
.member-role {
  margin-left: 12rpx;
  font-size: 22rpx;
  color: #8b2e1f;
  background: #f3ece2;
  border-radius: 8rpx;
  padding: 4rpx 10rpx;
}
.member-balance {
  font-weight: 600;
  color: #8b2e1f;
}
.record-row {
  padding: 16rpx 0;
  font-size: 28rpx;
  border-bottom: 2rpx solid #f3ece2;
}
.plus {
  color: #2e7d32;
}
.minus {
  color: #c62828;
}
.revoked {
  margin-left: 12rpx;
  font-size: 22rpx;
  color: #9a8a7d;
}
.hint {
  color: #9a8a7d;
  font-size: 26rpx;
}
</style>
