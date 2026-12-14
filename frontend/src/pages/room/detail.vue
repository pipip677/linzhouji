<template>
  <UiPage>
    <template v-if="snapshot">
      <view class="page-head">
        <text class="page-label">喝酒记分</text>
        <UiBadge
          :tone="snapshot.room.status === 'active' ? 'success' : 'muted'"
          dot
        >
          {{ roomStatus }}
        </UiBadge>
      </view>
      <UiCard tone="primary" class="room-overview">
        <text class="room-title">{{ displayTitle }}</text>
        <view class="room-code-row" @click="copyRoomCode">
          <text class="room-code">{{ code }}</text>
          <text class="copy-code">复制房号</text>
        </view>
        <view class="room-meta">
          <text>{{ snapshot.members.length }} 位成员</text>
          <view class="meta-dot" />
          <text>
            {{ snapshot.room.settings.bottleSize }}
            {{ snapshot.room.settings.unitName }} = 1 瓶
          </text>
        </view>
        <text v-if="locationText" class="room-location">
          {{ locationText }}
        </text>
      </UiCard>
      <view
        v-if="
          snapshot.room.status === 'active' && snapshot.members.length === 1
        "
        class="solo-note"
      >
        <view class="note-icon">＋</view>
        <view>
          <text class="note-title">一个人，也能先记一桌</text>
          <text class="note-sub">
            添加朋友的名字，由你代记；也可以邀请好友加入。
          </text>
        </view>
      </view>
      <view v-if="score?.rankCards.length" class="stats-grid">
        <UiCard
          v-for="card in score.rankCards"
          :key="card.kind"
          compact
          class="stat-card"
        >
          <text class="stat-label">{{ card.title }}</text>
          <text class="stat-value">{{ card.valueText }}</text>
          <text class="stat-name">{{ card.nickname || '全桌累计' }}</text>
        </UiCard>
      </view>
      <view class="section-head">
        <view>
          <text class="section-title">成员酒账</text>
          <text class="section-caption">
            {{ canScore ? '点选成员，记下这一杯' : '每个人的酒账，一目了然' }}
          </text>
        </view>
        <UiButton
          v-if="snapshot.room.status === 'active'"
          size="small"
          variant="secondary"
          :block="false"
          @click="showMembers = true"
        >
          ＋ 添加成员
        </UiButton>
      </view>
      <view class="members">
        <UiCard
          v-for="m in score?.members ?? snapshot.members"
          :key="m.userId"
          compact
          class="member-card"
          @click="openScore(m)"
        >
          <view class="member-content">
            <UiAvatar
              :name="m.nickname"
              :src="m.avatarUrl"
              :tone="m.isGuest ? 'warm' : 'green'"
            />
            <view class="member-copy">
              <view class="member-name-row">
                <text class="member-name">{{ m.nickname }}</text>
                <UiBadge
                  v-if="m.role !== 'member'"
                  :tone="m.role === 'owner' ? 'success' : 'muted'"
                >
                  {{ roleText(m.role) }}
                </UiBadge>
              </view>
              <text class="member-note">
                {{ m.isGuest ? '手动添加 · 无需加入' : '已加入酒局' }}
              </text>
            </view>
            <view class="member-score">
              <text class="balance">{{ balanceText(m) }}</text>
              <text class="score-action">
                {{ canScore ? '记一笔 ›' : '当前酒账' }}
              </text>
            </view>
          </view>
        </UiCard>
      </view>
      <view class="section-head">
        <text class="section-title">最近流水</text>
        <text class="record-count">最新 {{ records.length }} 笔</text>
      </view>
      <UiCard class="records-card">
        <UiEmpty
          v-if="!records.length"
          title="第一杯，还没记下"
          :description="
            canScore ? '点击上方成员，开始记分吧。' : '等房主记下第一笔酒账。'
          "
        />
        <view
          v-for="r in records"
          :key="r.id"
          class="record"
          :class="{ revoked: r.revoked }"
        >
          <view class="record-symbol" :class="{ negative: r.delta < 0 }">
            {{ r.delta > 0 ? '＋' : '−' }}
          </view>
          <view class="record-copy">
            <text class="record-title">{{ r.targetNickname }}</text>
            <text class="record-sub">
              {{ r.operatorNickname }}记分 · {{ formatTime(r.createdAt)
              }}{{ r.revoked ? ' · 已撤销' : '' }}
            </text>
            <text v-if="r.remark" class="record-remark">{{ r.remark }}</text>
          </view>
          <text class="record-delta" :class="{ negative: r.delta < 0 }">
            {{ r.delta > 0 ? '+' : '' }}{{ r.delta }}
            <text>{{ snapshot.room.settings.unitName }}</text>
          </text>
        </view>
      </UiCard>
      <text class="save-note">酒账自动保存，退出后也能在「我的」中找到。</text>
      <MemberSheet
        v-if="showMembers"
        :room-code="code"
        :title="displayTitle"
        :can-add-guest="canAddGuest"
        @close="showMembers = false"
        @added="memberAdded"
      />
      <ScoreSheet
        v-if="selectedMember"
        :room-code="code"
        :member="selectedMember"
        :unit-name="snapshot.room.settings.unitName"
        @close="selectedMember = null"
        @saved="scoreSaved"
      />
    </template>
    <UiEmpty
      v-else
      :title="loading ? '正在打开酒局…' : '暂时无法打开酒局'"
      :description="loading ? '' : loadError"
    >
      <UiButton v-if="!loading && code" @click="refresh">重新加载</UiButton>
    </UiEmpty>
  </UiPage>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import UiPage from '@/components/ui/ui-page.vue'
