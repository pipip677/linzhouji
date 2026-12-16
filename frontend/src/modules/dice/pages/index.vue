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
      <view class="halo" />
      <view class="cup" :class="[`skin-${skin}`, { shaking, lifted: diceVisible }]">
        <view class="cup-band">
          <view class="cup-emblem" />
        </view>
        <view class="cup-shine" />
        <view class="cup-glow" />
      </view>

      <view class="dice-row" :class="{ visible: diceVisible }">
        <view
          v-for="(value, index) in values"
          :key="index"
          class="die"
          :style="{ transform: `rotate(${tilts[index % tilts.length]}deg)` }"
        >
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

    <view class="result-line" aria-live="polite">
      <text v-if="shaking">骰盅摇动中…</text>
      <text v-else-if="diceVisible">{{ diceCount }} 颗已落定，看完记得盖好</text>
      <text v-else-if="revealed">已盖好，点「看骰」只有你自己能看</text>
      <text v-else>盅已备好，摇一把</text>
    </view>

    <view class="controls">
      <view class="side-control">
        <button
          class="round-button"
          :disabled="!revealed || shaking"
          :aria-label="covered ? '看骰子' : '盖好骰子'"
          @click="toggleCover"
        >{{ covered ? '看' : '盖' }}</button>
        <text class="control-label">{{ covered ? '看骰' : '盖好' }}</text>
      </view>

      <button class="shake-button" :disabled="shaking" @click="roll">
        <text class="shake-text">{{ shaking ? '…' : revealed ? '再摇' : '摇' }}</text>
      </button>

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

    <text class="footer-tip">每人一部手机，摇完盖好，再轮流叫点</text>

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
      <text class="settings-note">切换骰子数量会收起当前点数，需要重新摇。</text>
      <UiButton @click="applySettings">完成</UiButton>
    </UiSheet>
  </view>
</template>

<script setup lang="ts">
import { onLoad, onUnload } from '@dcloudio/uni-app'
import { computed, ref } from 'vue'
import UiButton from '@/components/ui/ui-button.vue'
import UiSheet from '@/components/ui/ui-sheet.vue'
import {
  CUP_SKINS,
  DICE_COUNT_KEY,
  DICE_SKIN_KEY,
  MAX_DICE_COUNT,
  hasPip,
  isRedPips,
  normalizeCupSkin,
  normalizeDiceCount,
  rollDice,
  type CupSkin,
} from '../dice'

const maxCount = MAX_DICE_COUNT
const tilts = [-12, 7, -4, 11, -8, 5]

const diceCount = ref(5)
const draftCount = ref(5)
const skin = ref<CupSkin>('gold')
const draftSkin = ref<CupSkin>('gold')
const values = ref<number[]>([])
const shaking = ref(false)
const revealed = ref(false)
const covered = ref(false)
const showSettings = ref(false)
const roomCode = ref('')
let shakeTimer: ReturnType<typeof setTimeout> | undefined

const diceVisible = computed(() => revealed.value && !covered.value && !shaking.value)

function resetRoll() {
  values.value = []
  revealed.value = false
  covered.value = false
}

function roll() {
  if (shaking.value) return
  if (shakeTimer) clearTimeout(shakeTimer)
  shaking.value = true
  revealed.value = false
  covered.value = false
  shakeTimer = setTimeout(() => {
    values.value = rollDice(diceCount.value)
    shaking.value = false
    revealed.value = true
    covered.value = false
    try {
      uni.vibrateShort({})
    } catch {
      // 不支持震动的平台静默忽略
    }
  }, 850)
}

function toggleCover() {
  if (!revealed.value || shaking.value) return
  covered.value = !covered.value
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
  diceCount.value = normalizeDiceCount(uni.getStorageSync(DICE_COUNT_KEY))
  draftCount.value = diceCount.value
  skin.value = normalizeCupSkin(uni.getStorageSync(DICE_SKIN_KEY))
  draftSkin.value = skin.value
  const room = String(query?.room ?? '').trim().toUpperCase()
  if (room) roomCode.value = room.slice(0, 12)
})

onUnload(() => {
  if (shakeTimer) clearTimeout(shakeTimer)
})
</script>

