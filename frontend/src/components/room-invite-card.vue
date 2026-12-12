<template>
  <view class="invite-card">
    <view class="side-rule" />

    <view class="invite-head">
      <view>
        <text class="eyebrow">今晚这一桌</text>
        <text class="title">扫码入席</text>
      </view>
      <view class="seal">
        <text>入席</text>
      </view>
    </view>

    <view class="invite-body">
      <view class="qr-stage">
        <image
          v-if="officialSrc"
          class="qr-image"
          :src="officialSrc"
          mode="aspectFit"
          @error="officialSrc = ''"
        />
        <canvas
          v-show="!officialSrc"
          :id="canvasId"
          :canvas-id="canvasId"
          class="qr-canvas"
          :style="{ width: `${canvasSize}px`, height: `${canvasSize}px` }"
        />
        <text class="qr-brand">麟州集</text>
      </view>

      <view class="invite-info">
        <text class="invite-title">{{ title }}</text>
        <text class="code-label">房间号</text>
        <text class="room-code">{{ roomCode }}</text>
        <text class="invite-hint">微信或手机相机扫码，直接进入房间</text>
        <button class="copy-btn" @click.stop="copyCode">复制房号</button>
      </view>
    </view>

    <view class="invite-foot">
      <text>人齐开席 · 酒账有数</text>
      <text class="serial">NO. {{ roomCode.slice(-4) }}</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed, getCurrentInstance, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { getRoomQrCode } from '@/modules/room/api'
import { buildRoomJoinUrl, createQrMatrix } from '@/modules/room/invite'

const props = withDefaults(
  defineProps<{
    roomCode: string
    title?: string
  }>(),
  { title: '麟州集聚会' },
)

const canvasId = `room-invite-qr-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 8)}`
const instance = getCurrentInstance()
const officialSrc = ref('')
const canvasSize = ref(220)
let disposed = false

const joinUrl = computed(() => buildRoomJoinUrl(props.roomCode))
const roomCode = computed(() => props.roomCode.toUpperCase())
const title = computed(() => props.title.trim() || '麟州集聚会')

// 普通二维码保证没有微信凭证时也能立即使用
function drawFallbackQr() {
  const matrix = createQrMatrix(joinUrl.value)
  const quietZone = 4
  const units = matrix.size + quietZone * 2
  const cellSize = canvasSize.value / units
  const ctx = uni.createCanvasContext(canvasId, instance?.proxy)

  ctx.setFillStyle('#fffdf8')
  ctx.fillRect(0, 0, canvasSize.value, canvasSize.value)
  ctx.setFillStyle('#173d31')
  for (let row = 0; row < matrix.size; row += 1) {
    for (let col = 0; col < matrix.size; col += 1) {
      if (!matrix.modules[row][col]) continue
      ctx.fillRect(
        (col + quietZone) * cellSize,
        (row + quietZone) * cellSize,
        Math.ceil(cellSize),
        Math.ceil(cellSize),
      )
    }
  }
  ctx.draw()
}

// 已配置微信凭证时优先换成官方小程序码
async function loadOfficialQr() {
  try {
    const data = await getRoomQrCode(props.roomCode)
    if (disposed) return
    officialSrc.value = `data:image/jpeg;base64,${uni.arrayBufferToBase64(data)}`
  } catch {
    // 未配置微信凭证或生成失败时继续使用普通二维码
  }
}

function copyCode() {
  uni.setClipboardData({
    data: roomCode.value,
    success: () => uni.showToast({ icon: 'none', title: '房号已复制' }),
  })
}

onMounted(async () => {
  canvasSize.value = Math.min(236, Math.max(176, Math.round(uni.upx2px(360))))
  await nextTick()
  drawFallbackQr()
  void loadOfficialQr()
})

watch(
  () => props.roomCode,
  async () => {
    officialSrc.value = ''
    await nextTick()
    drawFallbackQr()
    void loadOfficialQr()
  },
)

onUnmounted(() => {
  disposed = true
})
</script>

<style scoped>
.invite-card {
  position: relative;
  overflow: hidden;
  margin-bottom: 24rpx;
  padding: 34rpx 32rpx 24rpx 44rpx;
  color: #173d31;
  background: #fffdf8;
  border: 2rpx solid #d8cdb8;
  box-shadow: 0 18rpx 40rpx rgba(23, 61, 49, 0.08);
}

.side-rule {
  position: absolute;
  top: 0;
  bottom: 0;
  left: 18rpx;
  width: 5rpx;
  background: #9f2f2a;
}

.invite-head,
.invite-body,
.invite-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.invite-head {
  padding-bottom: 24rpx;
  border-bottom: 2rpx solid #e5dccb;
}

.eyebrow {
  display: block;
  color: #7b7468;
  font-size: 22rpx;
  letter-spacing: 5rpx;
}

.title {
  display: block;
  margin-top: 6rpx;
  font-family: "Songti SC", "STSong", serif;
  font-size: 44rpx;
  font-weight: 700;
  letter-spacing: 3rpx;
}

.seal {
  display: flex;
  width: 72rpx;
  height: 72rpx;
  align-items: center;
  justify-content: center;
  color: #9f2f2a;
  font-family: "Songti SC", "STSong", serif;
  font-size: 23rpx;
  font-weight: 700;
  letter-spacing: 2rpx;
  border: 3rpx solid #9f2f2a;
  transform: rotate(-5deg);
}

.invite-body {
  align-items: flex-start;
  gap: 28rpx;
  padding: 28rpx 0 26rpx;
}

.qr-stage {
  flex: 0 0 auto;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 12rpx 12rpx 8rpx;
  background: #fff;
  border: 2rpx solid #173d31;
}

.qr-canvas,
.qr-image {
  display: block;
}

.qr-brand {
  margin-top: 6rpx;
  color: #173d31;
  font-size: 19rpx;
  letter-spacing: 5rpx;
}

.invite-info {
  min-width: 0;
  flex: 1;
  padding-top: 4rpx;
}

.invite-title {
  display: block;
  overflow: hidden;
  color: #173d31;
  font-size: 28rpx;
  font-weight: 700;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.code-label {
  display: block;
  margin-top: 24rpx;
  color: #8b8478;
  font-size: 21rpx;
  letter-spacing: 4rpx;
}

.room-code {
  display: block;
  margin-top: 2rpx;
  color: #9f2f2a;
  font-family: "Courier New", monospace;
  font-size: 42rpx;
  font-weight: 700;
  letter-spacing: 5rpx;
}

.invite-hint {
  display: block;
  margin-top: 14rpx;
  color: #6d766f;
  font-size: 22rpx;
  line-height: 1.55;
}

.copy-btn {
  width: 100%;
  margin-top: 20rpx;
  padding: 0;
  color: #173d31;
  font-size: 23rpx;
  font-weight: 700;
  line-height: 58rpx;
  background: transparent;
  border: 2rpx solid #b9ad98;
  border-radius: 0;
}

.copy-btn::after {
  border: 0;
}

.invite-foot {
  padding-top: 18rpx;
  color: #857e72;
  font-size: 20rpx;
  letter-spacing: 2rpx;
  border-top: 2rpx dashed #d8cdb8;
}

.serial {
  font-family: "Courier New", monospace;
}
</style>
