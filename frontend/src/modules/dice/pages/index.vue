<template>
  <view class="dice-page">
    <view class="ambient ambient-one" />
    <view class="ambient ambient-two" />

    <view class="topline">
      <button v-if="roomCode" class="room-pill" @click="backToRoom">
        <view class="room-dot" />
        <text class="room-name">酒局 {{ roomCode }}</text>
        <text class="room-back">返回记分 ›</text>
      </button>
      <text v-else class="top-caption">麟州集 · 酒桌小工具</text>
    </view>

    <view class="table">
      <view class="table-stage">
        <view class="halo" />
        <view class="table-glow" />

        <view class="cup-shadow" :class="{ lifted: cupOffset < -10 }" />

        <view class="dice-layer" :class="{ visible: revealed }">
          <view
            v-for="(value, index) in values"
            :key="index"
            class="die-slot"
            :style="dieStyles[index]"
          >
            <view class="die-shadow" />
            <view class="die">
              <view v-for="cell in 9" :key="cell" class="pip-cell">
                <view
                  v-if="hasPip(value, cell - 1)"
                  class="pip"
                  :class="{ red: isRedPips(value), large: value === 1 }"
                />
              </view>
            </view>
          </view>
        </view>

        <view v-if="shaking" class="sound-rings" aria-hidden="true">
          <view class="sound-ring ring-one" />
          <view class="sound-ring ring-two" />
          <view class="sound-ring ring-three" />
        </view>

        <view
          class="cup-drag"
          :class="{ settling: !cupDragging }"
          :style="cupDragStyle"
          role="slider"
          aria-label="拖动骰盅开合"
          :aria-valuemin="-maxLift"
          :aria-valuemax="0"
          :aria-valuenow="cupOffset"
          :aria-valuetext="cupLifted ? '骰盅已打开' : '骰盅已盖好'"
          @touchstart.stop="onCupTouchStart"
          @touchmove.stop.prevent="onCupTouchMove"
          @touchend.stop="finishCupDrag"
          @touchcancel.stop="cancelCupDrag"
        >
          <view class="cup" :class="[`skin-${skin}`, { shaking }]">
            <view class="cup-body">
              <view class="cup-band">
                <view class="cup-emblem" />
              </view>
              <view class="cup-shine" />
              <view class="cup-edge-light" />
            </view>
            <view class="cup-lip" />
            <view class="cup-lid">
              <view class="cup-lid-bezel" />
              <view class="cup-lid-highlight" />
            </view>
          </view>
        </view>
      </view>
    </view>

    <view class="result-line" aria-live="polite">
      <text v-if="shaking">骰盅摇动中…</text>
      <text v-else-if="revealed && !cupLifted">
        {{ diceCount }} 颗已落定，向上拖动骰盅查看
      </text>
      <text v-else-if="cupLifted">看完向下拖动骰盅盖好</text>
      <text v-else>摇一摇手机，或点下方骰子开摇</text>
    </view>

    <view class="controls">
      <view class="drag-guide" :class="{ active: revealed && !cupLifted }">
        <view class="drag-arrow">↕</view>
        <text class="control-label">拖动骰盅</text>
      </view>

      <view class="shake-control">
        <button class="shake-button" :disabled="shaking" @click="roll">
          <text class="shake-text">{{ shaking ? '…' : revealed ? '再摇' : '摇' }}</text>
        </button>
        <text class="shake-caption">{{ shaking ? '正在摇骰' : '手机摇一摇也可以' }}</text>
      </view>

      <view class="side-control">
        <button
          class="round-button"
          :disabled="shaking"
          aria-label="骰子设置"
          @click="openSettings"
        >⚙</button>
        <text class="control-label">设置</text>
      </view>
    </view>

    <text class="footer-tip">每台手机独立摇骰，盖好后轮流叫点</text>

    <UiSheet
      v-if="showSettings"
      title="骰子设置"
      description="骰子数量与骰盅外观，选择会保存在本机。"
      @close="showSettings = false"
    >
      <text class="settings-label">每人骰子数量</text>
      <view class="count-grid">
        <button
          v-for="count in maxCount"
          :key="count"
          class="count-option"
          :class="{ active: draftCount === count }"
          @click="draftCount = count"
        >
          <text class="count-number">{{ count }}</text>
          <text class="count-unit">颗</text>
        </button>
      </view>
      <text class="settings-label">骰盅外观</text>
      <view class="skin-grid">
        <button
          v-for="item in CUP_SKINS"
          :key="item.id"
          class="skin-option"
          :class="{ active: draftSkin === item.id }"
          @click="draftSkin = item.id"
        >
          <view class="skin-swatch" :class="`swatch-${item.id}`">
            <view class="swatch-rim" />
            <view class="swatch-band" />
          </view>
          <text class="skin-name">{{ item.name }}</text>
        </button>
      </view>
      <text class="settings-note">切换骰子数量会自动盖好骰盅，需要重新摇。</text>
      <UiButton @click="applySettings">完成</UiButton>
    </UiSheet>
  </view>