import UiCard from '@/components/ui/ui-card.vue'
import UiButton from '@/components/ui/ui-button.vue'
import UiBadge from '@/components/ui/ui-badge.vue'
import UiAvatar from '@/components/ui/ui-avatar.vue'
import UiEmpty from '@/components/ui/ui-empty.vue'

import {
  onHide,
  onLoad,
  onShow,
  onUnload,
  onShareAppMessage,
} from '@dcloudio/uni-app'
import MemberSheet from '@/modules/drink/components/member-sheet.vue'
import ScoreSheet from '@/modules/drink/components/score-sheet.vue'
import { getRoom } from '@/modules/room/api'
import { getScoreboard, listRecords } from '@/modules/drink/api'
import { formatBalance } from '@/modules/drink/domain'
import { useAuth } from '@/store/auth'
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
const showMembers = ref(false)
const selectedMember = ref<RoomMember | MemberScore | null>(null)
const loading = ref(true)
const loadError = ref('')
const { state: authState, ensureLogin } = useAuth()
let pollTimer: ReturnType<typeof setInterval> | undefined
let fetchPromise: Promise<void> | null = null

const displayTitle = computed(
  () => snapshot.value?.room.settings.title || '好友酒局',
)
const roomStatus = computed(() =>
  snapshot.value?.room.status === 'closed' ? '已结束' : '进行中',
)
const locationText = computed(() => snapshot.value?.room.location.name || '')
const myRole = computed(
  () =>
    snapshot.value?.members.find((m) => m.userId === authState.user?.id)?.role,
)
const canAddGuest = computed(
  () => snapshot.value?.room.status === 'active' && myRole.value === 'owner',
)
const canScore = computed(
  () =>
    snapshot.value?.room.status === 'active' &&
    (myRole.value === 'owner' || myRole.value === 'admin'),
)

onLoad((query) => {
  code.value = String(query?.code ?? '').toUpperCase()
  if (!code.value) {
    loadError.value = '缺少房间号'
    loading.value = false
  }
})

