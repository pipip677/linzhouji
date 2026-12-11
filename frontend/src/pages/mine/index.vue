<template>
  <view class="page">
    <view class="header lz-card">
      <text class="nickname">{{ user?.nickname ?? '未登录' }}</text>
      <button v-if="!user" class="lz-btn login-btn" @click="login">登录麟州集</button>
    </view>

    <view class="lz-card">
      <view class="card-title">我参与过的酒局</view>
      <view v-if="loading" class="hint">加载中…</view>
      <view v-else-if="!rooms.length" class="hint">还没有酒局记录</view>
      <view
        v-for="r in rooms"
        :key="r.code"
        class="room-row"
        @click="open(r.code)"
      >
        <view class="room-info">
          <text class="room-name">{{ r.title || '麟州集聚会' }}</text>
          <text class="room-meta">
            <text :class="r.status === 'closed' ? 'tag-end' : 'tag-live'">
              {{ r.status === 'closed' ? '已结束' : '进行中' }}
            </text>
            · {{ r.memberCount }} 人
            <text v-if="r.location.name"> · {{ r.location.name }}</text>
          </text>
        </view>
        <text class="room-code">{{ r.code }}</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { listMyRooms } from '@/modules/room/api'
import { useAuth } from '@/store/auth'
import type { RoomSummary } from '@/types/api'

const rooms = ref<RoomSummary[]>([])
const loading = ref(false)
const { state, ensureLogin, isLoggedIn } = useAuth()
const user = computed(() => state.user)

async function load() {
  if (!isLoggedIn.value) return
  loading.value = true
  try {
    const res = await listMyRooms()
    rooms.value = res.rooms
  } catch (e) {
    uni.showToast({ icon: 'none', title: (e as Error).message })
  } finally {
    loading.value = false
  }
}

async function login() {
  await ensureLogin()
  await load()
}

function open(roomCode: string) {
  uni.navigateTo({ url: `/pages/room/detail?code=${roomCode}` })
}

onShow(() => {
  void load()
})
</script>

<style scoped>
.page {
  padding: 24rpx;
}
.lz-card {
  margin-bottom: 24rpx;
}
.nickname {
  font-size: 38rpx;
  font-weight: 800;
  color: var(--lz-text);
}
.login-btn {
  margin-top: 24rpx;
  width: 100%;
}
.card-title {
  font-size: 30rpx;
  font-weight: 700;
  margin-bottom: 16rpx;
  color: var(--lz-text);
}
.room-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 24rpx 0;
  border-bottom: 2rpx solid var(--lz-border);
}
.room-name {
  display: block;
  font-size: 30rpx;
  color: var(--lz-text);
  font-weight: 600;
}
.room-meta {
  display: block;
  margin-top: 10rpx;
  font-size: 24rpx;
  color: var(--lz-text-sub);
}
.tag-live {
  color: var(--lz-primary);
  font-weight: 700;
}
.tag-end {
  color: var(--lz-text-muted);
}
.room-code {
  color: var(--lz-primary);
  letter-spacing: 4rpx;
  font-weight: 600;
}
.hint {
  color: var(--lz-text-muted);
  font-size: 26rpx;
}
</style>