</template>

<script setup lang="ts">
import { onHide, onLoad, onShow, onUnload } from '@dcloudio/uni-app'
import { computed, ref } from 'vue'
import UiButton from '@/components/ui/ui-button.vue'
import UiSheet from '@/components/ui/ui-sheet.vue'
import {
  CUP_LIFT_RPX,
  CUP_SKINS,
  DICE_COUNT_KEY,
  DICE_SKIN_KEY,
  MAX_DICE_COUNT,
  clampCupOffset,
  diePlacements,
  hasPip,
  isRedPips,
  isShakeGesture,
  normalizeCupSkin,
  normalizeDiceCount,
  rollDice,
  shouldOpenCup,
  type CupSkin,
} from '../dice'

const maxCount = MAX_DICE_COUNT

type TouchPoint = { clientX: number; clientY: number }
type TouchEventLike = {
  touches?: TouchPoint[]
  changedTouches?: TouchPoint[]
}
type AccelerometerEvent = { x: number; y: number; z: number }

const diceCount = ref(5)
const draftCount = ref(5)
const skin = ref<CupSkin>('gold')
const draftSkin = ref<CupSkin>('gold')
const values = ref<number[]>([])
const shaking = ref(false)
const revealed = ref(false)
const cupLifted = ref(false)
const cupDragging = ref(false)
const cupOffset = ref(0)
const maxLift = ref(CUP_LIFT_RPX / 2)
const rpxUnit = ref(0.5)
const showSettings = ref(false)
const roomCode = ref('')

let shakeTimer: ReturnType<typeof setTimeout> | undefined
let cupStartY = 0
let cupStartOffset = 0
let sensorRunning = false
let lastShakeAt = 0
let rattleAudio: ReturnType<typeof uni.createInnerAudioContext> | null = null

const cupDragStyle = computed(() => ({
  transform: `translate3d(0, ${cupOffset.value.toFixed(1)}px, 0)`,
}))

const dieStyles = computed(() =>
  diePlacements(values.value.length).map((placement) => ({
    transform:
      `translate(-50%, -50%) ` +
      `translate(${(placement.x * rpxUnit.value).toFixed(1)}px, ` +
      `${(placement.y * rpxUnit.value).toFixed(1)}px) ` +
      `rotate(${placement.rotate}deg)`,
  })),
)

function resetRoll() {
  values.value = []
  revealed.value = false
  cupLifted.value = false
  cupDragging.value = false
  cupOffset.value = 0
}

function initAudio() {
  if (rattleAudio) return
  try {
    const audio = uni.createInnerAudioContext()
    audio.src = '/static/audio/dice-rattle.mp3'
    audio.volume = 0.78
    audio.obeyMuteSwitch = true
    rattleAudio = audio
  } catch {
    rattleAudio = null
  }
}

function playRattleSound() {
  if (!rattleAudio) return
  try {
    rattleAudio.stop()
    rattleAudio.seek(0)
    rattleAudio.play()
  } catch {
    // 音频设备不可用时继续静默摇骰
  }
}

function roll() {
  if (shaking.value || showSettings.value) return
  if (shakeTimer) clearTimeout(shakeTimer)
  resetRoll()
  shaking.value = true
  playRattleSound()
  shakeTimer = setTimeout(() => {
    values.value = rollDice(diceCount.value)
    shaking.value = false
    revealed.value = true
    try {
      uni.vibrateShort({})
    } catch {
      // 不支持震动的平台静默忽略
    }
  }, 900)
}

