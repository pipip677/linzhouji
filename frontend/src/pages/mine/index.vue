<template>
  <view class="page">
    <view class="paper">
      <view class="header">
        <text class="kicker">麟州集 · 房间簿</text>
        <text class="title">我的房间</text>
        <text class="lead">喝过的酒、打过的牌，按类型留在这里。</text>
      </view>

      <view v-if="!isLoggedIn" class="login-panel">
        <text class="login-title">登录后查看房间历史</text>
        <text class="login-sub">每个房间的人数、状态和你的记录都会保留</text>
        <button class="login-btn" @click="login">登录麟州集</button>
      </view>

      <template v-else>
        <view class="category-bar">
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

        <view class="filter-panel">
          <view class="filter-row">
            <text class="filter-label">时间</text>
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
                <view class="date-option custom-date" :class="{ active: dateFilter === 'custom' }">
                  {{ dateFilter === 'custom' && customDate ? customDate : '指定日期' }}
                </view>
              </picker>
            </view>
          </view>
          <view class="room-filter-row">
            <text class="filter-label">房间</text>
            <input
              v-model="roomQuery"
              class="room-filter"
              placeholder="搜索房号或房间名"
              confirm-type="search"
            />
            <text v-if="roomQuery" class="clear-filter" @click="roomQuery = ''">清除</text>
          </view>
        </view>

        <view v-if="loading" class="empty-state">
          <text class="empty-title">正在翻房间簿…</text>
        </view>
        <view v-else-if="!visibleRooms.length" class="empty-state">
          <text class="empty-title">{{ category === 'all' ? '还没有房间记录' : '这个分类还没有房间' }}</text>
          <text class="empty-sub">从首页开一桌，记录会自动归档到这里</text>
        </view>

        <view v-else class="history-list">
          <text class="result-count">找到 {{ visibleRooms.length }} 个房间</text>
          <view
            v-for="item in visibleRooms"
            :key="`${item.kind}-${item.code}`"
            class="room-entry"
            :class="{ archived: item.archived }"
            @click="openRoom(item)"
          >
            <view class="entry-top">
              <text class="kind-tag" :class="item.kind">{{ item.kindLabel }}</text>
              <text class="status-tag" :class="{ closed: item.archived }">{{ item.statusLabel }}</text>
              <text class="entry-date">{{ formatDate(item.createdAt) }}</text>
            </view>

            <text class="room-title">{{ item.title }}</text>
            <view class="entry-meta">
              <text>{{ item.memberCount }} 人</text>
              <text class="meta-divider">·</text>
              <text>{{ item.metaText }}</text>
            </view>

            <view class="entry-foot">
              <text class="room-code">{{ item.code }}</text>
              <text class="entry-action">{{ item.archived ? '查看记录' : '进入房间 →' }}</text>
            </view>
          </view>
        </view>
      </template>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { listMyRooms } from '@/modules/room/api'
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
const loading = ref(false)
const category = ref<Category>('all')
const dateFilter = ref<DateFilter>('all')
const customDate = ref('')
const roomQuery = ref('')
const { ensureLogin, isLoggedIn } = useAuth()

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

