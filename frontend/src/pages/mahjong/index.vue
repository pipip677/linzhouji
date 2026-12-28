<template>
  <view class="home">
    <view class="hero">
      <view class="hero-title">🀄 麻将记账</view>
    </view>

    <!-- 上次房间 -->
    <view v-if="activeRoomId" class="mj-card resume-card">
      <text class="resume-code">房间 {{ activeRoomId }}</text>
      <view class="resume-btn" @click="goResume">回这桌</view>
    </view>

    <!-- 昵称/头像 -->
    <view class="mj-card panel">
      <text class="panel-label">你的昵称</text>
      <!-- #ifdef MP-WEIXIN -->
      <view class="nick-row">
        <button class="avatar-btn" open-type="chooseAvatar" :disabled="avatarUploading" :loading="avatarUploading" @chooseavatar="onChooseAvatar">
          <image v-if="avatar" class="avatar-img" :src="avatar" mode="aspectFill" />
          <view v-else class="avatar-img avatar-ph">选</view>
        </button>
        <input class="nick-input" v-model="nickname" type="nickname" maxlength="8" placeholder-class="ph" />
      </view>
      <!-- #endif -->
      <!-- #ifndef MP-WEIXIN -->
      <view class="nick-row">
        <input
          class="nick-input"
          v-model="nickname"
          maxlength="8"
          placeholder="输入昵称"
          placeholder-class="ph"
        />
        <view class="dice" @click="rollNick">🎲</view>
      </view>
      <!-- #endif -->
    </view>

    <!-- 创建房间 -->
    <view class="mj-card panel">
      <text class="panel-label">开一桌麻将</text>
      <view class="row-between">
        <text class="row-text">人数</text>
        <view class="stepper">
          <view class="step-btn" @click="dec">−</view>
          <text class="step-val">{{ capacity }}</text>
          <view class="step-btn" @click="inc">＋</view>
        </view>
      </view>
      <view class="row-between">
        <text class="row-text">起始分数</text>
        <view class="price-box">
          <input class="price-input" v-model="startScoreText" type="number" />
        </view>
      </view>
      <view class="mj-btn mj-btn-gold" @click="create" :class="{ dim: creating }">
        {{ creating ? '正在开桌…' : '开桌' }}
      </view>
    </view>

    <!-- 加入房间 -->
    <view class="mj-card panel">
      <text class="panel-label">加入朋友的牌局</text>
      <view class="join-row">
        <input
          class="join-input"
          v-model="joinCode"
          maxlength="4"
          placeholder="输入 4 位房间号"
          placeholder-class="ph"
        />
        <view class="mj-btn join-btn" @click="join" :class="{ dim: joining }">
          {{ joining ? '加入中…' : '加入' }}
        </view>
      </view>
    </view>
  </view>
</template>

<script lang="ts">
import {
  createRoom,
  joinRoom,
  getRoom,
  getActiveRoomId,
  setActiveRoomId,
  setAvatar,
} from '@/modules/mahjong/api'
import { store, ensureMe } from '@/modules/mahjong/store'
import { randomNickname } from '@/modules/mahjong/utils/names'
import { normalizeCode } from '@/modules/mahjong/utils/code'

export default {
  data() {
    return {
      nickname: '',
      avatar: '',
      avatarUploading: false,
      capacity: 4,
      startScoreText: '100',
      joinCode: '',
      creating: false,
      joining: false,
      activeRoomId: '',
    }
  },
  async onLoad(options: Record<string, string> | undefined) {
    // 先确保 JWT 身份就绪（替代旧本地 uid）。
    const me = await ensureMe()
    this.nickname = me.nickname
    this.avatar = me.avatar || ''
    // 分享链接进入：?room=ABCD
    if (options && options.room) {
      this.joinCode = normalizeCode(options.room)
      this.join()
    }
    this.refreshActive()
  },
  onShow() {
    this.refreshActive()
  },
  methods: {
    refreshActive() {
      const id = getActiveRoomId()
      this.activeRoomId = ''
      if (id) {
        getRoom(id)
          .then((room) => {
            if (room && room.status !== 'ended') this.activeRoomId = id
            else setActiveRoomId('')
          })
          .catch(() => setActiveRoomId(''))
      }
    },
    rollNick() {
      this.nickname = randomNickname()
    },
    // 只把服务器保存成功后的永久地址放入模块状态。
    async onChooseAvatar(e: { detail?: { avatarUrl?: string } }) {
      const url = e && e.detail && e.detail.avatarUrl
      if (!url || this.avatarUploading) return
      this.avatarUploading = true
      try {
        const me = await setAvatar(url)
        this.avatar = me.avatar || ''
        store.me = me
      } catch (e) {
        uni.showToast({ title: (e as Error).message || '头像保存失败', icon: 'none' })
      } finally {
        this.avatarUploading = false
      }
    },
    inc() {
      this.capacity = Math.min(6, this.capacity + 1)
    },
    dec() {
      this.capacity = Math.max(2, this.capacity - 1)
    },
    async create() {
      if (this.creating || this.avatarUploading) return
      const score = parseInt(this.startScoreText, 10)
      if (!Number.isInteger(score) || score <= 0 || score > 100000) {
        return uni.showToast({ title: '起始分数需为 1~100000 的整数', icon: 'none' })
      }
      this.creating = true
      try {
        const { room } = await createRoom({
          nickname: this.nickname,
          capacity: this.capacity,
          startScore: score,
        })
        store.room = room
        uni.reLaunch({ url: '/pages/mahjong/room' })
      } catch (e) {
        uni.showToast({ title: (e as Error).message || '没开成，再试一次', icon: 'none' })
      } finally {
        this.creating = false
      }
    },
    async join() {
      const code = normalizeCode(this.joinCode)
      if (code.length !== 4) return uni.showToast({ title: '请输入 4 位房间号', icon: 'none' })
      if (this.joining || this.avatarUploading) return
      this.joining = true
      try {
        const { room } = await joinRoom({ roomId: code, nickname: this.nickname })
        store.room = room
        uni.showToast({ title: `已加入房间 ${room.roomId}`, icon: 'success' })
        setTimeout(() => uni.reLaunch({ url: '/pages/mahjong/room' }), 400)
      } catch (e) {
        uni.showToast({ title: (e as Error).message || '加入失败', icon: 'none' })
      } finally {
        this.joining = false
      }
    },
    goResume() {
      store.room = null
      setTimeout(() => {
        const id = getActiveRoomId()
        getRoom(id).then((room) => {
          store.room = room
          uni.reLaunch({ url: '/pages/mahjong/room' })
        })
      }, 50)
    },
  },
}
</script>

