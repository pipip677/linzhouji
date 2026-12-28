<template>
  <view class="ui-theme dice-page">
    <view class="page-glow" aria-hidden="true" />
    <view class="dice-content">
      <view class="page-header">
        <view class="heading-copy">
          <text class="eyebrow">麟州集 · 桌边小游戏</text>
          <text class="page-title">这一盅，凭手气。</text>
          <text class="page-subtitle">和朋友坐近一点，让气氛热起来。</text>
        </view>
        <button class="settings-button" :disabled="shaking" aria-label="骰子设置" @click="openSettings">
          <view class="settings-icon" aria-hidden="true">
            <view class="settings-bar"><view class="settings-knob" /></view>
            <view class="settings-bar bar-reverse"><view class="settings-knob" /></view>
            <view class="settings-bar"><view class="settings-knob" /></view>
          </view>
        </button>
      </view>

      <button v-if="roomCode" class="room-pill" @click="backToRoom">
        <view class="room-dot" />
        <text class="room-name">酒局 {{ roomCode }}</text>
        <text class="room-back">返回记分 <text class="chevron">›</text></text>
      </button>

      <view class="play-card">
        <view class="table-meta">
          <view class="table-config">
            <view class="tiny-die" aria-hidden="true"><view class="tiny-pip" /></view>
            <text>{{ diceCount }} 颗骰子</text>
            <view class="meta-divider" />
            <text>{{ skinName }}</text>
          </view>
          <view class="status-badge" :class="{ ready: revealed, rolling: shaking }">
            <view class="status-dot" />
            <text>{{ statusLabel }}</text>
          </view>
        </view>

        <view class="table">
          <view class="table-stage">
            <view class="scene-halo" aria-hidden="true" />
            <view class="table-orbit orbit-outer" aria-hidden="true" />
            <view class="table-orbit orbit-inner" aria-hidden="true" />
            <view class="tray" aria-hidden="true"><view class="tray-inlay" /></view>
            <view class="cup-shadow" :class="{ lifted: cupOffset < -10 }" aria-hidden="true" />

            <view
              class="dice-layer"
              :class="{ visible: revealed && cupOffset < -maxLift * 0.1 }"
              :aria-hidden="!cupLifted"
            >
              <view
                v-for="(die, index) in dieViews"
                :key="index"
                class="die-slot"
                :style="dieStyles[index]"
                :aria-label="cupLifted ? `${die.value} 点` : '骰子'"
              >
                <view class="die-scene">
                  <view class="die-shadow" />
                  <view class="die-cube">
                    <view class="die-face die-top">
                      <view v-for="cell in 9" :key="cell" class="pip-cell">
                        <view
                          v-if="hasPip(die.value, cell - 1)"
                          class="pip"
                          :class="{ red: isRedPips(die.value), large: die.value === 1 }"
                        />
                      </view>
                    </view>
                    <view class="die-face die-front">
                      <view v-for="cell in 9" :key="cell" class="pip-cell">
                        <view
                          v-if="hasPip(die.frontValue, cell - 1)"
                          class="pip"
                          :class="{ red: isRedPips(die.frontValue) }"
                        />
                      </view>
                    </view>
                    <view class="die-face die-right">
                      <view v-for="cell in 9" :key="cell" class="pip-cell">
                        <view
                          v-if="hasPip(die.sideValue, cell - 1)"
                          class="pip"
                          :class="{ red: isRedPips(die.sideValue) }"
                        />
                      </view>
                    </view>
                  </view>
                </view>
              </view>
            </view>

            <view v-if="shaking" class="sound-rings" aria-hidden="true">
              <view class="sound-ring ring-one" />
              <view class="sound-ring ring-two" />
            </view>

            <view
              class="cup-drag"
              :class="{ settling: !cupDragging }"
              :style="cupDragStyle"
              role="slider"
              :tabindex="revealed && !shaking ? 0 : -1"
              aria-label="向上滑动开盅，向下滑动盖好；也可使用键盘上下方向键"
              :aria-disabled="!revealed || shaking"
              :aria-valuemin="-maxLift"
              :aria-valuemax="0"
              :aria-valuenow="cupOffset"
              :aria-valuetext="cupLifted ? '骰盅已打开' : '骰盅已盖好'"
              @keydown="onCupKeydown"
              @touchstart.stop="onCupTouchStart"
              @touchmove.stop.prevent="onCupTouchMove"
              @touchend.stop="finishCupDrag"
              @touchcancel.stop="cancelCupDrag"
            >
              <DiceCup :skin="skin" :shaking="shaking" />
            </view>
          </view>
        </view>

        <view class="gesture-guide" :class="{ active: revealed && !shaking }">
          <view class="gesture-mark" :class="{ downward: cupLifted }" aria-hidden="true" />
          <text>{{ cupLifted ? '下滑盖好 · 留点悬念' : '上滑开盅 · 偷看点数' }}</text>
        </view>
      </view>

      <view class="action-area">
        <view class="status-copy" aria-live="polite">
          <text class="status-title">{{ statusTitle }}</text>
          <text class="status-hint">{{ statusHint }}</text>
        </view>
        <button class="shake-button" :class="{ 'is-shaking': shaking }" :disabled="shaking" @click="roll">
          <view class="roll-icon" aria-hidden="true">
            <view class="roll-pip pip-top" />
            <view class="roll-pip pip-center" />
            <view class="roll-pip pip-bottom" />
          </view>
          <text>{{ shaking ? '正在摇骰…' : revealed ? '再摇一盅' : '摇一盅' }}</text>
          <text class="button-arrow" aria-hidden="true">↗</text>
        </button>
        <text class="footer-tip">一人一机，点数只留在你的手机里</text>
      </view>
    </view>

    <UiSheet
      v-if="showSettings"
      title="按你的习惯来"
      description="选几颗骰子，挑一只顺手的骰盅。"
      scrollable
      @close="showSettings = false"
    >
      <view class="settings-preview">
        <view class="preview-art"><DiceCup :skin="draftSkin" size="preview" /></view>
        <view class="preview-copy">
          <text class="preview-eyebrow">你的桌边搭档</text>
          <text class="preview-name">{{ draftSkinName }}</text>
          <text class="preview-caption">{{ draftCount }} 颗骰子 · 好手气就位</text>
        </view>
      </view>
      <view class="settings-section-head">
        <text class="settings-label">骰子数量</text>
        <text class="settings-section-note">每人 1–6 颗</text>
      </view>
      <view class="count-grid">
        <button
          v-for="count in maxCount"
          :key="count"
          class="count-option"
          :class="{ active: draftCount === count }"
          :aria-label="`${count} 颗骰子`"
          :aria-pressed="draftCount === count"
          @click="draftCount = count"
        >{{ count }}</button>
      </view>
      <view class="settings-section-head">
        <text class="settings-label">骰盅外观</text>
        <text class="settings-section-note">挑一款合眼缘的</text>
      </view>
      <view class="skin-grid">
        <button
          v-for="item in CUP_SKINS"
          :key="item.id"
          class="skin-option"
          :class="{ active: draftSkin === item.id }"
          :aria-label="`${item.name}骰盅`"
          :aria-pressed="draftSkin === item.id"
          @click="draftSkin = item.id"
        >
          <view class="skin-art"><DiceCup :skin="item.id" size="mini" /></view>
          <text class="skin-name">{{ item.name }}</text>
          <view v-if="draftSkin === item.id" class="selection-check" aria-hidden="true">✓</view>
        </button>
      </view>
      <text class="settings-note">选择会保存在本机。更换数量后，需要重新摇骰。</text>
      <view class="settings-done"><UiButton @click="applySettings">就用这套</UiButton></view>
    </UiSheet>
  </view>
