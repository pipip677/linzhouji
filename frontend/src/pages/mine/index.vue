<template>
  <UiPage active-tab="mine">
    <view class="profile">
      <UiAvatar
        :name="authState.user?.nickname || '我'"
        :src="authState.user?.avatarUrl"
        size="large"
      />
      <view class="profile-copy">
        <text class="eyebrow">我的麟州集</text>
        <text class="profile-name">
          {{ authState.user?.nickname || '欢迎来坐坐' }}
        </text>
        <text class="profile-sub">房间和酒账，随时回来查看。</text>
      </view>
      <UiButton v-if="isLoggedIn" variant="ghost" size="small" :block="false" @click="editingProfile = true">编辑资料</UiButton>
    </view>
    <UiCard v-if="!isLoggedIn">
      <UiEmpty
        title="把相聚的记录留在这里"
        description="登录后，查看你参与过的酒局和牌局。"
      >
        <UiButton @click="editingProfile = true">登录麟州集</UiButton>
      </UiEmpty>
    </UiCard>
    <template v-else>
      <UiCard class="summary">
        <view
          class="summary-item"
          :class="{ selected: statusFilter === 'all' && category === 'all' }"
          @click="selectSummary('all')"
        >
          <text>{{ rooms.length }}</text>
          <text>参与房间</text>
        </view>
        <view
          class="summary-item"
          :class="{ selected: statusFilter === 'active' }"
          @click="selectSummary('active')"
        >
          <text>{{ activeRoomCount }}</text>
          <text>进行中</text>
        </view>
        <view
          class="summary-item"
          :class="{ selected: category === 'drink' }"
          @click="selectSummary('drink')"
        >
          <text>{{ countOf('drink') }}</text>
          <text>喝酒记分</text>
        </view>
      </UiCard>
      <view class="section-head">
        <text class="section-title">我的房间</text>
        <UiButton
          size="small"
          variant="ghost"
          :block="false"
          :loading="loading"
          @click="load"
        >
          刷新 ↻
        </UiButton>
      </view>
      <view class="categories">
        <view
          v-for="tab in tabs"
          :key="tab.kind"
          class="category"
          :class="{ active: category === tab.kind }"
          @click="category = tab.kind"
        >
          <text>{{ tab.label }}</text>
          <text class="category-count">{{ countOf(tab.kind) }}</text>
        </view>
      </view>
      <UiCard compact class="filters">
        <view class="status-options">
          <view
            v-for="option in statusOptions"
            :key="option.value"
            class="status-option"
            :class="{ active: statusFilter === option.value }"
            @click="statusFilter = option.value"
          >
            {{ option.label }}
          </view>
        </view>
        <UiInput v-model="roomQuery" placeholder="搜索房号或房间名" />
        <view class="date-options">
          <view
            v-for="option in dateOptions"
            :key="option.value"
            class="date-option"
            :class="{ active: dateFilter === option.value }"
            @click="dateFilter = option.value"
          >
            {{ option.label }}
          </view>
          <picker mode="date" :value="customDate" @change="onDatePick">
            <view
              class="date-option"
              :class="{ active: dateFilter === 'custom' }"
            >
              {{
                dateFilter === 'custom' && customDate ? customDate : '选日期'
              }}
            </view>
          </picker>
        </view>
      </UiCard>
      <UiEmpty v-if="loading" title="正在查找你的房间…" />
      <UiEmpty
        v-else-if="!visibleRooms.length"
        :title="rooms.length ? '没有找到符合条件的房间' : '还没有房间记录'"
        :description="
          rooms.length
            ? '换个分类、日期或关键词试试。'
            : '去首页开一桌，记录会自动保存在这里。'
        "
      />
      <view v-else class="history-list">
        <text class="result-count">{{ visibleRooms.length }} 个房间</text>
        <UiCard
          v-for="item in visibleRooms"
          :key="`${item.kind}-${item.code}`"
          class="room-entry"
          @click="openRoom(item)"
        >
          <view class="entry-top">
            <UiBadge :tone="item.kind === 'drink' ? 'success' : 'warm'">
              {{ item.kindLabel }}
            </UiBadge>
            <UiBadge :tone="item.archived ? 'muted' : 'success'" dot>
              {{ item.statusLabel }}
            </UiBadge>
            <text class="entry-date">{{ formatDate(item.createdAt) }}</text>
          </view>
          <text class="room-title">{{ item.title }}</text>
          <text class="entry-meta">
            {{ item.memberCount }} 人 · {{ item.metaText }}
          </text>
          <view class="entry-foot">
            <text class="room-code">{{ item.code }}</text>
            <text class="entry-action">
              {{
                item.kind === 'drink'
                  ? item.archived
                    ? '查看账单'
                    : '继续这一局'
                  : item.archived
                    ? '查看记录'
                    : '继续这一局'
              }}
              <text class="arrow">›</text>
            </text>
          </view>
          <view
            v-if="
              item.kind === 'drink' &&
              (item.myRole === 'owner' || item.myRole === 'admin')
            "
            class="room-controls"
            @click.stop
          >
            <UiButton
              v-if="!item.archived"
              variant="danger"
              size="small"
              @click="endingRoom = item"
            >
              结束本次酒局
            </UiButton>
            <UiButton
              v-else
              variant="secondary"
              size="small"
              :loading="restartingCode === item.code"
              @click="restart(item)"
            >
              再开一局
            </UiButton>
          </view>
        </UiCard>
      </view>
      <EndRoomSheet
        v-if="endingRoom"
        :room-code="endingRoom.code"
        :title="endingRoom.title"
        @close="endingRoom = null"
        @ended="roomEnded"
      />
    </template>
    <ProfileSheet v-if="editingProfile" @close="editingProfile = false" @saved="profileSaved" />
  </UiPage>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import UiPage from '@/components/ui/ui-page.vue'
