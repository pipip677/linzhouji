<template>
  <UiPage>
    <template v-if="snapshot">
      <view class="page-head">
        <text class="page-label">喝酒记分</text>
        <view class="head-actions">
          <UiButton v-if="canScore" size="small" variant="secondary" :block="false" @click="showSettings = true">
            房间设置
          </UiButton>
          <UiButton
            size="small"
            variant="ghost"
            :block="false"
            @click="showLogs = true"
          >
            记账记录 ↗
          </UiButton>
        </view>
      </view>
      <UiCard tone="primary" class="room-overview">
        <view class="overview-title">
          <text class="room-title">{{ displayTitle }}</text>
          <UiBadge
            :tone="snapshot.room.status === 'active' ? 'success' : 'muted'"
            dot
          >
            {{ roomStatus }}
          </UiBadge>
        </view>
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
        <view class="overview-actions">
          <UiButton
            size="small"
            variant="light"
            :block="false"
            :loading="exporting"
            :disabled="!canExport"
            @click="exportBill"
          >
            {{ exporting ? '正在生成图片…' : '存成图片' }}
          </UiButton>
        </view>
      </UiCard>
      <BottlePodium v-if="score" :members="score.members" />
      <view
        v-if="snapshot.room.status === 'active'"
        class="dice-entry"
        role="button"
        @click="openDice"
      >
        <view class="dice-entry-icon">🎲</view>
        <view class="dice-entry-copy">
          <text class="dice-entry-title">吹牛骰子</text>
          <text class="dice-entry-sub">每人摇自己的，盖好再叫点</text>
        </view>
        <text class="dice-entry-go">快速开局 ›</text>
      </view>
      <view v-if="previousError" class="previous-error">
        <text>上次的酒账没加载出来</text>
        <UiButton size="small" variant="ghost" @click="loadPrevious">
          再试一次
        </UiButton>
      </view>
      <PreviousSessionCard v-if="previousSession" :session="previousSession" />
      <view v-if="snapshot.room.status === 'closed'" class="archive-note">
        <text>这桌已经散场</text>
        <text>酒账都留着，往下就能看。</text>
      </view>
      <view class="section-head">
        <view>
          <text class="section-title">这桌酒账</text>
          <text class="section-caption">每个人记了多少、还剩多少</text>
        </view>
        <UiButton
          v-if="snapshot.room.status === 'active'"
          size="small"
          variant="secondary"
          :block="false"
          @click="showMembers = true"
        >
          ＋ 加朋友
        </UiButton>
      </view>
      <RunningLedger
        v-if="score"
        :focus-member="focusMember"
        :members="score.members"
        :records="records"
        :initial-score="snapshot.room.settings.initialScore"
        :bottle-size="snapshot.room.settings.bottleSize"
        :unit-name="snapshot.room.settings.unitName"
        :can-score="canScore"
        @score="openScore"
        @bottle="openBottle"
      />
      <view v-if="score?.rankCards.length" class="stats-grid">
        <UiCard
          v-for="card in score.rankCards"
          :key="card.kind"
          compact
          class="stat-card"
        >
          <text class="stat-label">{{ card.title }}</text>
          <text class="stat-value">{{ card.valueText }}</text>
          <text class="stat-name">{{ card.nickname || '全桌合计' }}</text>
        </UiCard>
      </view>
      <view class="session-controls">
        <UiButton v-if="canScore" variant="danger" @click="showEnd = true">
          结束这桌
        </UiButton>
        <UiButton
          v-else-if="snapshot.room.status === 'closed' && canRestart"
          :loading="restarting"
          @click="restart"
        >
          带上代记名单，再开一局
        </UiButton>
      </view>
      <EndRoomSheet
        v-if="showEnd"
        :room-code="code"
        :title="displayTitle"
        @close="showEnd = false"
        @ended="ended"
      />
      <SettingsSheet
        v-if="showSettings"
        :room-code="code"
        :settings="snapshot.room.settings"
        @close="showSettings = false"
        @saved="settingsSaved"
      />
      <text class="save-note">酒账自动保存，退出后也能在「我的」中找到。</text>
      <RecordLogSheet
        v-if="showLogs"
        :records="records"
        :unit-name="snapshot.room.settings.unitName"
        @close="showLogs = false"
      />
      <BottleSheet
        v-if="bottleMember"
        :room-code="code"
        :member="bottleMember"
        :bottle-size="snapshot.room.settings.bottleSize"
        :unit-name="snapshot.room.settings.unitName"
        :allow-debt="snapshot.room.settings.allowDebt"
        @close="bottleMember = null"
        @saved="bottleSaved"
      />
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
      <BillExportCanvas ref="billExportRef" />
    </template>
    <UiEmpty
      v-else
      :title="loading ? '正在打开酒局…' : '这桌酒局没打开'"
      :description="loading ? '' : loadError"
    >
      <UiButton v-if="!loading && code" @click="refresh">再试一次</UiButton>
    </UiEmpty>
  </UiPage>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import UiPage from '@/components/ui/ui-page.vue'