</template>

<script setup lang="ts">
import { onHide, onLoad, onShow, onUnload } from '@dcloudio/uni-app'
import { computed, ref } from 'vue'
import UiButton from '@/components/ui/ui-button.vue'
import UiSheet from '@/components/ui/ui-sheet.vue'
import DiceCup from '../components/dice-cup.vue'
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

const skinName = computed(() => CUP_SKINS.find((item) => item.id === skin.value)?.name)
const draftSkinName = computed(() => CUP_SKINS.find((item) => item.id === draftSkin.value)?.name)
const statusLabel = computed(() =>
  shaking.value ? '摇动中' : cupLifted.value ? '查看中' : revealed.value ? '已藏好' : '等你开摇',
)
const statusTitle = computed(() => {
  if (shaking.value) return '好运，正在酝酿…'
  if (cupLifted.value) return '记住点数，盖好叫点'
  return revealed.value ? '摇好了，悄悄看一眼' : '准备好了，就摇一盅'
})
const statusHint = computed(() => {
  if (shaking.value) return '稍等一下，骰子马上落定'
  if (cupLifted.value) return '向下滑动骰盅，藏好你的底牌'
  return revealed.value ? '按住骰盅向上滑动，查看你的点数' : '点下方按钮，或拿起手机摇一摇'
})