const visibleRooms = computed(() => {
  const keyword = roomQuery.value.trim().toLowerCase()
  return rooms.value.filter((room) => {
    const categoryMatched = category.value === 'all' || room.kind === category.value
    const dateMatched = matchesDate(room.createdAt)
    const roomMatched = !keyword ||
      room.code.toLowerCase().includes(keyword) ||
      room.title.toLowerCase().includes(keyword)
    return categoryMatched && dateMatched && roomMatched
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
    listMyRooms('', 0, 100),
    listMyMahjongRooms(0, 100),
  ])

  // 单个模块暂时不可用时仍展示另一类历史
  const nextRooms: HistoryRoom[] = []
  if (drinkResult.status === 'fulfilled') {
    nextRooms.push(...drinkResult.value.rooms.map(mapDrink))
  }
  if (mahjongResult.status === 'fulfilled') {
    nextRooms.push(...mahjongResult.value.rooms.map((room) =>
      mapMahjong(room as MahjongHistorySource),
    ))
  }
  rooms.value = nextRooms.sort((a, b) => toMillis(b.createdAt) - toMillis(a.createdAt))

  if (drinkResult.status === 'rejected' && mahjongResult.status === 'rejected') {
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
  if (dateFilter.value === 'custom') return dateKey(created) === customDate.value

  const days = dateFilter.value === 'today' ? 0 : dateFilter.value === '7d' ? 6 : 29
  const start = new Date(now.getFullYear(), now.getMonth(), now.getDate() - days)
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

async function login() {
  await ensureLogin()
  await load()
}

onShow(() => {
  void load()
})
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

.paper {
  position: relative;
  padding: 42rpx 30rpx 32rpx;
  overflow: hidden;
  background: #fffdf8;
  border: 2rpx solid #d6cab4;
  box-shadow: 0 22rpx 52rpx rgba(23, 61, 49, 0.1);
}

.paper::before {
  position: absolute;
  top: 0;
  right: 0;
  left: 0;
  height: 8rpx;
  content: "";
  background: #173d31;
}

.kicker {
  display: block;
  color: #8a8172;
  font-size: 21rpx;
  letter-spacing: 6rpx;
}

.title {
  display: block;
  margin-top: 10rpx;
  color: #173d31;
  font-family: "Songti SC", "STSong", serif;
  font-size: 52rpx;
  font-weight: 700;
  letter-spacing: 3rpx;
}

.lead {
  display: block;
  margin-top: 14rpx;
  color: #758078;
  font-size: 24rpx;
}

.category-bar {
  display: flex;
  gap: 10rpx;
  margin-top: 32rpx;
  padding-bottom: 20rpx;
  border-bottom: 2rpx solid #e2d9ca;
}

.category {
  display: flex;
  flex: 1;
  align-items: center;
  justify-content: center;
  gap: 8rpx;
  padding: 16rpx 8rpx;
  color: #7e776b;
  font-size: 23rpx;
  border: 2rpx solid transparent;
}

.category.active {
  color: #fffdf8;
  font-weight: 700;
  background: #173d31;
}

.category-count {
  font-family: "Courier New", monospace;
  font-size: 19rpx;
  opacity: 0.72;
}

.filter-panel {
  padding: 22rpx 0 20rpx;
  border-bottom: 2rpx dashed #d9cfbe;
}

.filter-row,
.room-filter-row {
  display: flex;
  align-items: flex-start;
  gap: 14rpx;
}

.room-filter-row {
  align-items: center;
  margin-top: 16rpx;
}

.filter-label {
  width: 54rpx;
  flex: 0 0 54rpx;
  padding-top: 9rpx;
  color: #8a8172;
  font-size: 21rpx;
}

.date-options {
  display: flex;
  flex: 1;
  flex-wrap: wrap;
  gap: 8rpx;
}

.date-option {
  padding: 8rpx 14rpx;
  color: #726c62;
  font-size: 21rpx;
  border: 2rpx solid #d8cdb8;
}

.date-option.active {
  color: #fffdf8;
  background: #173d31;
  border-color: #173d31;
}

.custom-date {
  min-width: 112rpx;
  text-align: center;
}

.room-filter {
  height: 62rpx;
  flex: 1;
  padding: 0 16rpx;
  color: #173d31;
  font-size: 23rpx;
  background: #f7f2e8;
  border: 2rpx solid #d8cdb8;
}

.clear-filter {
  color: #a3312c;
  font-size: 21rpx;
}

.history-list {
  margin-top: 6rpx;
}

.result-count {
  display: block;
  padding: 18rpx 2rpx 4rpx;
  color: #9a9285;
  font-size: 20rpx;
  letter-spacing: 1rpx;
}

.room-entry {
  padding: 26rpx 2rpx 22rpx;
  border-bottom: 2rpx solid #e7dfd2;
}

.room-entry:last-child {
  border-bottom: 0;
}

.room-entry.archived {
  opacity: 0.7;
}

.entry-top {
  display: flex;
  align-items: center;
  gap: 12rpx;
}

.kind-tag,
.status-tag {
  padding: 4rpx 12rpx;
  font-size: 20rpx;
  border: 2rpx solid currentColor;
}

.kind-tag.drink {
  color: #1f6b4a;
}

.kind-tag.mahjong {
  color: #9b5d15;
}

.status-tag {
  color: #a3312c;
  border-color: #d9aaa2;
}

.status-tag.closed {
  color: #8c867b;
  border-color: #d7d0c3;
}

.entry-date {
  margin-left: auto;
  color: #9a9285;
  font-family: "Courier New", monospace;
  font-size: 20rpx;
}

.room-title {
  display: block;
  margin-top: 18rpx;
  color: #173d31;
  font-family: "Songti SC", "STSong", serif;
  font-size: 32rpx;
  font-weight: 700;
}

.entry-meta {
  display: flex;
  align-items: center;
  gap: 9rpx;
  margin-top: 9rpx;
  color: #7e776b;
  font-size: 22rpx;
}

.meta-divider {
  color: #b5ac9e;
}

.entry-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 20rpx;
}

.room-code {
  color: #a3312c;
  font-family: "Courier New", monospace;
  font-size: 27rpx;
  font-weight: 700;
  letter-spacing: 4rpx;
}

.entry-action {
  color: #1f6b4a;
  font-size: 22rpx;
  font-weight: 600;
}

.empty-state,
.login-panel {
  padding: 64rpx 20rpx 50rpx;
  text-align: center;
}

.empty-title,
.login-title {
  display: block;
  color: #173d31;
  font-family: "Songti SC", "STSong", serif;
  font-size: 30rpx;
  font-weight: 700;
}

.empty-sub,
.login-sub {
  display: block;
  margin-top: 12rpx;
  color: #918879;
  font-size: 22rpx;
  line-height: 1.6;
}

.login-btn {
  width: 100%;
  height: 88rpx;
  margin-top: 30rpx;
  color: #fffdf8;
  font-size: 28rpx;
  font-weight: 700;
  background: #173d31;
  border-radius: 0;
}

.login-btn::after {
  border: 0;
}
</style>