import UiCard from '@/components/ui/ui-card.vue'
import UiButton from '@/components/ui/ui-button.vue'
import UiInput from '@/components/ui/ui-input.vue'
import UiBadge from '@/components/ui/ui-badge.vue'
import UiAvatar from '@/components/ui/ui-avatar.vue'
import UiEmpty from '@/components/ui/ui-empty.vue'
import ProfileSheet from '@/modules/auth/components/profile-sheet.vue'

import { onShow } from '@dcloudio/uni-app'
import EndRoomSheet from '@/modules/room/components/end-room-sheet.vue'
import {
  matchesRoomStatus,
  type RoomStatusFilter,
} from '@/modules/room/history'
import { nextRoom, listAllMyRooms } from '@/modules/room/api'
import { listMyMahjongRooms } from '@/modules/mahjong/api'
import { useAuth } from '@/store/auth'
import type { RoomSummary } from '@/types/api'

type RoomKind = 'drink' | 'mahjong'
type Category = 'all' | RoomKind
type DateFilter = 'all' | 'today' | '7d' | '30d' | 'custom'

interface HistoryRoom {
  code: string
  kind: RoomKind
  kindLabel: string
  title: string
  status: string
  statusLabel: string
  archived: boolean
  memberCount: number
  myRole: string
  createdAt: number
  metaText: string
}

interface MahjongHistorySource {
  code: string
  status: string
  myRole: string
  capacity: number
  memberCount: number
  startScore: number
  myScore: number
  createdAt: number
  closedAt: number
}

