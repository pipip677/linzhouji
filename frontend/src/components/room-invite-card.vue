<template>
  <view class="invite-card">
    <view class="qr-stage">
      <image
        v-if="officialSrc"
        class="qr-image"
        :src="officialSrc"
        mode="aspectFit"
        :style="{ width: `${canvasSize}px`, height: `${canvasSize}px` }"
        @error="officialSrc = ''"
      />
      <canvas
        v-show="!officialSrc"
        :id="canvasId"
        :canvas-id="canvasId"
        class="qr-canvas"
        :style="{ width: `${canvasSize}px`, height: `${canvasSize}px` }"
      />
    </view>
    <text class="invite-title">{{ title }}</text>
    <view class="code-line">
      <text class="room-code">{{ roomCode }}</text>
      <button class="copy-code" @click="copyCode">复制房号</button>
    </view>
    <text class="invite-hint">扫码入席，或把下方邀请链接发给好友</text>
  </view>
</template>
<script setup lang="ts">
import {
  computed,
  getCurrentInstance,
  nextTick,
  onMounted,
  onUnmounted,
  ref,
  watch,
} from 'vue'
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

  ctx.setFillStyle('#ffffff')
  ctx.fillRect(0, 0, canvasSize.value, canvasSize.value)
  ctx.setFillStyle('#143e31')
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
  canvasSize.value = Math.min(196, Math.max(160, Math.round(uni.upx2px(330))))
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
  padding: 28rpx 20rpx;
  text-align: center;
  border: 1px solid var(--ui-border);
  border-radius: 28rpx;
  background: var(--ui-inset);
}
.qr-stage {
  display: inline-block;
  padding: 20rpx;
  border: 1px solid var(--ui-border);
  border-radius: 24rpx;
  background: #fff;
}
.qr-canvas,
.qr-image {
  display: block;
}
.invite-title {
  display: block;
  margin-top: 24rpx;
  color: var(--ui-text);
  font-size: 27rpx;
  font-weight: 600;
}
.code-line {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 20rpx;
  margin-top: 16rpx;
}
.room-code {
  color: var(--ui-primary);
  font-family: 'SFMono-Regular', Consolas, monospace;
  font-size: 36rpx;
  font-weight: 600;
  letter-spacing: 4rpx;
}
.copy-code {
  margin: 0;
  padding: 8rpx 14rpx;
  color: var(--ui-secondary);
  font-size: 22rpx;
  line-height: 1.5;
  background: #fff;
  border-radius: 12rpx;
}
.copy-code::after {
  border: 0;
}
.invite-hint {
  display: block;
  margin-top: 20rpx;
  color: var(--ui-secondary);
  font-size: 22rpx;
  line-height: 1.6;
}
</style>