const cupDragStyle = computed(() => ({
  transform: `translate3d(0, ${cupOffset.value.toFixed(1)}px, 0)`,
}))

function adjacentDieValue(value: number, offset: number): number {
  return ((value - 1 + offset) % 6) + 1
}

const dieViews = computed(() =>
  values.value.map((value) => ({
    value,
    frontValue: adjacentDieValue(value, 1),
    sideValue: adjacentDieValue(value, 3),
  })),
)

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

function onCupKeydown(event: KeyboardEvent) {
  if (!revealed.value || shaking.value || showSettings.value || cupDragging.value) return
  if (!['ArrowUp', 'ArrowDown', 'Enter', ' '].includes(event.key)) return
  event.preventDefault()
  cupLifted.value = event.key === 'ArrowUp' ||
    (event.key !== 'ArrowDown' && !cupLifted.value)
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
    // 以 100rpx 取样，避免 H5 将 1rpx 取整成 1px 后放大骰子间距。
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

<style>
@import '../../../components/ui/theme.css';
</style>

<style scoped>
.dice-page {
  position: relative;
  display: flex;
  min-height: calc(100vh - var(--window-top, 0px));
  padding: 36rpx 32rpx calc(26rpx + env(safe-area-inset-bottom));
  overflow: hidden;
  background:
    radial-gradient(ellipse at 100% 0%, rgba(213, 229, 211, 0.64), transparent 52%),
    linear-gradient(165deg, #fbfaf5, var(--ui-bg) 55%, #edf3ec);
}
.page-glow {
  position: absolute;
  top: 200rpx;
  left: -240rpx;
  width: 600rpx;
  height: 800rpx;
  border-radius: 50%;
  background: radial-gradient(ellipse, rgba(220, 232, 211, 0.48), transparent 70%);
  pointer-events: none;
}
.dice-content {
  position: relative;
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
}
.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20rpx;
}
.heading-copy { min-width: 0; }
.eyebrow {
  display: block;
  margin-bottom: 14rpx;
  color: var(--ui-secondary);
  font-size: 21rpx;
  letter-spacing: 3rpx;
}
.page-title {
  display: block;
  color: var(--ui-primary-dark);
  font-size: 46rpx;
  font-weight: 650;
  letter-spacing: 1rpx;
  line-height: 1.4;
}
.page-subtitle {
  display: block;
  margin-top: 12rpx;
  color: var(--ui-secondary);
  font-size: 23rpx;
  line-height: 1.6;
}
.settings-button {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 84rpx;
  height: 84rpx;
  margin: 0;
  padding: 0;
  border: 1rpx solid var(--ui-glass-edge);
  border-radius: 28rpx;
  color: var(--ui-primary);
  background: var(--ui-glass-fill);
  box-shadow: var(--ui-glass-shadow);
  transition: transform 150ms ease;
}
.settings-icon { width: 32rpx; }
.settings-bar {
  position: relative;
  height: 3rpx;
  margin: 8rpx 0;
  border-radius: 3rpx;
  background: currentColor;
}
.settings-knob {
  position: absolute;
  top: -4rpx;
  left: 7rpx;
  width: 10rpx;
  height: 11rpx;
  border: 2rpx solid currentColor;
  border-radius: 4rpx;
  background: #f8fbf6;
}
.bar-reverse .settings-knob { left: 20rpx; }
.room-pill {
  display: flex;
  align-items: center;
  gap: 12rpx;
  width: 100%;
  min-height: 66rpx;
  margin: 24rpx 0 0;
  padding: 0 22rpx;
  border: 1rpx solid var(--ui-border);
  border-radius: 22rpx;
  color: var(--ui-primary);
  background: rgba(255, 255, 255, 0.55);
  font-size: 23rpx;
  line-height: 1.4;
}
.room-dot, .status-dot {
  flex: none;
  width: 9rpx;
  height: 9rpx;
  border-radius: 50%;
  background: #7fa58a;
}
.room-name { flex: 1; text-align: left; }
.room-back { display: flex; align-items: center; gap: 12rpx; }
.chevron { font-size: 36rpx; }
.play-card {
  position: relative;
  display: flex;
  flex: 1;
  flex-direction: column;
  margin-top: 30rpx;
  overflow: hidden;
  border: 1rpx solid var(--ui-glass-edge);
  border-radius: 44rpx;
  background: linear-gradient(150deg, rgba(255, 255, 255, 0.85), rgba(236, 244, 233, 0.64));
  -webkit-backdrop-filter: blur(16px);
  backdrop-filter: blur(16px);
  box-shadow: var(--ui-glass-shadow);
}
.table-meta {
  position: relative;
  z-index: 8;
  display: flex;
  flex: none;
  align-items: center;
  justify-content: space-between;
  gap: 12rpx;
  padding: 26rpx 26rpx 0;
  font-size: 22rpx;
}
.table-config { display: flex; align-items: center; gap: 12rpx; color: var(--ui-secondary); }
.tiny-die {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 25rpx;
  height: 25rpx;
  border: 2rpx solid #8b9f8f;
  border-radius: 7rpx;
  transform: rotate(-9deg);
}
.tiny-pip { width: 6rpx; height: 6rpx; border-radius: 50%; background: #8b9f8f; }
.meta-divider { width: 1rpx; height: 18rpx; margin: 0 3rpx; background: var(--ui-border); }
.status-badge {
  display: flex;
  align-items: center;
  gap: 8rpx;
  padding: 9rpx 14rpx;
  border: 1rpx solid rgba(144, 170, 145, 0.12);
  border-radius: 30rpx;
  color: var(--ui-secondary);
  background: rgba(226, 235, 221, 0.6);
  font-size: 20rpx;
  white-space: nowrap;
}
.status-badge.ready { color: var(--ui-primary); background: var(--ui-primary-soft); }
.status-badge.rolling .status-dot { animation: status-pulse 700ms ease-in-out infinite alternate; }
.table { display: flex; flex: 1; align-items: center; justify-content: center; min-height: 700rpx; }
/* 杯与骰子共用固定舞台坐标；弹性留白只发生在舞台外。 */
.table-stage { position: relative; flex: none; width: 100%; height: 700rpx; }
.scene-halo {
  position: absolute;
  top: 118rpx;
  left: 50%;
  width: 620rpx;
  height: 620rpx;
  transform: translateX(-50%);
  border-radius: 50%;
  background: radial-gradient(ellipse at 50% 42%, rgba(214, 232, 207, 0.62), rgba(225, 239, 219, 0.22) 48%, transparent 72%);
  pointer-events: none;
}
.table-orbit {
  position: absolute;
  top: 168rpx;
  left: 50%;
  width: 560rpx;
  height: 560rpx;
  transform: translateX(-50%);
  border: 1rpx solid rgba(125, 157, 124, 0.12);
  border-radius: 50%;
  pointer-events: none;
}
.orbit-inner { top: 228rpx; width: 440rpx; height: 440rpx; border-color: rgba(125, 157, 124, 0.08); }
.tray {
  position: absolute;
  top: 558rpx;
  left: 50%;
  width: 540rpx;
  height: 118rpx;
  transform: translateX(-50%);
  border-radius: 50%;
  background: radial-gradient(ellipse at 50% 38%, rgba(255, 255, 255, 0.78), rgba(219, 233, 213, 0.54) 54%, rgba(170, 197, 168, 0.2) 78%, transparent 90%);
  pointer-events: none;
}
.tray-inlay {
  position: absolute;
  top: 10rpx;
  right: 22rpx;
  bottom: 11rpx;
  left: 22rpx;
  border: 1rpx solid rgba(155, 177, 141, 0.16);
  border-radius: 50%;
  background: transparent;
  box-shadow: inset 0 6rpx 12rpx rgba(97, 126, 84, 0.04);
}
.cup-shadow {
  position: absolute;
  top: 610rpx;
  left: 50%;
  z-index: 2;
  width: 360rpx;
  height: 62rpx;
  transform: translateX(-50%);
  border-radius: 50%;
  background: radial-gradient(ellipse, rgba(37, 69, 46, 0.26), rgba(53, 81, 48, 0.09) 50%, transparent 72%);
  transition: transform 320ms ease, opacity 320ms ease;
  pointer-events: none;
}
.cup-shadow.lifted { transform: translateX(-50%) scale(0.8); opacity: 0.4; }
.dice-layer { position: absolute; inset: 0; z-index: 4; opacity: 0; transition: opacity 160ms ease; pointer-events: none; }
.dice-layer.visible { opacity: 1; }
.die-slot { position: absolute; top: 552rpx; left: 50%; width: 118rpx; height: 118rpx; }
.die-scene { position: absolute; inset: 0; perspective: 520rpx; }
.die-shadow {
  position: absolute;
  top: 88rpx;
  left: 10rpx;
  width: 100rpx;
  height: 24rpx;
  border-radius: 50%;
  background: radial-gradient(ellipse, rgba(48, 76, 49, 0.26), rgba(48, 76, 49, 0.08) 52%, transparent 74%);
}
.die-cube {
  position: absolute;
  top: 15rpx;
  left: 15rpx;
  width: 88rpx;
  height: 88rpx;
  transform-style: preserve-3d;
  transform: rotateX(-32deg) rotateY(-30deg);
}
.die-face {
  position: absolute;
  inset: 0;
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  grid-template-rows: repeat(3, 1fr);
  padding: 11rpx;
  border: 2rpx solid rgba(255, 255, 255, 0.96);
  border-radius: 14rpx;
  box-shadow: inset 0 -5rpx 8rpx rgba(108, 120, 97, 0.12);
}
.die-top { transform: rotateX(90deg) translateZ(44rpx); background: linear-gradient(145deg, #fffefa, #f5f4e9 68%, #e7e7d9); }
.die-front { transform: translateZ(44rpx); background: linear-gradient(160deg, #f7f6ee, #e6e6d9 68%, #d4d7c8); }
.die-right { transform: rotateY(90deg) translateZ(44rpx); background: linear-gradient(160deg, #eeeede, #d2d6c4 72%, #bfc6b3); }
.pip-cell { display: flex; align-items: center; justify-content: center; }
.pip { width: 13rpx; height: 13rpx; border-radius: 50%; background: #355d4b; box-shadow: inset 0 2rpx 2rpx rgba(0, 0, 0, 0.22); }
.pip.red { background: #bf594f; }
.pip.large { width: 22rpx; height: 22rpx; }
.die-front .pip, .die-right .pip { width: 10rpx; height: 10rpx; }
.die-front .pip.large, .die-right .pip.large { width: 16rpx; height: 16rpx; }
.cup-drag {
  position: absolute;
  top: 230rpx;
  left: 50%;
  z-index: 6;
  width: 410rpx;
  height: 440rpx;
  margin-left: -205rpx;
  border-radius: 90rpx;
  touch-action: none;
  user-select: none;
  -webkit-user-select: none;
}
.cup-drag.settling { transition: transform 320ms cubic-bezier(0.22, 1, 0.36, 1); }
.cup-drag:focus-visible { outline: 3rpx solid var(--ui-primary); outline-offset: 8rpx; }
.sound-rings { position: absolute; top: 440rpx; left: 50%; z-index: 5; pointer-events: none; }
.sound-ring {
  position: absolute;
  width: 460rpx;
  height: 460rpx;
  border: 2rpx solid rgba(97, 145, 104, 0.32);
  border-radius: 50%;
  opacity: 0;
  animation: rattle-ring 900ms ease-out infinite;
}
.ring-two { width: 560rpx; height: 560rpx; animation-delay: 180ms; }
.gesture-guide {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
  gap: 12rpx;
  min-height: 58rpx;
  padding: 0 20rpx 24rpx;
  color: var(--ui-muted);
  font-size: 21rpx;
  letter-spacing: 1rpx;
}
.gesture-guide.active { color: var(--ui-primary); }
.gesture-mark { width: 12rpx; height: 12rpx; margin-top: 5rpx; border-top: 2rpx solid currentColor; border-left: 2rpx solid currentColor; transform: rotate(45deg); }
.gesture-mark.downward { margin-top: -5rpx; transform: rotate(225deg); }
.action-area { flex: none; padding: 28rpx 10rpx 0; }
.status-copy { min-height: 110rpx; text-align: center; }
.status-title { display: block; color: var(--ui-text); font-size: 31rpx; font-weight: 600; line-height: 1.5; letter-spacing: 1rpx; }
.status-hint { display: block; margin-top: 8rpx; color: var(--ui-secondary); font-size: 23rpx; line-height: 1.6; }
.shake-button {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 18rpx;
  width: 100%;
  height: 104rpx;
  margin: 0;
  padding: 0 32rpx;
  border: 1rpx solid rgba(255, 255, 255, 0.5);
  border-radius: 30rpx;
  color: #fffdf4;
  background: linear-gradient(120deg, #45785b, var(--ui-primary) 68%, #204d3a);
  box-shadow: inset 0 2rpx 0 rgba(255, 255, 255, 0.22), 0 12rpx 26rpx rgba(34, 84, 53, 0.17);
  font-size: 31rpx;
  font-weight: 600;
  line-height: 1.4;
  letter-spacing: 3rpx;
  transition: transform 150ms ease, opacity 150ms ease;
}
.button-arrow { position: absolute; right: 32rpx; font-size: 33rpx; font-weight: 400; opacity: 0.7; }
.roll-icon { position: relative; width: 34rpx; height: 34rpx; border: 2rpx solid rgba(255, 253, 244, 0.85); border-radius: 9rpx; transform: rotate(-12deg); }
.roll-pip { position: absolute; width: 5rpx; height: 5rpx; border-radius: 50%; background: #fffdf4; }
.pip-top { top: 5rpx; left: 5rpx; }
.pip-center { top: 12rpx; left: 12rpx; }
.pip-bottom { right: 5rpx; bottom: 5rpx; }
.shake-button.is-shaking { opacity: 0.75; }
.is-shaking .roll-icon { animation: status-pulse 450ms ease-in-out infinite alternate; }
.shake-button:active, .settings-button:active { transform: scale(0.98); }
.settings-button[disabled] { opacity: 0.45; }
.footer-tip { display: block; margin-top: 24rpx; color: var(--ui-muted); font-size: 21rpx; line-height: 1.5; text-align: center; }
.settings-button::after, .room-pill::after, .shake-button::after, .count-option::after, .skin-option::after { border: 0; }
.settings-preview { display: flex; align-items: center; gap: 24rpx; min-height: 200rpx; margin: 0 0 28rpx; padding: 18rpx 24rpx; border: 1rpx solid var(--ui-glass-edge); border-radius: 28rpx; background: linear-gradient(135deg, #edf3e7, #f7f9f0); }
.preview-art { display: flex; flex: none; align-items: center; justify-content: center; width: 210rpx; height: 190rpx; }
.preview-copy { min-width: 0; }
.preview-eyebrow { display: block; color: var(--ui-secondary); font-size: 21rpx; letter-spacing: 2rpx; }
.preview-name { display: block; margin: 10rpx 0; color: var(--ui-primary-dark); font-size: 38rpx; font-weight: 600; }
.preview-caption { display: block; color: var(--ui-secondary); font-size: 22rpx; line-height: 1.5; }
.settings-section-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 16rpx; }
.settings-label { color: var(--ui-text); font-size: 26rpx; font-weight: 600; }
.settings-section-note { color: var(--ui-muted); font-size: 21rpx; }
.count-grid { display: flex; gap: 12rpx; margin-bottom: 30rpx; }
.count-option { display: flex; flex: 1; align-items: center; justify-content: center; min-width: 0; height: 80rpx; margin: 0; padding: 0; border: 1rpx solid var(--ui-border); border-radius: 22rpx; color: var(--ui-secondary); background: rgba(242, 246, 238, 0.8); font-size: 31rpx; line-height: 1; }
.count-option.active { border-color: var(--ui-primary); color: #fff; background: var(--ui-primary); box-shadow: inset 0 2rpx 0 rgba(255, 255, 255, 0.16), 0 6rpx 12rpx rgba(28, 89, 69, 0.12); }
.skin-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 12rpx; margin-bottom: 22rpx; }
.skin-option { position: relative; display: flex; flex-direction: column; align-items: center; gap: 12rpx; min-width: 0; margin: 0; padding: 18rpx 4rpx; border: 2rpx solid var(--ui-border); border-radius: 24rpx; background: #f4f7ef; line-height: 1.4; }
.skin-option.active { border-color: var(--ui-primary); background: var(--ui-primary-soft); }
.skin-art { display: flex; align-items: center; justify-content: center; width: 100%; height: 94rpx; }
.skin-name { color: var(--ui-secondary); font-size: 23rpx; }
.skin-option.active .skin-name { color: var(--ui-primary); font-weight: 600; }
.selection-check { position: absolute; top: 6rpx; right: 6rpx; display: flex; align-items: center; justify-content: center; width: 25rpx; height: 25rpx; border-radius: 50%; color: #fff; background: var(--ui-primary); font-size: 17rpx; line-height: 1; }
.settings-note { display: block; margin-bottom: 22rpx; color: var(--ui-secondary); font-size: 22rpx; line-height: 1.6; }
.settings-done { padding-bottom: 4rpx; }
@keyframes status-pulse { from { opacity: 0.35; } to { opacity: 1; } }
@keyframes rattle-ring {
  0% { opacity: 0; transform: translate(-50%, -50%) scale(0.72); }
  25% { opacity: 0.65; }
  100% { opacity: 0; transform: translate(-50%, -50%) scale(1.1); }
}
@media (prefers-reduced-motion: reduce) {
  .sound-ring, .status-badge.rolling .status-dot, .is-shaking .roll-icon { animation: none; }
  .cup-drag.settling, .dice-layer, .cup-shadow, .shake-button, .settings-button { transition: none; }
}
</style>