const rooms = ref<HistoryRoom[]>([])
const editingProfile = ref(false)
const statusFilter = ref<RoomStatusFilter>('all')
const endingRoom = ref<HistoryRoom | null>(null)
const restartingCode = ref('')
const statusOptions: Array<{ value: RoomStatusFilter; label: string }> = [
  { value: 'all', label: '全部状态' },
  { value: 'active', label: '进行中' },
  { value: 'closed', label: '已结束' },
]
function selectSummary(value: 'all' | 'active' | 'drink') {
  category.value = value === 'drink' ? 'drink' : 'all'
  statusFilter.value = value === 'active' ? 'active' : 'all'
  dateFilter.value = 'all'
  roomQuery.value = ''
}
async function roomEnded() {
  endingRoom.value = null
  await load()
}
async function restart(room: HistoryRoom) {
  if (restartingCode.value) return
  restartingCode.value = room.code
  try {
    const snapshot = await nextRoom(room.code)
    uni.navigateTo({ url: `/pages/room/detail?code=${snapshot.room.code}` })
  } catch (e) {
    uni.showToast({ icon: 'none', title: (e as Error).message })
  } finally {
    restartingCode.value = ''
  }
}
const loading = ref(false)
const category = ref<Category>('all')
const dateFilter = ref<DateFilter>('all')
const customDate = ref('')
const roomQuery = ref('')
const { ensureLogin, isLoggedIn, state: authState } = useAuth()

const tabs: Array<{ kind: Category; label: string }> = [
  { kind: 'all', label: '全部' },
  { kind: 'drink', label: '喝酒记分' },
  { kind: 'mahjong', label: '麻将记账' },
]

const dateOptions: Array<{ value: DateFilter; label: string }> = [
  { value: 'all', label: '全部' },
  { value: 'today', label: '今天' },
  { value: '7d', label: '近7天' },
  { value: '30d', label: '近30天' },
]

const activeRoomCount = computed(
  () =>
    rooms.value.filter((room) => matchesRoomStatus(room.status, 'active'))
      .length,
)

const visibleRooms = computed(() => {
  const keyword = roomQuery.value.trim().toLowerCase()
  return rooms.value.filter((room) => {
    const categoryMatched =
      category.value === 'all' || room.kind === category.value
    const dateMatched = matchesDate(room.createdAt)
    const roomMatched =
      !keyword ||
      room.code.toLowerCase().includes(keyword) ||
      room.title.toLowerCase().includes(keyword)
    return (
      categoryMatched &&
      dateMatched &&
      roomMatched &&
      matchesRoomStatus(room.status, statusFilter.value)
    )
  })
})

function countOf(kind: Category): number {
  if (kind === 'all') return rooms.value.length
  return rooms.value.filter((room) => room.kind === kind).length
}

function drinkStatus(status: string): string {
  return status === 'closed' ? '已结束' : '进行中'
}

function mahjongStatus(status: string): string {
  const labels: Record<string, string> = {
    waiting: '等人中',
    playing: '进行中',
    settled: '已结算',
    ended: '已结束',
  }
  return labels[status] ?? status
}

function mapDrink(room: RoomSummary): HistoryRoom {
  const title = room.title || '麟州集酒局'
  const place = room.location.name || '未填写地点'
  return {
    code: room.code,
    kind: 'drink',
    kindLabel: '喝酒',
    title,
    status: room.status,
    statusLabel: drinkStatus(room.status),
    archived: room.status === 'closed',
    memberCount: room.memberCount,
    myRole: room.myRole,
    createdAt: room.createdAt,
    metaText: place,
  }
}

function mapMahjong(room: MahjongHistorySource): HistoryRoom {
  return {
    code: room.code,
    kind: 'mahjong',
    kindLabel: '麻将',
    title: `麻将记账 · ${room.capacity} 人局`,
    status: room.status,
    statusLabel: mahjongStatus(room.status),
    archived: room.status === 'ended',
    memberCount: room.memberCount,
    myRole: room.myRole,
    createdAt: room.createdAt,
    metaText: `我的分数 ${room.myScore} / 起始 ${room.startScore}`,
  }
}