<style scoped>
.home {
  padding: 40rpx 32rpx 80rpx;
}

.hero {
  text-align: center;
  padding: 30rpx 0 40rpx;
}

.hero-title {
  font-size: 60rpx;
  font-weight: 900;
  color: #1f7a49;
  letter-spacing: 4rpx;
}

/* 回房卡片 */
.resume-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 24rpx 28rpx;
  margin-bottom: 24rpx;
}

.resume-code {
  font-size: 28rpx;
  font-weight: 700;
  color: #1f2d26;
}

.resume-btn {
  background: #2f9e63;
  color: #fff;
  border-radius: 14rpx;
  padding: 14rpx 34rpx;
  font-size: 26rpx;
  font-weight: 600;
}

.panel {
  padding: 30rpx 28rpx;
  margin-bottom: 24rpx;
}

.panel-label {
  font-size: 26rpx;
  color: #6b7a72;
  display: block;
  margin-bottom: 18rpx;
}

.nick-row {
  display: flex;
  align-items: center;
  gap: 16rpx;
}

.nick-input {
  flex: 1;
  height: 84rpx;
  background: #f4f7f5;
  border-radius: 18rpx;
  padding: 0 24rpx;
  font-size: 32rpx;
  font-weight: 600;
}

.dice {
  width: 84rpx;
  height: 84rpx;
  background: #f4f7f5;
  border-radius: 18rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 40rpx;
}

.row-between {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 26rpx;
}

.row-text {
  font-size: 30rpx;
  color: #33453b;
}

.stepper {
  display: flex;
  align-items: center;
  gap: 22rpx;
}

.step-btn {
  width: 64rpx;
  height: 64rpx;
  border-radius: 16rpx;
  background: #eef3f0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 40rpx;
  color: #1f7a49;
  font-weight: 700;
}

.step-val {
  font-size: 40rpx;
  font-weight: 800;
  min-width: 48rpx;
  text-align: center;
}

.price-box {
  display: flex;
  align-items: center;
  background: #f4f7f5;
  border-radius: 16rpx;
  padding: 0 20rpx;
}

.price-sym {
  font-size: 30rpx;
  color: #7a8a80;
  margin-right: 8rpx;
}

.price-input {
  width: 130rpx;
  height: 72rpx;
  font-size: 32rpx;
  font-weight: 700;
  text-align: right;
}

.join-row {
  display: flex;
  align-items: center;
  gap: 16rpx;
}

.join-input {
  flex: 1;
  height: 84rpx;
  background: #f4f7f5;
  border-radius: 18rpx;
  padding: 0 24rpx;
  font-size: 36rpx;
  font-weight: 800;
  letter-spacing: 8rpx;
  text-transform: uppercase;
}

.join-btn {
  height: 84rpx;
  padding: 0 40rpx;
  font-size: 30rpx;
  min-width: 150rpx;
}

.dim {
  opacity: 0.6;
}

.ph {
  color: #b6c0ba;
  font-weight: 400;
}

/* 微信小程序头像选择 */
.avatar-btn {
  width: 96rpx;
  height: 96rpx;
  padding: 0;
  margin: 0;
  border: none;
  border-radius: 50%;
  background: #f4f7f5;
  line-height: 1;
  overflow: hidden;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
}

.avatar-btn::after {
  border: none;
}

.avatar-img {
  width: 96rpx;
  height: 96rpx;
  border-radius: 50%;
}

.avatar-ph {
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 28rpx;
  color: #9aa7a0;
}
</style>