import UiCard from '@/components/ui/ui-card.vue'
import UiButton from '@/components/ui/ui-button.vue'
import UiBadge from '@/components/ui/ui-badge.vue'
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
import EndRoomSheet from '@/modules/room/components/end-room-sheet.vue'
import SettingsSheet from '@/modules/room/components/settings-sheet.vue'
import PreviousSessionCard from '@/modules/drink/components/previous-session-card.vue'
import { getRoom, nextRoom } from '@/modules/room/api'
import {
  getScoreboard,
  listAllRecords,
  getPreviousSession,
} from '@/modules/drink/api'
import RunningLedger from '@/modules/drink/components/running-ledger.vue'
import BottleSheet from '@/modules/drink/components/bottle-sheet.vue'
import RecordLogSheet from '@/modules/drink/components/record-log-sheet.vue'
import BottlePodium from '@/modules/drink/components/bottle-podium.vue'
import BillExportCanvas from '@/modules/drink/components/bill-export-canvas.vue'
import { buildBillExportData } from '@/modules/drink/bill-export'
import { useAuth } from '@/store/auth'
import type {
  DrinkRecord,
  MemberScore,
  RoomMember,
  RoomSnapshot,
  ScoreView,
  PreviousSession,
} from '@/types/api'

const code = ref('')
const focusMember = ref(0)
const previousSession = ref<PreviousSession | null>(null)
const previousError = ref('')
const showEnd = ref(false)
const showSettings = ref(false)
const restarting = ref(false)
const snapshot = ref<RoomSnapshot | null>(null)
const score = ref<ScoreView | null>(null)
const records = ref<DrinkRecord[]>([])
const showMembers = ref(false)
const showLogs = ref(false)
const bottleMember = ref<MemberScore | null>(null)
const selectedMember = ref<RoomMember | MemberScore | null>(null)
const billExportRef = ref<InstanceType<typeof BillExportCanvas> | null>(null)
const exporting = ref(false)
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
const canRestart = computed(
  () => myRole.value === 'owner' || myRole.value === 'admin',
)
const canScore = computed(
  () =>
    snapshot.value?.room.status === 'active' &&
    (myRole.value === 'owner' || myRole.value === 'admin'),
)
const canExport = computed(
  () => Boolean(snapshot.value && score.value && !exporting.value),
)

onLoad((query) => {
  code.value = String(query?.code ?? '').toUpperCase()
  focusMember.value = Number(query?.member) || 0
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
      !selectedMember.value &&
      !bottleMember.value &&
      !showLogs.value &&
      !showSettings.value &&
      !showEnd.value &&
      !exporting.value
    )
      void loadAll(true)
  }, 5000)
})
onHide(stopPoll)
onUnload(stopPoll)

