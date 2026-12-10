<template>
  <view class="page">
    <view class="card">
      <text class="title">进入酒局</text>

      <view class="field">
        <text class="label">房间号</text>
        <input
          v-model="code"
          class="input"
          maxlength="6"
          placeholder="输入 6 位房间号"
          @input="onInput"
        />
      </view>

      <button class="btn primary" :disabled="!codeValid || joining" @click="joinByCode">
        {{ joining ? '进入中…' : '进入房间' }}
      </button>

      <!-- #ifdef MP-WEIXIN -->
      <button class="btn ghost" @click="scanCode">扫码进房</button>
      <!-- #endif -->
    </view>

    <view class="card">
      <button class="btn primary" @click="onCreateRoom">创建新酒局</button>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { createRoom, joinRoom } from '@/modules/room/api'
import { useAuth } from '@/store/auth'
import { parseScanScene } from '@/modules/room/scene'

const code = ref('')
const joining = ref(false)
const { ensureLogin } = useAuth()

const codeValid = computed(() => code.value.length === 6)

// 手输统一大写（房号字符集无小写易混字符）。
function onInput() {
  code.value = code.value.toUpperCase().replace(/[^A-Z2-9]/g, '').slice(0, 6)
}

// 小程序冷启动扫码进入时，scene 在 onLoad query 里。
onLoad((query?: Record<string, string>) => {
  if (query?.scene) {
    const parsed = parseScanScene(decodeURIComponent(query.scene))
    if (parsed) code.value = parsed
  } else if (query?.room) {
    code.value = String(query.room).toUpperCase()
  }
})

async function joinByCode() {
  if (!codeValid.value) return
  await ensureLogin()
  joining.value = true
  try {
    const snap = await joinRoom(code.value)
    gotoDetail(snap.room.code)
  } catch (e) {
    uni.showToast({ icon: 'none', title: (e as Error).message })
  } finally {
    joining.value = false
  }
}

async function scanCode() {
  try {
    const res = await uni.scanCode({ onlyFromCamera: false })
    const parsed = parseScanScene(res.result)
    if (parsed) {
      code.value = parsed
      await joinByCode()
    } else {
      uni.showToast({ icon: 'none', title: '无法识别的小程序码' })
    }
  } catch {
    // 用户取消扫码，不提示错误
  }
}

async function onCreateRoom() {
  await ensureLogin()
  try {
    const snap = await createRoom()
    gotoDetail(snap.room.code)
  } catch (e) {
    uni.showToast({ icon: 'none', title: (e as Error).message })
  }
}

function gotoDetail(roomCode: string) {
  uni.redirectTo({ url: `/pages/room/detail?code=${roomCode}` })
}
</script>

<style scoped>
.page {
  padding: 32rpx;
}
.card {
  background: #fff;
  border-radius: 20rpx;
  padding: 36rpx 28rpx;
  margin-bottom: 24rpx;
}
.title {
  display: block;
  font-size: 36rpx;
  font-weight: 700;
  margin-bottom: 28rpx;
}
.field {
  margin-bottom: 28rpx;
}
.label {
  display: block;
  font-size: 26rpx;
  color: #7a6657;
  margin-bottom: 12rpx;
}
.input {
  border: 2rpx solid #e4d9cc;
  border-radius: 14rpx;
  padding: 22rpx 20rpx;
  font-size: 36rpx;
  letter-spacing: 8rpx;
}
.btn {
  margin-top: 16rpx;
  border-radius: 14rpx;
  font-size: 30rpx;
}
.primary {
  background: #8b2e1f;
  color: #fff;
}
.ghost {
  background: #f3ece2;
  color: #8b2e1f;
}
</style>