function onCupTouchStart(event: Event) {
  if (!revealed.value || shaking.value || showSettings.value) return
  const touch = (event as TouchEventLike).touches?.[0]
  if (!touch) return
  cupDragging.value = true
  cupStartY = touch.clientY
  cupStartOffset = cupOffset.value
}

function onCupTouchMove(event: Event) {
  if (!cupDragging.value) return
  const touch = (event as TouchEventLike).touches?.[0]
  if (!touch) return
  cupOffset.value = clampCupOffset(
    cupStartOffset,
    touch.clientY - cupStartY,
    maxLift.value,
  )
}

function finishCupDrag() {
  if (!cupDragging.value) return
  cupDragging.value = false
  cupLifted.value = shouldOpenCup(cupOffset.value, maxLift.value)
  cupOffset.value = cupLifted.value ? -maxLift.value : 0
}

function cancelCupDrag() {
  if (!cupDragging.value) return
  cupDragging.value = false
  cupOffset.value = cupLifted.value ? -maxLift.value : 0
}

function handleAccelerometer(event: AccelerometerEvent) {
  if (showSettings.value || cupDragging.value) return
  const now = Date.now()
  if (!isShakeGesture(event.x, event.y, event.z, lastShakeAt, now)) return
  lastShakeAt = now
  roll()
}

function startShakeSensor() {
  if (sensorRunning) return
  try {
    uni.onAccelerometerChange(handleAccelerometer)
    uni.startAccelerometer({
      interval: 'game',
      fail: () => {
        sensorRunning = false
        try {
          uni.offAccelerometerChange(handleAccelerometer)
        } catch {
          // 部分平台失败时没有可解绑的监听
        }
      },
    })
    sensorRunning = true
  } catch {
    sensorRunning = false
  }
}

function stopShakeSensor() {
  if (!sensorRunning) return
  try {
    uni.stopAccelerometer({})
    uni.offAccelerometerChange(handleAccelerometer)
  } catch {
    // 页面退出时传感器可能已被系统停止
  } finally {
    sensorRunning = false
  }
}

function openSettings() {
  draftCount.value = diceCount.value
  draftSkin.value = skin.value
  showSettings.value = true
}

function applySettings() {
  if (draftCount.value !== diceCount.value) {
    diceCount.value = draftCount.value
    resetRoll()
    try {
      uni.setStorageSync(DICE_COUNT_KEY, diceCount.value)
    } catch {
      // 缓存不可用时仅本次会话生效
    }
  }
  if (draftSkin.value !== skin.value) {
    skin.value = draftSkin.value
    try {
      uni.setStorageSync(DICE_SKIN_KEY, skin.value)
    } catch {
      // 同上
    }
  }
  showSettings.value = false
}

function backToRoom() {
  if (!roomCode.value) return
  if (getCurrentPages().length > 1) {
    uni.navigateBack()
    return
  }
  uni.redirectTo({ url: `/pages/room/detail?code=${roomCode.value}` })
}

onLoad((query) => {
  try {
    // H5 的 upx2px(1) 会把亚像素结果取整成 1px，用 100rpx 取样再除回比例。
    const unit = uni.upx2px(100) / 100
    if (!Number.isFinite(unit) || unit <= 0) throw new RangeError('rpx 比例无效')
    rpxUnit.value = unit
    maxLift.value = CUP_LIFT_RPX * unit
  } catch {
    rpxUnit.value = 0.5
    maxLift.value = CUP_LIFT_RPX * 0.5
  }
  diceCount.value = normalizeDiceCount(uni.getStorageSync(DICE_COUNT_KEY))
  draftCount.value = diceCount.value
  skin.value = normalizeCupSkin(uni.getStorageSync(DICE_SKIN_KEY))
  draftSkin.value = skin.value
  const room = String(query?.room ?? '').trim().toUpperCase()
  if (room) roomCode.value = room.slice(0, 12)
  initAudio()
})

onShow(() => {
  startShakeSensor()
})

onHide(() => {
  stopShakeSensor()
})

onUnload(() => {
  stopShakeSensor()
  if (shakeTimer) clearTimeout(shakeTimer)
  if (rattleAudio) {
    try {
      rattleAudio.stop()
      rattleAudio.destroy()
    } catch {
      // 忽略退出时的音频销毁异常
    }
    rattleAudio = null
  }
})
</script>