// #ifdef MP-WEIXIN
onShareAppMessage(() => ({
  title: `${displayTitle.value} · 来一起记酒账`,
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
    await loadPrevious()
  } catch (e) {
    loadError.value = (e as Error).message
  } finally {
    loading.value = false
  }
}

async function loadPrevious() {
  previousError.value = ''
  try {
    previousSession.value = (await getPreviousSession(code.value)).session
  } catch (e) {
    previousError.value = (e as Error).message
  }
}

async function loadAll(silent = false) {
  if (fetchPromise) {
    await fetchPromise
    if (silent) return
  }
  const task = (async () => {
    try {
      // 有人同时记账时重读，避免汇总和逐笔账单来自不同房间版本
      for (let attempt = 0; attempt < 3; attempt += 1) {
        const before = await getRoom(code.value)
        const [board, allRecords] = await Promise.all([
          getScoreboard(code.value),
          listAllRecords(code.value),
        ])
        const room = await getRoom(code.value)
        if (before.room.version !== room.room.version) continue
        snapshot.value = room
        score.value = board
        records.value = allRecords
        loadError.value = ''
        return
      }
      throw new Error('酒账刚有更新，请稍后刷新')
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

// 骰子是每台手机各自摇的端上玩法，带上房号仅用于在骰子页快速返回本局。
function openDice() {
  uni.navigateTo({ url: `/modules/dice/pages/index?room=${code.value}` })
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

async function ended() {
  showEnd.value = false
  await loadAll()
}
async function settingsSaved(updated: RoomSnapshot) {
  snapshot.value = updated
  showSettings.value = false
  await loadAll()
}
async function restart() {
  if (restarting.value) return
  restarting.value = true
  try {
    const room = await nextRoom(code.value)
    uni.redirectTo({ url: `/pages/room/detail?code=${room.room.code}` })
  } catch (e) {
    uni.showToast({ icon: 'none', title: (e as Error).message })
  } finally {
    restarting.value = false
  }
}
function openBottle(member: MemberScore) {
  if (canScore.value) bottleMember.value = member
}
async function bottleSaved() {
  bottleMember.value = null
  await loadAll()
}

async function exportBill() {
  if (!billExportRef.value || !snapshot.value || !score.value) return
  exporting.value = true
  try {
    await billExportRef.value.exportImage(
      buildBillExportData({
        title: displayTitle.value,
        roomCode: snapshot.value.room.code,
        statusText: snapshot.value.room.status === 'closed' ? '已结束' : '进行中',
        bottleSize: snapshot.value.room.settings.bottleSize,
        unitName: snapshot.value.room.settings.unitName,
        initialScore: snapshot.value.room.settings.initialScore,
        members: score.value.members,
        records: records.value,
      }),
    )
  } finally {
    exporting.value = false
  }
}
</script>
<style scoped>
.dice-entry {
  display: flex;
  align-items: center;
  gap: 18rpx;
  margin-top: 22rpx;
  padding: 22rpx 26rpx;
  border: 1rpx solid rgba(214, 180, 105, 0.32);
  border-radius: 24rpx;
  background:
    radial-gradient(ellipse at 8% 20%, rgba(214, 180, 105, 0.16), transparent 52%),
    linear-gradient(135deg, #151d36, #0b1020);
  box-shadow: 0 10rpx 26rpx rgba(14, 23, 43, 0.16);
}
.dice-entry-icon {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 68rpx;
  height: 68rpx;
  border: 1rpx solid rgba(232, 205, 143, 0.34);
  border-radius: 18rpx;
  background: rgba(255, 255, 255, 0.07);
  font-size: 38rpx;
}
.dice-entry-copy {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
  gap: 7rpx;
}
.dice-entry-title {
  color: #f2e5c6;
  font-size: 29rpx;
  font-weight: 650;
}
.dice-entry-sub {
  color: rgba(226, 211, 177, 0.58);
  font-size: 22rpx;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.dice-entry-go {
  flex: none;
  color: #d9ba76;
  font-size: 23rpx;
  font-weight: 600;
}
.previous-error {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12rpx;
  margin-top: 22rpx;
  color: var(--ui-secondary);
  font-size: 23rpx;
}
.session-controls {
  margin-top: 32rpx;
}
.archive-note {
  display: flex;
  flex-direction: column;
  gap: 10rpx;
  padding: 26rpx;
  margin-top: 26rpx;
  border-radius: 24rpx;
  background: var(--ui-inset);
  color: var(--ui-secondary);
  font-size: 24rpx;
  line-height: 1.6;
}
.archive-note text:first-child {
  font-size: 28rpx;
  font-weight: 600;
  color: var(--ui-primary);
}

.overview-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20rpx;
}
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
.head-actions {
  display: flex;
  align-items: center;
  gap: 8rpx;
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
.overview-actions {
  display: flex;
  justify-content: flex-end;
  margin-top: 24rpx;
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
.stat-card:last-child:nth-child(odd) {
  width: 100%;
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
.save-note {
  display: block;
  margin: 28rpx 0 0;
  color: var(--ui-muted);
  font-size: 22rpx;
  line-height: 1.7;
  text-align: center;
}
</style>
