<template>
  <view class="page" v-if="snapshot">
    <view class="room-head">
      <view class="head-top">
        <text class="eyebrow">麟州酒局 · {{ roomStatus }}</text>
        <view class="seal">
          <text>记账</text>
        </view>
      </view>
      <text class="room-title">{{ displayTitle }}</text>
      <view class="room-code-line">
        <text class="code-label">房号</text>
        <text class="room-code">{{ code }}</text>
      </view>
      <text v-if="locationText" class="room-loc">席设 {{ locationText }}</text>
    </view>

    <RoomInviteCard :room-code="code" :title="displayTitle" />

    <view class="ledger-section">
      <view class="section-head">
        <text class="section-index">01</text>
        <text class="card-title">桌上风向</text>
      </view>
      <view v-if="score?.rankCards.length" class="rank-grid">
        <view v-for="c in score.rankCards" :key="c.kind" class="rank-item">
          <text class="rank-title">{{ c.title }}</text>
          <text class="rank-value">{{ c.nickname ? c.nickname + '·' : '' }}{{ c.valueText }}</text>
        </view>
      </view>
      <text v-else class="hint">还没有记分，等房主开场</text>
    </view>

    <view class="ledger-section">
      <view class="section-head">
        <text class="section-index">02</text>
        <text class="card-title">各人酒账</text>
      </view>
      <view v-for="m in score?.members ?? snapshot.members" :key="m.userId" class="member-row">
        <view class="member-avatar">{{ memberInitial(m.nickname) }}</view>
        <view class="member-id">
          <view class="member-name-line">
            <text class="member-name">{{ m.nickname }}</text>
            <text class="member-role">{{ roleText(m.role) }}</text>
          </view>
          <text class="member-sub">本桌成员</text>
        </view>
        <text class="member-balance">{{ balanceText(m) }}</text>
      </view>
    </view>

    <view class="ledger-section">
      <view class="section-head">
        <text class="section-index">03</text>
        <text class="card-title">最近流水</text>
      </view>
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
import RoomInviteCard from '@/components/room-invite-card.vue'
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
const roomStatus = computed(() =>
  snapshot.value?.room.status === 'closed' ? '已封账' : '正在开席',
)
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

function memberInitial(name: string): string {
  return name.trim().slice(0, 1) || '客'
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
  min-height: 100vh;
  padding: 24rpx 24rpx 56rpx;
  background-color: #ece5d8;
  background-image:
    linear-gradient(rgba(255, 253, 248, 0.76), rgba(255, 253, 248, 0.76)),
    repeating-linear-gradient(0deg, transparent 0, transparent 11rpx, rgba(23, 61, 49, 0.04) 12rpx);
}

.room-head {
  position: relative;
  margin-bottom: 24rpx;
  padding: 40rpx 34rpx 34rpx;
  overflow: hidden;
  color: #fffdf8;
  background: #173d31;
}

.room-head::after {
  position: absolute;
  right: -44rpx;
  bottom: -74rpx;
  width: 220rpx;
  height: 220rpx;
  content: "";
  border: 2rpx solid rgba(255, 253, 248, 0.12);
  border-radius: 50%;
}

.head-top {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
}

.eyebrow {
  color: rgba(255, 253, 248, 0.62);
  font-size: 21rpx;
  letter-spacing: 5rpx;
}

.seal {
  display: flex;
  width: 68rpx;
  height: 68rpx;
  align-items: center;
  justify-content: center;
  color: #f0c3b3;
  font-family: "Songti SC", "STSong", serif;
  font-size: 21rpx;
  letter-spacing: 2rpx;
  border: 3rpx solid #b64b40;
  transform: rotate(6deg);
}

.room-title {
  display: block;
  margin-top: 22rpx;
  color: #fffdf8;
  font-family: "Songti SC", "STSong", serif;
  font-size: 50rpx;
  font-weight: 700;
  letter-spacing: 3rpx;
}

.room-code-line {
  display: flex;
  align-items: baseline;
  gap: 14rpx;
  margin-top: 22rpx;
}

.code-label {
  color: rgba(255, 253, 248, 0.54);
  font-size: 20rpx;
  letter-spacing: 3rpx;
}

.room-code {
  color: #f0c3b3;
  font-family: "Courier New", monospace;
  font-size: 38rpx;
  font-weight: 700;
  letter-spacing: 5rpx;
}

.room-loc {
  display: block;
  margin-top: 16rpx;
  color: rgba(255, 253, 248, 0.72);
  font-size: 24rpx;
}

.ledger-section {
  margin-bottom: 24rpx;
  padding: 30rpx 30rpx 24rpx;
  background: #fffdf8;
  border: 2rpx solid #d8cdb8;
}

.section-head {
  display: flex;
  align-items: baseline;
  gap: 16rpx;
  margin-bottom: 22rpx;
  padding-bottom: 14rpx;
  border-bottom: 2rpx solid #e5dccb;
}

.section-index {
  color: #a3312c;
  font-family: "Courier New", monospace;
  font-size: 20rpx;
  font-weight: 700;
}

.card-title {
  color: #173d31;
  font-family: "Songti SC", "STSong", serif;
  font-size: 31rpx;
  font-weight: 700;
  letter-spacing: 2rpx;
}

.rank-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
}

.rank-item {
  width: calc(50% - 8rpx);
  background: #f5efe3;
  border-left: 5rpx solid #a3312c;
  padding: 22rpx 20rpx;
}

.rank-title {
  display: block;
  font-size: 24rpx;
  color: #7e776b;
}

.rank-value {
  display: block;
  margin-top: 8rpx;
  font-size: 28rpx;
  font-weight: 700;
  color: #173d31;
}

.member-row {
  display: flex;
  align-items: center;
  gap: 18rpx;
  padding: 20rpx 0;
  border-bottom: 2rpx solid #ebe4d7;
}

.member-row:last-child {
  border-bottom: 0;
}

.member-avatar {
  display: flex;
  width: 62rpx;
  height: 62rpx;
  flex: 0 0 62rpx;
  align-items: center;
  justify-content: center;
  color: #fffdf8;
  font-family: "Songti SC", "STSong", serif;
  font-size: 28rpx;
  font-weight: 700;
  background: #173d31;
  border-radius: 50%;
}

.member-id {
  min-width: 0;
  flex: 1;
}

.member-name-line {
  display: flex;
  align-items: center;
  gap: 10rpx;
}

.member-name {
  font-size: 30rpx;
  color: #173d31;
  font-weight: 600;
}

.member-role {
  padding: 2rpx 8rpx;
  color: #a3312c;
  font-size: 19rpx;
  border: 2rpx solid #d9a49c;
}

.member-sub {
  display: block;
  margin-top: 5rpx;
  color: #999083;
  font-size: 20rpx;
}

.member-balance {
  flex: 0 0 auto;
  color: #173d31;
  font-family: "Courier New", monospace;
  font-weight: 700;
  text-align: right;
}

.record-row {
  padding: 18rpx 0;
  font-size: 28rpx;
  border-bottom: 2rpx solid #ebe4d7;
  color: #3e5149;
}

.record-row:last-child {
  border-bottom: 0;
}

.plus {
  color: #1f7a49;
  font-weight: 700;
}

.minus {
  color: #a3312c;
  font-weight: 700;
}

.revoked {
  margin-left: 12rpx;
  font-size: 22rpx;
  color: #9b9285;
}

.hint {
  color: #918879;
  font-size: 26rpx;
}
</style>