<style scoped>
.dice-page {
  position: relative;
  display: flex;
  flex-direction: column;
  /* H5 的原生导航栏占据 --window-top；小程序里该变量为 0，避免整页高出一屏。 */
  min-height: calc(100vh - var(--window-top, 0px));
  padding: 26rpx 34rpx calc(34rpx + env(safe-area-inset-bottom));
  overflow: hidden;
  color: #f5eddc;
  background:
    radial-gradient(ellipse at 50% 28%, rgba(40, 55, 96, 0.72), transparent 58%),
    linear-gradient(168deg, #10172e 0%, #0a0f21 52%, #070b18 100%);
}
.ambient {
  position: absolute;
  border-radius: 50%;
  pointer-events: none;
  filter: blur(2rpx);
}
.ambient-one {
  top: 180rpx;
  right: -150rpx;
  width: 360rpx;
  height: 360rpx;
  background: radial-gradient(circle, rgba(214, 173, 83, 0.1), transparent 68%);
}
.ambient-two {
  bottom: 40rpx;
  left: -170rpx;
  width: 420rpx;
  height: 420rpx;
  background: radial-gradient(circle, rgba(53, 103, 88, 0.16), transparent 70%);
}
.topline {
  position: relative;
  z-index: 2;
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
.room-pill::after { border: 0; }
.room-dot {
  width: 10rpx;
  height: 10rpx;
  border-radius: 50%;
  background: #7fc79a;
  box-shadow: 0 0 10rpx rgba(127, 199, 154, 0.8);
}
.room-name { letter-spacing: 1rpx; }
.room-back {
  margin-left: 6rpx;
  color: #d6b873;
}
.table {
  position: relative;
  display: flex;
  flex: 1;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 560rpx;
  padding: 36rpx 0 20rpx;
}
.halo {
  position: absolute;
  top: 50%;
  left: 50%;
  width: 620rpx;
  height: 620rpx;
  transform: translate(-50%, -50%);
  border-radius: 50%;
  background: radial-gradient(circle, rgba(226, 185, 96, 0.16), transparent 64%);
  pointer-events: none;
}

/* ---------- 骰盅：CSS 绘制的金属杯身，四款皮肤只换变量 ---------- */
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

.cup {
  position: relative;
  z-index: 3;
  width: 330rpx;
  height: 356rpx;
  border-radius: 30rpx 30rpx 54rpx 54rpx / 22rpx 22rpx 36rpx 36rpx;
  background:
    linear-gradient(90deg, rgba(30, 17, 3, 0.6) 0%, transparent 17%, var(--cup-shine) 35%, rgba(255, 255, 255, 0.05) 47%, transparent 63%, rgba(24, 13, 2, 0.26) 84%, rgba(20, 10, 2, 0.6) 100%),
    linear-gradient(180deg, var(--cup-light) 0%, var(--cup-mid) 17%, var(--cup-mid) 62%, var(--cup-dark) 88%, var(--cup-deep) 100%);
  box-shadow:
    inset 0 10rpx 14rpx rgba(255, 248, 214, 0.42),
    inset 0 -24rpx 34rpx rgba(35, 19, 2, 0.42),
    inset 3rpx 0 8rpx rgba(255, 255, 255, 0.16),
    inset -4rpx 0 10rpx rgba(0, 0, 0, 0.28),
    0 30rpx 48rpx rgba(0, 0, 0, 0.5);
  transition: transform 520ms cubic-bezier(0.22, 1, 0.36, 1);
}
/* 椭圆杯口：深色内壁 + 金属包边 */
.cup::before {
  position: absolute;
  top: -24rpx;
  left: -6rpx;
  right: -6rpx;
  height: 64rpx;
  border: 2rpx solid rgba(255, 246, 214, 0.58);
  border-radius: 50%;
  background: radial-gradient(ellipse at 50% 44%,
    var(--rim-inner) 0%,
    var(--rim-inner) 40%,
    rgba(0, 0, 0, 0.32) 42%,
    var(--cup-light) 49%,
    var(--cup-mid) 64%,
    var(--cup-dark) 82%,
    var(--cup-deep) 100%);
  box-shadow:
    0 6rpx 12rpx rgba(0, 0, 0, 0.42),
    inset 0 5rpx 9rpx rgba(255, 246, 208, 0.32);
  content: '';
}
/* 杯底弧面与落地阴影 */
.cup::after {
  position: absolute;
  bottom: -15rpx;
  left: 12rpx;
  right: 12rpx;
  z-index: -1;
  height: 42rpx;
  border-radius: 50%;
  background: linear-gradient(180deg, var(--cup-dark), var(--cup-deep));
  box-shadow: 0 22rpx 30rpx rgba(0, 0, 0, 0.46);
  content: '';
}
.cup-band {
  position: absolute;
  top: 148rpx;
  left: 0;
  right: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  height: 68rpx;
  background: linear-gradient(180deg, var(--band-a) 0%, var(--band-b) 46%, var(--band-c) 100%);
  border-top: 1rpx solid rgba(255, 255, 255, 0.16);
  border-bottom: 1rpx solid rgba(0, 0, 0, 0.5);
  box-shadow: 0 5rpx 10rpx rgba(0, 0, 0, 0.36), inset 0 2rpx 3rpx rgba(255, 255, 255, 0.14);
}
.cup-emblem {
  width: 18rpx;
  height: 18rpx;
  border: 2rpx solid var(--emblem);
  border-radius: 3rpx;
  transform: rotate(45deg);
  box-shadow: 0 0 12rpx rgba(240, 210, 140, 0.35);
}
.cup-shine {
  position: absolute;
  top: 46rpx;
  left: 50rpx;
  width: 38rpx;
  height: 214rpx;
  border-radius: 50%;
  background: linear-gradient(180deg, var(--cup-shine), transparent 84%);
  transform: rotate(3deg);
  pointer-events: none;
}
.cup-glow {
  position: absolute;
  top: 76rpx;
  right: 42rpx;
  width: 12rpx;
  height: 168rpx;
  border-radius: 50%;
  background: linear-gradient(180deg, transparent, rgba(255, 255, 255, 0.2) 45%, transparent);
  pointer-events: none;
}
.cup.lifted {
  transform: translateY(-46rpx) scale(0.9);
}
.cup.shaking {
  animation: cup-shake 850ms ease-in-out;
}
@keyframes cup-shake {
  0%, 100% { transform: translate(0, 0) rotate(0deg); }
  14% { transform: translate(-28rpx, -18rpx) rotate(-9deg); }
  28% { transform: translate(26rpx, 4rpx) rotate(8deg); }
  42% { transform: translate(-22rpx, -10rpx) rotate(-7deg); }
  56% { transform: translate(24rpx, 8rpx) rotate(6deg); }
  70% { transform: translate(-16rpx, -4rpx) rotate(-4deg); }
  84% { transform: translate(12rpx, 2rpx) rotate(3deg); }
}
.dice-row {
  position: relative;
  z-index: 2;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 14rpx;
  min-height: 92rpx;
  margin-top: 34rpx;
  opacity: 0;
  transform: translateY(24rpx) scale(0.82);
  transition: opacity 260ms ease, transform 360ms cubic-bezier(0.22, 1, 0.36, 1);
  pointer-events: none;
}
.dice-row.visible {
  opacity: 1;
  transform: translateY(0) scale(1);
}
.die {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  grid-template-rows: repeat(3, 1fr);
  width: 88rpx;
  height: 88rpx;
  padding: 9rpx;
  border-radius: 17rpx;
  background: linear-gradient(145deg, #ffffff 0%, #f4f2e9 58%, #dcd9cc 100%);
  box-shadow:
    inset 0 2rpx 3rpx rgba(255, 255, 255, 0.95),
    inset 0 -3rpx 5rpx rgba(116, 110, 91, 0.22),
    0 12rpx 20rpx rgba(0, 0, 0, 0.4);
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
  background: #23428e;
  box-shadow: inset 0 1rpx 2rpx rgba(0, 0, 0, 0.42);
}
.pip.red {
  background: #d13b40;
}
.pip.large {
  width: 21rpx;
  height: 21rpx;
}
.result-line {
  position: relative;
  z-index: 2;
  min-height: 66rpx;
  color: rgba(235, 222, 193, 0.72);
  font-size: 24rpx;
  line-height: 1.5;
  text-align: center;
}
.controls {
  position: relative;
  z-index: 2;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 86rpx;
  padding: 12rpx 0 10rpx;
}
.side-control {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12rpx;
}
.round-button {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 94rpx;
  height: 94rpx;
  margin: 0;
  padding: 0;
  border: 2rpx solid rgba(224, 201, 143, 0.34);
  border-radius: 50%;
  color: #e6d3a4;
  background: rgba(255, 255, 255, 0.045);
  box-shadow: inset 0 2rpx 8rpx rgba(255, 255, 255, 0.05);
  font-size: 34rpx;
  line-height: 1;
}
.round-button::after,
.shake-button::after,
.count-option::after { border: 0; }
.round-button[disabled] {
  opacity: 0.32;
}
.control-label {
  color: rgba(226, 211, 177, 0.6);
  font-size: 21rpx;
}
.shake-button {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 166rpx;
  height: 166rpx;
  margin: 0;
  padding: 0;
  border: 7rpx solid rgba(226, 226, 216, 0.82);
  border-radius: 50%;
  background: radial-gradient(circle at 36% 28%, #ff8a76 0%, #df2c3d 38%, #b31228 68%, #7e0b1c 100%);
  box-shadow:
    0 0 0 5rpx rgba(120, 124, 126, 0.5),
    0 18rpx 34rpx rgba(0, 0, 0, 0.52),
    inset 0 8rpx 16rpx rgba(255, 190, 170, 0.35),
    inset 0 -12rpx 20rpx rgba(80, 0, 12, 0.45);
}
.shake-button[disabled] {
  opacity: 0.82;
}
.shake-text {
  color: #fff4e8;
  font-size: 54rpx;
  font-weight: 800;
  line-height: 1;
  text-shadow: 0 4rpx 8rpx rgba(92, 0, 12, 0.5);
}
.footer-tip {
  position: relative;
  z-index: 2;
  margin-top: 22rpx;
  color: rgba(214, 198, 164, 0.42);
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
  left: -2rpx;
  right: -2rpx;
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
  left: 0;
  right: 0;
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