async function load() {
  if (!isLoggedIn.value || loading.value) return
  loading.value = true
  const [drinkResult, mahjongResult] = await Promise.allSettled([
    listAllMyRooms(),
    listMyMahjongRooms(0, 100),
  ])

  // 单个模块暂时不可用时仍展示另一类历史
  const nextRooms: HistoryRoom[] = []
  if (drinkResult.status === 'fulfilled') {
    nextRooms.push(...drinkResult.value.map(mapDrink))
  }
  if (mahjongResult.status === 'fulfilled') {
    nextRooms.push(
      ...mahjongResult.value.rooms.map((room) =>
        mapMahjong(room as MahjongHistorySource),
      ),
    )
  }
  rooms.value = nextRooms.sort(
    (a, b) => toMillis(b.createdAt) - toMillis(a.createdAt),
  )

  if (
    drinkResult.status === 'rejected' &&
    mahjongResult.status === 'rejected'
  ) {
    const error = drinkResult.reason as Error
    uni.showToast({ icon: 'none', title: error.message || '房间历史加载失败' })
  }
  loading.value = false
}

function toMillis(value: number): number {
  return value < 1_000_000_000_000 ? value * 1000 : value
}

function formatDate(value: number): string {
  if (!value) return '日期未知'
  const date = new Date(toMillis(value))
  if (Number.isNaN(date.getTime())) return '日期未知'
  return `${date.getMonth() + 1}月${date.getDate()}日`
}

function matchesDate(value: number): boolean {
  if (dateFilter.value === 'all') return true
  const created = new Date(toMillis(value))
  if (Number.isNaN(created.getTime())) return false
  const now = new Date()
  if (dateFilter.value === 'custom')
    return dateKey(created) === customDate.value

  const days =
    dateFilter.value === 'today' ? 0 : dateFilter.value === '7d' ? 6 : 29
  const start = new Date(
    now.getFullYear(),
    now.getMonth(),
    now.getDate() - days,
  )
  const end = new Date(now.getFullYear(), now.getMonth(), now.getDate() + 1)
  return created >= start && created < end
}