onShow(() => {
  void refresh()
  stopPoll()
  pollTimer = setInterval(() => {
    if (
      snapshot.value?.room.status === 'active' &&
      !showMembers.value &&
      !selectedMember.value
    )
      void loadAll(true)
  }, 5000)
})
onHide(stopPoll)
onUnload(stopPoll)

// #ifdef MP-WEIXIN
onShareAppMessage(() => ({
  title: `${displayTitle.value} · 一起入席记分`,
  path: `/pages/room/join?room=${code.value}`,
}))
// #endif

function stopPoll() {
  if (pollTimer) clearInterval(pollTimer)
  pollTimer = undefined
}

async function refresh() {
  if (!code.value) return
  loading.value = true
  try {
    await ensureLogin()
    await loadAll()
  } catch (e) {
    loadError.value = (e as Error).message
  } finally {
    loading.value = false
  }
}

async function loadAll(silent = false) {
  if (fetchPromise) {
    await fetchPromise
    if (silent) return
  }
  const task = (async () => {
    try {
      const [room, board, recordPage] = await Promise.all([
        getRoom(code.value),
        getScoreboard(code.value),
        listRecords(code.value, 0, 10),
      ])
      snapshot.value = room
      score.value = board
      records.value = recordPage.records
      loadError.value = ''
    } catch (e) {
      loadError.value = (e as Error).message
      if (!silent && snapshot.value)
        uni.showToast({ icon: 'none', title: loadError.value })
    }
  })()
  fetchPromise = task
  await task
  if (fetchPromise === task) fetchPromise = null
}

function copyRoomCode() {
  uni.setClipboardData({
    data: code.value,
    success: () => uni.showToast({ icon: 'none', title: '房间号已复制' }),
  })
}

function formatTime(timestamp: number): string {
  const date = new Date(timestamp * 1000)
  return `${String(date.getHours()).padStart(2, '0')}:${String(date.getMinutes()).padStart(2, '0')}`
}

function openScore(member: RoomMember | MemberScore) {
  if (canScore.value) selectedMember.value = member
}

async function memberAdded() {
  showMembers.value = false
  await loadAll()
}

async function scoreSaved() {
  selectedMember.value = null
  await loadAll()
}

function roleText(role: string): string {
  return role === 'owner' ? '房主' : role === 'admin' ? '管理员' : '成员'
}