<style scoped>
.dice-page {
  position: relative;
  display: flex;
  flex-direction: column;
  min-height: calc(100vh - var(--window-top, 0px));
  padding: 24rpx 34rpx calc(30rpx + env(safe-area-inset-bottom));
  overflow: hidden;
  color: #f5eddc;
  background:
    radial-gradient(ellipse at 50% 30%, rgba(38, 55, 98, 0.75), transparent 60%),
    linear-gradient(168deg, #111a34 0%, #0a1024 52%, #070b18 100%);
}
.ambient {
  position: absolute;
  border-radius: 50%;
  pointer-events: none;
}
.ambient-one {
  top: 140rpx;
  right: -170rpx;
  width: 380rpx;
  height: 380rpx;
  background: radial-gradient(circle, rgba(220, 178, 88, 0.11), transparent 68%);
}
.ambient-two {
  bottom: 20rpx;
  left: -180rpx;
  width: 430rpx;
  height: 430rpx;
  background: radial-gradient(circle, rgba(53, 103, 88, 0.17), transparent 70%);
}
.topline {
  position: relative;
  z-index: 10;
  display: flex;
  align-items: center;
  min-height: 64rpx;
}
.top-caption {
  color: rgba(226, 211, 177, 0.58);
  font-size: 23rpx;
  letter-spacing: 2rpx;
}
.room-pill {
  display: flex;
  align-items: center;
  gap: 12rpx;
  min-height: 60rpx;
  margin: 0;
  padding: 0 22rpx;
  border: 1rpx solid rgba(222, 192, 126, 0.28);
  border-radius: 30rpx;
  color: #e9d8b1;
  background: rgba(255, 255, 255, 0.05);
  font-size: 23rpx;
  line-height: 60rpx;
}
.room-pill::after {
  border: 0;
}
.room-dot {
  width: 10rpx;
  height: 10rpx;
  border-radius: 50%;
  background: #7fc79a;
  box-shadow: 0 0 10rpx rgba(127, 199, 154, 0.8);
}
.room-name {
  letter-spacing: 1rpx;
}
.room-back {
  margin-left: 6rpx;
  color: #d6b873;
}

.table {
  position: relative;
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 730rpx;
  margin-top: 4rpx;
}
/* 骰盅与骰子共用固定坐标系，页面变高时整组居中，不会相互错位。 */
.table-stage {
  position: relative;
  flex: none;
  width: 100%;
  height: 730rpx;
}
.halo {
  position: absolute;
  top: 350rpx;
  left: 50%;
  width: 600rpx;
  height: 460rpx;
  transform: translate(-50%, -50%);
  border-radius: 50%;
  background: radial-gradient(ellipse, rgba(225, 184, 94, 0.16), transparent 67%);
  pointer-events: none;
}
.table-glow {
  position: absolute;
  top: 292rpx;
  left: 50%;
  width: 670rpx;
  height: 470rpx;
  transform: translateX(-50%) scaleY(0.56);
  border-radius: 50%;
  background:
    radial-gradient(ellipse at 50% 43%, rgba(77, 103, 161, 0.34) 0%, rgba(34, 49, 91, 0.17) 46%, transparent 72%);
  pointer-events: none;
}

.cup-shadow {
  position: absolute;
  top: 478rpx;
  left: 50%;
  z-index: 3;
  width: 396rpx;
  height: 134rpx;
  transform: translateX(-50%) scaleY(0.74);
  border-radius: 50%;
  background: radial-gradient(ellipse, rgba(0, 0, 0, 0.7) 0%, rgba(0, 0, 0, 0.4) 48%, transparent 74%);
  opacity: 0.72;
  transition: transform 300ms ease, opacity 300ms ease;
  pointer-events: none;
}
.cup-shadow.lifted {
  transform: translateX(-50%) scale(0.84);
  opacity: 0.27;
}

.dice-layer {
  position: absolute;
  top: 0;
  right: 0;
  bottom: 0;
  left: 0;
  z-index: 4;
  opacity: 0;
  transition: opacity 160ms ease;
  pointer-events: none;
}
.dice-layer.visible {
  opacity: 1;
}
.die-slot {
  position: absolute;
  top: 400rpx;
  left: 50%;
  width: 88rpx;
  height: 88rpx;
}
.die-shadow {
  position: absolute;
  right: 2rpx;
  bottom: -2rpx;
  left: 2rpx;
  height: 54rpx;
  border-radius: 50%;
  background: radial-gradient(ellipse, rgba(0, 0, 0, 0.62) 0%, rgba(0, 0, 0, 0.26) 55%, transparent 76%);
  transform: translateY(10rpx);
}
.die {
  position: relative;
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  grid-template-rows: repeat(3, 1fr);
  width: 88rpx;
  height: 88rpx;
  padding: 10rpx;
  border: 2rpx solid rgba(255, 255, 255, 0.8);
  border-radius: 17rpx;
  background: linear-gradient(145deg, #ffffff 0%, #f5f2e9 56%, #d9d6c9 100%);
  box-shadow:
    inset 0 2rpx 3rpx rgba(255, 255, 255, 0.95),
    inset 0 -4rpx 7rpx rgba(110, 104, 86, 0.24),
    0 12rpx 18rpx rgba(0, 0, 0, 0.42);
  transform: perspective(190px) rotateX(46deg) rotateZ(-7deg);
  transform-origin: 50% 68%;
}
.die::after {
  position: absolute;
  right: 4rpx;
  bottom: -13rpx;
  left: 4rpx;
  z-index: -1;
  height: 18rpx;
  border-radius: 0 0 14rpx 14rpx;
  background: linear-gradient(180deg, #d5d1c5, #99998f);
  box-shadow: 0 7rpx 12rpx rgba(0, 0, 0, 0.3);
  content: '';
}
.pip-cell {
  display: flex;
  align-items: center;
  justify-content: center;
}
.pip {
  width: 13rpx;
  height: 13rpx;
  border-radius: 50%;
  background: #21439b;
  box-shadow: inset 0 1rpx 2rpx rgba(0, 0, 0, 0.42);
}
.pip.red {
  background: #c93f47;
}
.pip.large {
  width: 23rpx;
  height: 23rpx;
}

.sound-rings {
  position: absolute;
  top: 360rpx;
  left: 50%;
  z-index: 5;
  width: 450rpx;
  height: 450rpx;
  transform: translate(-50%, -50%);
  pointer-events: none;
}
.sound-ring {
  position: absolute;
  top: 50%;
  left: 50%;
  border: 2rpx solid rgba(235, 201, 127, 0.46);
  border-radius: 50%;
  transform: translate(-50%, -50%) scale(0.72);
  animation: rattle-ring 900ms ease-out infinite;
}
.ring-one {
  width: 430rpx;
  height: 330rpx;
}
.ring-two {
  width: 520rpx;
  height: 400rpx;
  animation-delay: 160ms;
}
.ring-three {
  width: 610rpx;
  height: 470rpx;
  animation-delay: 320ms;
}
@keyframes rattle-ring {
  0% {
    opacity: 0;
    transform: translate(-50%, -50%) scale(0.7);
  }
  28% {
    opacity: 0.52;
  }
  100% {
    opacity: 0;
    transform: translate(-50%, -50%) scale(1.05);
  }
}

/* ---------- 骰盅：闭合金属盖、桶身与底沿连成一体 ---------- */
.cup-drag {
  position: absolute;
  top: 180rpx;
  left: 50%;
  z-index: 6;
  width: 340rpx;
  height: 360rpx;
  margin-left: -170rpx;
  touch-action: none;
  user-select: none;
}
.cup-drag.settling {
  transition: transform 320ms cubic-bezier(0.22, 1, 0.36, 1);
}
.cup {
  position: relative;
  width: 100%;
  height: 100%;
  transform-origin: 50% 88%;
}
.cup.shaking {
  animation: cup-shake 900ms ease-in-out both;
}
@keyframes cup-shake {
  0%,
  100% {
    transform: translate(0, 0) rotate(0deg);
  }
  13% {
    transform: translate(-24rpx, -12rpx) rotate(-8deg);
  }
  27% {
    transform: translate(25rpx, 4rpx) rotate(7deg);
  }
  41% {
    transform: translate(-22rpx, -8rpx) rotate(-6deg);
  }
  55% {
    transform: translate(23rpx, 6rpx) rotate(6deg);
  }
  69% {
    transform: translate(-16rpx, -4rpx) rotate(-4deg);
  }
  84% {
    transform: translate(12rpx, 2rpx) rotate(3deg);
  }
}
.cup-body {
  position: absolute;
  top: 50rpx;
  right: 4rpx;
  bottom: 22rpx;
  left: 4rpx;
  border-radius: 43% 43% 39% 39% / 9% 9% 12% 12%;
  background:
    linear-gradient(90deg,
      rgba(29, 16, 3, 0.66) 0%,
      rgba(255, 255, 255, 0.04) 18%,
      rgba(255, 255, 255, 0.44) 34%,
      rgba(255, 255, 255, 0.05) 48%,
      rgba(255, 255, 255, 0.16) 64%,
      rgba(25, 13, 2, 0.23) 82%,
      rgba(16, 8, 2, 0.7) 100%),
    linear-gradient(180deg,
      var(--cup-light) 0%,
      var(--cup-mid) 16%,
      var(--cup-mid) 62%,
      var(--cup-dark) 87%,
      var(--cup-deep) 100%);
  box-shadow:
    inset 10rpx 0 14rpx rgba(255, 250, 224, 0.22),
    inset -12rpx 0 20rpx rgba(13, 6, 1, 0.46),
    inset 0 -28rpx 36rpx rgba(28, 14, 2, 0.34);
}
.cup-band {
  position: absolute;
  top: 102rpx;
  right: -2rpx;
  left: -2rpx;
  z-index: 2;
  display: flex;
  align-items: center;
  justify-content: center;
  height: 64rpx;
  border-radius: 48% / 50%;
  background: linear-gradient(180deg, var(--band-a) 0%, var(--band-b) 46%, var(--band-c) 100%);
  border-top: 1rpx solid rgba(255, 255, 255, 0.16);
  border-bottom: 1rpx solid rgba(0, 0, 0, 0.5);
  box-shadow:
    0 5rpx 10rpx rgba(0, 0, 0, 0.32),
    inset 0 2rpx 3rpx rgba(255, 255, 255, 0.14);
}
.cup-emblem {
  width: 20rpx;
  height: 20rpx;
  border: 2rpx solid var(--emblem);
  border-radius: 3rpx;
  transform: rotate(45deg);
  box-shadow: 0 0 12rpx rgba(240, 210, 140, 0.3);
}
.cup-shine {
  position: absolute;
  top: 26rpx;
  left: 46rpx;
  width: 34rpx;
  height: 192rpx;
  border-radius: 50%;
  background: linear-gradient(180deg, var(--cup-shine), transparent 86%);
  transform: rotate(3deg);
}
.cup-edge-light {
  position: absolute;
  top: 42rpx;
  right: 38rpx;
  width: 12rpx;
  height: 164rpx;
  border-radius: 50%;
  background: linear-gradient(180deg, transparent, rgba(255, 255, 255, 0.24) 44%, transparent);
}
.cup-lip {
  position: absolute;
  right: 10rpx;
  bottom: 0;
  left: 10rpx;
  z-index: 3;
  height: 62rpx;
  border: 2rpx solid rgba(255, 244, 201, 0.38);
  border-radius: 50%;
  background: linear-gradient(180deg, var(--cup-mid) 0%, var(--cup-dark) 56%, var(--cup-deep) 100%);
  box-shadow:
    inset 0 8rpx 14rpx rgba(255, 255, 255, 0.17),
    inset 0 -7rpx 12rpx rgba(0, 0, 0, 0.34),
    0 16rpx 28rpx rgba(0, 0, 0, 0.44);
}
.cup-lid {
  position: absolute;
  top: 0;
  right: 4rpx;
  left: 4rpx;
  z-index: 4;
  height: 110rpx;
  border: 3rpx solid rgba(255, 244, 204, 0.58);
  border-radius: 50%;
  background: radial-gradient(ellipse at 48% 38%,
    var(--cup-light) 0%,
    var(--cup-mid) 46%,
    var(--cup-dark) 86%,
    var(--cup-deep) 100%);
  box-shadow:
    inset 0 6rpx 10rpx rgba(255, 255, 255, 0.46),
    inset 0 -12rpx 20rpx rgba(35, 19, 2, 0.36),
    0 8rpx 14rpx rgba(0, 0, 0, 0.28);
}
.cup-lid-bezel {
  position: absolute;
  top: 17rpx;
  right: 25rpx;
  bottom: 22rpx;
  left: 25rpx;
  border: 2rpx solid rgba(255, 250, 225, 0.28);
  border-radius: 50%;
  background: radial-gradient(ellipse at 48% 42%,
    var(--cup-light) 0%,
    var(--cup-mid) 62%,
    var(--cup-dark) 100%);
  box-shadow:
    inset 0 4rpx 8rpx rgba(255, 255, 255, 0.26),
    inset 0 -6rpx 10rpx rgba(0, 0, 0, 0.22);
}
.cup-lid-highlight {
  position: absolute;
  top: 18rpx;
  left: 72rpx;
  width: 104rpx;
  height: 18rpx;
  border-radius: 50%;
  background: linear-gradient(90deg, transparent, rgba(255, 255, 255, 0.62), transparent);
  transform: rotate(-3deg);
}

.skin-gold,
.swatch-gold {
  --cup-deep: #63400d;
  --cup-dark: #a37027;
  --cup-mid: #d3a64e;
  --cup-light: #f7e2a1;
  --cup-shine: rgba(255, 249, 220, 0.55);
  --rim-inner: #392708;
  --band-a: #0b0e12;
  --band-b: #3d4348;
  --band-c: #14181c;
  --emblem: #dcbc72;
}
.skin-jade,
.swatch-jade {
  --cup-deep: #0a3327;
  --cup-dark: #175741;
  --cup-mid: #2f8061;
  --cup-light: #93d3b2;
  --cup-shine: rgba(226, 255, 240, 0.5);
  --rim-inner: #062218;
  --band-a: #07130e;
  --band-b: #2c4a3d;
  --band-c: #0c1d16;
  --emblem: #a7e3c3;
}
.skin-cinnabar,
.swatch-cinnabar {
  --cup-deep: #510a14;
  --cup-dark: #8a1824;
  --cup-mid: #bc3840;
  --cup-light: #ef9488;
  --cup-shine: rgba(255, 224, 214, 0.46);
  --rim-inner: #32050c;
  --band-a: #160a0d;
  --band-b: #4b282b;
  --band-c: #1d0d11;
  --emblem: #f0c78d;
}
.skin-midnight,
.swatch-midnight {
  --cup-deep: #0d1420;
  --cup-dark: #253043;
  --cup-mid: #4c5b72;
  --cup-light: #aab9cf;
  --cup-shine: rgba(233, 242, 255, 0.5);
  --rim-inner: #070c15;
  --band-a: #080b11;
  --band-b: #333b48;
  --band-c: #10151d;
  --emblem: #d5deeb;
}

.result-line {
  position: relative;
  z-index: 7;
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 72rpx;
  color: rgba(235, 222, 193, 0.78);
  font-size: 24rpx;
  line-height: 1.5;
  text-align: center;
}
.controls {
  position: relative;
  z-index: 8;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 4rpx 20rpx 6rpx;
}
.drag-guide,
.side-control,
.shake-control {
  display: flex;
  flex-direction: column;
  align-items: center;
}
.drag-guide,
.side-control {
  width: 142rpx;
  gap: 12rpx;
  opacity: 0.58;
  transition: opacity 180ms ease;
}
.drag-guide.active {
  opacity: 1;
}
.drag-arrow {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 84rpx;
  height: 84rpx;
  border: 1rpx solid rgba(226, 202, 147, 0.26);
  border-radius: 50%;
  color: #dcc58f;
  background: rgba(255, 255, 255, 0.04);
  font-size: 40rpx;
  line-height: 1;
}
.drag-guide.active .drag-arrow {
  border-color: rgba(235, 205, 138, 0.58);
  color: #f4dfae;
  box-shadow: 0 0 26rpx rgba(223, 184, 103, 0.13);
}
.round-button {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 84rpx;
  height: 84rpx;
  margin: 0;
  padding: 0;
  border: 1rpx solid rgba(224, 201, 143, 0.32);
  border-radius: 50%;
  color: #e6d3a4;
  background: rgba(255, 255, 255, 0.04);
  box-shadow: inset 0 2rpx 8rpx rgba(255, 255, 255, 0.05);
  font-size: 36rpx;
  line-height: 1;
}
.round-button::after,
.shake-button::after,
.count-option::after {
  border: 0;
}
.round-button[disabled] {
  opacity: 0.32;
}
.control-label {
  color: rgba(226, 211, 177, 0.68);
  font-size: 21rpx;
}
.shake-control {
  gap: 10rpx;
}
.shake-button {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 166rpx;
  height: 166rpx;
  margin: 0;
  padding: 0;
  border: 7rpx solid rgba(226, 226, 216, 0.84);
  border-radius: 50%;
  background: radial-gradient(circle at 36% 28%, #ff8a76 0%, #df2c3d 38%, #b31228 68%, #7e0b1c 100%);
  box-shadow:
    0 0 0 5rpx rgba(120, 124, 126, 0.5),
    0 18rpx 34rpx rgba(0, 0, 0, 0.52),
    inset 0 8rpx 16rpx rgba(255, 190, 170, 0.35),
    inset 0 -12rpx 20rpx rgba(80, 0, 12, 0.45);
  transition: transform 120ms ease, opacity 120ms ease;
}
.shake-button:active {
  transform: scale(0.96);
}
.shake-button[disabled] {
  opacity: 0.82;
}
.shake-text {
  color: #fff4e8;
  font-size: 50rpx;
  font-weight: 800;
  line-height: 1;
  text-shadow: 0 4rpx 8rpx rgba(92, 0, 12, 0.5);
}
.shake-caption {
  color: rgba(226, 211, 177, 0.5);
  font-size: 20rpx;
  white-space: nowrap;
}
.footer-tip {
  position: relative;
  z-index: 8;
  margin-top: 18rpx;
  color: rgba(214, 198, 164, 0.44);
  font-size: 21rpx;
  text-align: center;
}

.settings-label {
  display: block;
  margin: 6rpx 0 16rpx;
  color: var(--ui-text);
  font-size: 26rpx;
  font-weight: 600;
}
.count-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 18rpx;
  margin: 0 0 28rpx;
}
.count-option {
  display: flex;
  align-items: baseline;
  justify-content: center;
  gap: 6rpx;
  height: 104rpx;
  margin: 0;
  padding: 0;
  border: 2rpx solid var(--ui-border);
  border-radius: 20rpx;
  color: var(--ui-text);
  background: var(--ui-inset);
  line-height: 104rpx;
}
.count-option.active {
  border-color: var(--ui-primary);
  color: var(--ui-primary);
  background: var(--ui-primary-soft);
}
.count-number {
  font-size: 38rpx;
  font-weight: 700;
}
.count-unit {
  font-size: 22rpx;
}
.skin-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 14rpx;
  margin-bottom: 24rpx;
}
.skin-option {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12rpx;
  margin: 0;
  padding: 18rpx 6rpx 14rpx;
  border: 2rpx solid var(--ui-border);
  border-radius: 20rpx;
  background: var(--ui-inset);
  line-height: 1;
}
.skin-option.active {
  border-color: var(--ui-primary);
  background: var(--ui-primary-soft);
}
.skin-swatch {
  position: relative;
  width: 76rpx;
  height: 64rpx;
  border-radius: 8rpx 8rpx 15rpx 15rpx;
  background: linear-gradient(180deg,
    var(--cup-light) 0%,
    var(--cup-mid) 26%,
    var(--cup-dark) 82%,
    var(--cup-deep) 100%);
  box-shadow: inset 0 2rpx 3rpx rgba(255, 255, 255, 0.5), 0 5rpx 9rpx rgba(20, 40, 25, 0.2);
}
.swatch-rim {
  position: absolute;
  top: -5rpx;
  right: -2rpx;
  left: -2rpx;
  height: 15rpx;
  border-radius: 50%;
  background: radial-gradient(ellipse at 50% 45%,
    var(--rim-inner) 0 38%,
    var(--cup-light) 48% 64%,
    var(--cup-dark) 100%);
}
.swatch-band {
  position: absolute;
  top: 26rpx;
  right: 0;
  left: 0;
  height: 15rpx;
  background: linear-gradient(180deg, var(--band-a), var(--band-b) 50%, var(--band-c));
}
.skin-name {
  color: var(--ui-secondary);
  font-size: 22rpx;
}
.skin-option.active .skin-name {
  color: var(--ui-primary);
  font-weight: 600;
}
.settings-note {
  display: block;
  margin-bottom: 26rpx;
  color: var(--ui-secondary);
  font-size: 23rpx;
  line-height: 1.6;
}
</style>
