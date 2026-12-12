<template>
  <view class="page">
    <view class="paper">
      <view class="masthead">
        <text class="kicker">麟州集 · 酒局簿</text>
        <view class="headline-row">
          <text class="headline">人到，局就开</text>
          <view class="seal">
            <text>酒</text>
          </view>
        </view>
        <text class="lead">一桌人，一本账。凭房号入席，今晚喝了多少都算得明白。</text>
      </view>

      <view class="rule">
        <view class="rule-line" />
        <text>凭房号入席</text>
        <view class="rule-line" />
      </view>

      <view class="entry-slip">
        <view class="slip-head">
          <text>房间号</text>
          <text class="slip-note">六位字符</text>
        </view>
        <input
          v-model="code"
          class="code-input"
          maxlength="6"
          placeholder="例如 ABC234"
          @input="onInput"
        />

        <button class="primary-btn" :disabled="!codeValid || joining" @click="joinByCode">
          {{ joining ? '正在入席…' : '凭房号入席' }}
        </button>

        <!-- #ifdef MP-WEIXIN -->
        <button class="scan-btn" @click="scanCode">
          <text class="scan-icon">⌗</text>
          <text>扫桌上的二维码</text>
        </button>
        <!-- #endif -->
      </view>

      <view class="host-row">
        <view class="host-copy">
          <text class="host-title">今天你做东？</text>
          <text class="host-sub">开一桌，把房号发给朋友</text>
        </view>
        <button class="create-btn" :disabled="creating" @click="onCreateRoom">
          {{ creating ? '正在开席…' : '摆一桌' }}
        </button>
      </view>

      <text class="footnote">二维码和房号都能进同一桌 · 只有房主和管理员能改分</text>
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
const creating = ref(false)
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
      uni.showToast({ icon: 'none', title: '无法识别该房间码' })
    }
  } catch {
    // 用户取消扫码，不提示错误
  }
}

async function onCreateRoom() {
  if (creating.value) return
  await ensureLogin()
  creating.value = true
  try {
    const snap = await createRoom()
    gotoDetail(snap.room.code)
  } catch (e) {
    uni.showToast({ icon: 'none', title: (e as Error).message })
  } finally {
    creating.value = false
  }
}

function gotoDetail(roomCode: string) {
  uni.redirectTo({ url: `/pages/room/detail?code=${roomCode}` })
}
</script>

<style scoped>
.page {
  min-height: 100vh;
  padding: 28rpx 24rpx 48rpx;
  background-color: #ece5d8;
  background-image:
    linear-gradient(rgba(255, 253, 248, 0.74), rgba(255, 253, 248, 0.74)),
    repeating-linear-gradient(0deg, transparent 0, transparent 11rpx, rgba(23, 61, 49, 0.045) 12rpx);
}

.paper {
  position: relative;
  padding: 48rpx 34rpx 34rpx;
  overflow: hidden;
  color: #173d31;
  background: #fffdf8;
  border: 2rpx solid #d6cab4;
  box-shadow: 0 24rpx 56rpx rgba(23, 61, 49, 0.12);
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

.masthead {
  position: relative;
}

.kicker {
  display: block;
  color: #8a8172;
  font-size: 21rpx;
  letter-spacing: 6rpx;
}

.headline-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 14rpx;
}

.headline {
  display: block;
  color: #173d31;
  font-family: "Songti SC", "STSong", serif;
  font-size: 58rpx;
  font-weight: 700;
  letter-spacing: 3rpx;
}

.seal {
  display: flex;
  width: 76rpx;
  height: 76rpx;
  align-items: center;
  justify-content: center;
  color: #a3312c;
  font-family: "Songti SC", "STSong", serif;
  font-size: 38rpx;
  font-weight: 700;
  border: 4rpx double #a3312c;
  transform: rotate(7deg);
}

.lead {
  display: block;
  max-width: 570rpx;
  margin-top: 22rpx;
  color: #68736c;
  font-size: 25rpx;
  line-height: 1.75;
}

.rule {
  display: flex;
  align-items: center;
  gap: 18rpx;
  margin: 34rpx 0 24rpx;
  color: #9c9385;
  font-size: 20rpx;
  letter-spacing: 4rpx;
}

.rule-line {
  height: 2rpx;
  flex: 1;
  background: #ded5c5;
}

.entry-slip {
  padding: 28rpx;
  background: #f7f2e8;
  border: 2rpx solid #cbbfa9;
}

.slip-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  color: #173d31;
  font-size: 24rpx;
  font-weight: 700;
}

.slip-note {
  color: #918879;
  font-size: 20rpx;
  font-weight: 400;
  letter-spacing: 2rpx;
}

.code-input {
  height: 112rpx;
  margin-top: 14rpx;
  padding: 0 22rpx;
  color: #a3312c;
  font-family: "Courier New", monospace;
  font-size: 48rpx;
  font-weight: 700;
  letter-spacing: 10rpx;
  background: #fffdf8;
  border: 2rpx solid #173d31;
  border-radius: 0;
}

.primary-btn,
.scan-btn,
.create-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 0;
}

.primary-btn::after,
.scan-btn::after,
.create-btn::after {
  border: 0;
}

.primary-btn {
  width: 100%;
  height: 92rpx;
  margin-top: 18rpx;
  color: #fffdf8;
  font-size: 30rpx;
  font-weight: 700;
  letter-spacing: 3rpx;
  background: #173d31;
}

.primary-btn[disabled],
.create-btn[disabled] {
  opacity: 0.42;
}

.scan-btn {
  width: 100%;
  height: 86rpx;
  gap: 12rpx;
  margin-top: 14rpx;
  color: #173d31;
  font-size: 27rpx;
  font-weight: 600;
  background: transparent;
  border: 2rpx solid #8f8370;
}

.scan-icon {
  color: #a3312c;
  font-size: 34rpx;
}

.host-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24rpx;
  margin-top: 34rpx;
  padding-top: 28rpx;
  border-top: 2rpx dashed #d6cab4;
}

.host-copy {
  min-width: 0;
}

.host-title {
  display: block;
  color: #173d31;
  font-family: "Songti SC", "STSong", serif;
  font-size: 32rpx;
  font-weight: 700;
}

.host-sub {
  display: block;
  margin-top: 7rpx;
  color: #7e776b;
  font-size: 21rpx;
}

.create-btn {
  flex: 0 0 172rpx;
  height: 72rpx;
  color: #8c2b27;
  font-size: 26rpx;
  font-weight: 700;
  background: transparent;
  border: 2rpx solid #a3312c;
}

.footnote {
  display: block;
  margin-top: 34rpx;
  color: #968d7f;
  font-size: 20rpx;
  line-height: 1.6;
  text-align: center;
  letter-spacing: 1rpx;
}
</style>