function dateKey(date: Date): string {
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${date.getFullYear()}-${month}-${day}`
}

function onDatePick(event: { detail: { value: string } }) {
  customDate.value = event.detail.value
  dateFilter.value = 'custom'
}

function openRoom(room: HistoryRoom) {
  if (room.kind === 'drink') {
    uni.navigateTo({ url: `/pages/room/detail?code=${room.code}` })
    return
  }
  if (room.archived) {
    uni.showModal({
      title: `麻将房间 ${room.code}`,
      content: `${room.statusLabel}\n${room.memberCount} 人 · ${room.metaText}`,
      showCancel: false,
      confirmText: '知道了',
    })
    return
  }
  uni.navigateTo({ url: `/pages/mahjong/index?room=${room.code}` })
}

async function profileSaved() {
  editingProfile.value = false
  await load()
}

onShow(async () => {
  uni.hideTabBar({ animation: false })
  if (isLoggedIn.value) {
    try {
      await ensureLogin()
      await load()
    } catch (e) {
      uni.showToast({ icon: 'none', title: (e as Error).message })
    }
  }
})
</script>
<style scoped>
.summary-item {
  cursor: pointer;
  padding: 12rpx 0;
  border-radius: 20rpx;
}
.summary-item.selected {
  background: var(--ui-primary-soft);
}
.status-options {
  display: flex;
  gap: 12rpx;
  margin-bottom: 20rpx;
}
.status-option {
  flex: 1;
  text-align: center;
  padding: 14rpx 8rpx;
  font-size: 24rpx;
  color: var(--ui-secondary);
  background: var(--ui-inset);
  border-radius: 16rpx;
}
.status-option.active {
  color: var(--ui-primary);
  background: var(--ui-primary-soft);
  font-weight: 600;
}
.room-controls {
  margin-top: 22rpx;
}

.profile {
  display: flex;
  align-items: center;
  gap: 24rpx;
  margin: 20rpx 0 40rpx;
}
.profile-copy {
  min-width: 0;
  flex: 1;
}
.eyebrow {
  display: block;
  color: var(--ui-secondary);
  font-size: 23rpx;
}
.profile-name {
  display: block;
  margin-top: 8rpx;
  color: var(--ui-text);
  font-size: 42rpx;
  font-weight: 650;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.profile-sub {
  display: block;
  margin-top: 10rpx;
  color: var(--ui-secondary);
  font-size: 24rpx;
}
.summary {
  display: flex;
  padding: 30rpx 16rpx;
}
.summary-item {
  flex: 1;
  text-align: center;
  border-right: 1px solid var(--ui-border);
}
.summary-item:last-child {
  border: 0;
}
.summary-item text:first-child {
  display: block;
  color: var(--ui-primary);
  font-size: 46rpx;
  font-weight: 650;
  font-variant-numeric: tabular-nums;
}
.summary-item text:last-child {
  display: block;
  margin-top: 10rpx;
  color: var(--ui-secondary);
  font-size: 23rpx;
}
.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: 32rpx 0 14rpx;
}
.section-title {
  font-size: 34rpx;
  font-weight: 650;
}
.categories {
  display: flex;
  gap: 8rpx;
  padding: 8rpx;
  margin-bottom: 24rpx;
  border-radius: 24rpx;
  background: linear-gradient(145deg, rgba(255, 255, 255, 0.76), rgba(222, 234, 226, 0.72));
  border: 1px solid var(--ui-glass-edge);
  box-shadow: inset 0 2rpx 0 #fff;
}
.category {
  display: flex;
  flex: 1;
  align-items: center;
  justify-content: center;
  gap: 10rpx;
  padding: 18rpx 4rpx;
  border-radius: 18rpx;
  color: var(--ui-secondary);
  font-size: 24rpx;
  white-space: nowrap;
}
.category.active {
  color: var(--ui-primary);
  background: var(--ui-glass-fill);
  font-weight: 600;
  box-shadow: 0 3rpx 10rpx rgba(25, 58, 42, 0.04);
}
.category-count {
  font-size: 21rpx;
  opacity: 0.75;
}
.filters {
  margin-bottom: 24rpx;
}
.date-options {
  display: flex;
  flex-wrap: wrap;
  gap: 12rpx;
  margin-top: 20rpx;
}
.date-option {
  padding: 10rpx 16rpx;
  color: var(--ui-secondary);
  font-size: 22rpx;
  border-radius: 13rpx;
  background: var(--ui-inset);
}
.date-option.active {
  color: var(--ui-primary);
  background: var(--ui-primary-soft);
  font-weight: 600;
}
.result-count {
  display: block;
  margin: 28rpx 4rpx 20rpx;
  color: var(--ui-muted);
  font-size: 23rpx;
}
.room-entry {
  margin-bottom: 20rpx;
}
.entry-top {
  display: flex;
  align-items: center;
  gap: 10rpx;
}
.entry-date {
  margin-left: auto;
  color: var(--ui-muted);
  font-size: 23rpx;
}
.room-title {
  display: block;
  margin-top: 26rpx;
  font-size: 32rpx;
  font-weight: 600;
}
.entry-meta {
  display: block;
  margin-top: 12rpx;
  color: var(--ui-secondary);
  font-size: 24rpx;
  line-height: 1.6;
}
.entry-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16rpx;
  margin-top: 28rpx;
  padding-top: 24rpx;
  border-top: 1px solid var(--ui-border);
}
.room-code {
  color: var(--ui-secondary);
  font-family: 'SFMono-Regular', Consolas, monospace;
  font-size: 25rpx;
  letter-spacing: 3rpx;
}
.entry-action {
  display: flex;
  align-items: center;
  gap: 12rpx;
  color: var(--ui-primary);
  font-size: 24rpx;
  font-weight: 600;
}
.arrow {
  font-size: 36rpx;
  line-height: 1;
}
</style>