function balanceText(m: MemberScore | RoomMember): string {
  if ('balance' in m)
    return formatBalance(
      m.balance,
      snapshot.value?.room.settings.bottleSize ?? 20,
    )
  return '—'
}
</script>
<style scoped>
.page-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: 0 0 24rpx;
}
.page-label {
  color: var(--ui-secondary);
  font-size: 25rpx;
}
.room-overview {
  padding: 36rpx;
}
.room-title {
  display: block;
  font-size: 44rpx;
  line-height: 1.5;
  font-weight: 650;
}
.room-code-row {
  display: inline-flex;
  align-items: center;
  gap: 20rpx;
  margin-top: 22rpx;
}
.room-code {
  color: #dceecb;
  font-family: 'SFMono-Regular', Consolas, monospace;
  font-size: 42rpx;
  font-weight: 600;
  letter-spacing: 5rpx;
}
.copy-code {
  padding: 8rpx 14rpx;
  color: #d2e4d8;
  font-size: 21rpx;
  background: rgba(255, 255, 255, 0.1);
  border-radius: 12rpx;
}
.room-meta {
  display: flex;
  align-items: center;
  gap: 18rpx;
  margin-top: 30rpx;
  color: #bdd7c9;
  font-size: 24rpx;
}
.meta-dot {
  width: 5rpx;
  height: 5rpx;
  border-radius: 50%;
  background: currentColor;
}
.room-location {
  display: block;
  margin-top: 16rpx;
  color: #bdd7c9;
  font-size: 24rpx;
}
.solo-note {
  display: flex;
  align-items: flex-start;
  gap: 16rpx;
  padding: 28rpx 4rpx;
}
.note-icon {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 44rpx;
  height: 44rpx;
  border-radius: 15rpx;
  color: var(--ui-primary);
  background: #e3ece6;
  font-size: 30rpx;
}
.note-title {
  display: block;
  color: var(--ui-primary);
  font-size: 25rpx;
  font-weight: 600;
}
.note-sub {
  display: block;
  margin-top: 8rpx;
  color: var(--ui-secondary);
  font-size: 23rpx;
  line-height: 1.7;
}
.stats-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
  margin-top: 24rpx;
}
.stat-card {
  width: calc(50% - 8rpx);
  min-width: 0;
}
.stat-label {
  display: block;
  color: var(--ui-secondary);
  font-size: 23rpx;
}
.stat-value {
  display: block;
  margin-top: 14rpx;
  color: var(--ui-primary);
  font-size: 34rpx;
  font-weight: 650;
  line-height: 1.5;
}
.stat-name {
  display: block;
  margin-top: 8rpx;
  color: var(--ui-secondary);
  font-size: 24rpx;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16rpx;
  margin: 36rpx 0 22rpx;
}
.section-title {
  display: block;
  font-size: 34rpx;
  font-weight: 650;
}
.section-caption {
  display: block;
  margin-top: 10rpx;
  color: var(--ui-secondary);
  font-size: 23rpx;
}
.member-card {
  margin-bottom: 16rpx;
}
.member-content {
  display: flex;
  align-items: center;
  gap: 20rpx;
}
.member-copy {
  flex: 1;
  min-width: 0;
}
.member-name-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10rpx;
}
.member-name {
  max-width: 100%;
  color: var(--ui-text);
  font-size: 29rpx;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.member-note {
  display: block;
  margin-top: 10rpx;
  color: var(--ui-secondary);
  font-size: 22rpx;
}
.member-score {
  flex-shrink: 0;
  max-width: 45%;
  text-align: right;
}
.balance {
  display: block;
  color: var(--ui-primary);
  font-size: 31rpx;
  font-weight: 650;
  font-variant-numeric: tabular-nums;
}
.score-action {
  display: block;
  margin-top: 10rpx;
  color: var(--ui-secondary);
  font-size: 22rpx;
}
.record-count {
  color: var(--ui-muted);
  font-size: 23rpx;
}
.records-card {
  padding: 10rpx 28rpx;
}
.record {
  display: flex;
  align-items: center;
  gap: 18rpx;
  padding: 26rpx 0;
  border-bottom: 1px solid var(--ui-border);
}
.record:last-child {
  border-bottom: 0;
}
.record-symbol {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 64rpx;
  height: 64rpx;
  color: var(--ui-primary);
  background: var(--ui-primary-soft);
  border-radius: 22rpx;
  font-size: 32rpx;
}
.record-symbol.negative {
  color: var(--ui-danger);
  background: var(--ui-danger-soft);
}
.record-copy {
  flex: 1;
  min-width: 0;
}
.record-title {
  display: block;
  color: var(--ui-text);
  font-size: 27rpx;
  font-weight: 500;
  overflow-wrap: break-word;
}
.record-sub {
  display: block;
  margin-top: 8rpx;
  color: var(--ui-muted);
  font-size: 21rpx;
}
.record-remark {
  display: block;
  margin-top: 8rpx;
  color: var(--ui-secondary);
  font-size: 23rpx;
}
.record-delta {
  flex-shrink: 0;
  color: var(--ui-primary);
  font-size: 34rpx;
  font-weight: 650;
}
.record-delta text {
  font-size: 22rpx;
  font-weight: 400;
}
.record-delta.negative {
  color: var(--ui-danger);
}
.revoked {
  opacity: 0.5;
}
.save-note {
  display: block;
  margin: 28rpx 0 0;
  color: var(--ui-muted);
  font-size: 22rpx;
  line-height: 1.7;
  text-align: center;
}
</style>
