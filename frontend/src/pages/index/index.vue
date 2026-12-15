<template>
  <UiPage active-tab="home">
    <view class="brand">
      <view class="brand-mark">集</view>
      <text>麟州集</text>
    </view>
    <view class="intro">
      <text class="eyebrow">神木人的聚会工具箱</text>
      <text class="headline">好朋友，常聚一桌。</text>
      <text class="subtitle">人情归人情，酒账和分数都记得清。</text>
    </view>
    <UiEmpty v-if="loading" title="正在准备你的聚会工具…" />
    <UiEmpty v-else-if="loadError" title="暂时没连上" :description="loadError">
      <UiButton @click="loadModules">重新加载</UiButton>
    </UiEmpty>
    <template v-else>
      <view v-if="featureModules.length" class="feature-picker">
        <view
          class="feature-stack"
          :class="{ 'has-next': featureModules.length > 1, dragging: dragging }"
          @touchstart="onStackTouchStart"
          @touchmove.stop.prevent="onStackTouchMove"
          @touchend="onStackTouchEnd"
          @touchcancel="resetDrag"
          @wheel.prevent="onStackWheel"
        >
            <view
              v-for="(module, index) in featureModules"
              :key="module.id"
              class="feature-stack-card"
              :class="{ active: featureIndex === index }"
              :style="stackStyle(index)"
            >
              <UiFeatureCard
                :title="module.id === 'drink' ? '喝酒记分' : '麻将记账'"
                :eyebrow="module.id === 'drink' ? '好友相聚，轻松开局' : '好友围坐，好牌开场'"
                :description="module.id === 'drink' ? '每个人的酒账，一眼就明白。' : '输赢记得清，打牌更尽兴。'"
                :action-text="module.id === 'drink' ? '开一场酒局' : '开一桌麻将'"
                :note="module.id === 'drink' ? '手动添加成员，或分享给好友加入' : '邀请好友入桌，每一笔输赢都有记录'"
                :tone="module.id === 'drink' ? 'forest' : 'sage'"
                :focused="featureIndex === index"
                :preview="featureIndex !== index"
                :disabled="!module.enabled"
                @click="selectFeature(index, module)"
              >
                <template #art>
                  <view v-if="module.id === 'drink'" class="glass-art">
                    <view class="glass"><view class="glass-liquid" /><view class="glass-line" /></view>
                    <view class="glass-stem" /><view class="glass-foot" /><view class="glass-spark">＋</view>
                  </view>
                  <view v-else class="mahjong-art">
                    <view class="tile-back" />
                    <view class="tile-front">
                      <view class="tile-line" /><text>發</text>
                      <view class="tile-dots"><view /><view /><view /></view>
                    </view>
                    <view class="tile-spark">＋</view>
                  </view>
                </template>
              </UiFeatureCard>
            </view>
        </view>
        <view v-if="featureModules.length > 1" class="feature-navigation">
          <button
            v-for="(module, index) in featureModules"
            :key="module.id"
            class="feature-choice"
            :class="{ active: featureIndex === index }"
            :aria-label="module.name"
            @click="featureIndex = index"
          >
            <view class="feature-dot-indicator" />
          </button>
          <text class="feature-hint">上下滑动切换</text>
        </view>
      </view>
      <template v-if="otherModules.length">
        <view class="section-head"><text>更多聚会方式</text></view>
        <view class="tool-grid">
          <UiCard
            v-for="m in otherModules"
            :key="m.id"
            class="tool-card"
            @click="openModule(m)"
          >
            <text class="tool-title">{{ m.name }}</text>
            <text class="tool-description">
              {{ m.enabled ? (m.id === 'wheel' ? '转一下，选今天吃什么' : '和好友一起玩') : '敬请期待' }}
            </text>
            <text class="tool-link">
              {{ m.enabled ? (m.id === 'wheel' ? '去转盘 ↗' : '去开局 ↗') : '即将开放' }}
            </text>
          </UiCard>
        </view>
      </template>
    </template>
    <!-- 微信已下线静默授权头像昵称，未完善资料时进入小程序即引导填写一次 -->
    <ProfileSheet v-if="editingProfile" @close="editingProfile = false" @saved="editingProfile = false" />
  </UiPage>
</template>

<script setup lang="ts">
import { onShow } from '@dcloudio/uni-app'
import { computed, ref } from 'vue'
import UiPage from '@/components/ui/ui-page.vue'
import UiCard from '@/components/ui/ui-card.vue'
import UiButton from '@/components/ui/ui-button.vue'
import UiFeatureCard from '@/components/ui/ui-feature-card.vue'
import UiEmpty from '@/components/ui/ui-empty.vue'
import ProfileSheet from '@/modules/auth/components/profile-sheet.vue'
import { http } from '@/api/request'
import { useAuth } from '@/store/auth'
import type { ModuleInfo } from '@/types/api'

const modules = ref<ModuleInfo[]>([])
const loading = ref(true)
const loadError = ref('')
const editingProfile = ref(false)
const { ensureLogin, state: authState } = useAuth()
// 每次冷启动只自动引导一次；用户关掉弹层后本次运行不再打扰，仍可去「我的」页补资料。
let profilePromptChecked = false
const featureModules = computed(() =>
  ['drink', 'mahjong'].flatMap((id) => modules.value.filter((module) => module.id === id)),
)
const featureIndex = ref(0)
const dragging = ref(false)
const dragOffset = ref(0)
let touchStart: { x: number; y: number } | null = null
let suppressClickUntil = 0
let wheelAt = 0
const otherModules = computed(() =>
  modules.value.filter((m) => m.id !== 'drink' && m.id !== 'mahjong'),
)
const MODULE_ENTRY: Record<string, string> = {
  drink: '/pages/room/join',
  mahjong: '/pages/mahjong/index',
  wheel: '/modules/wheel/pages/index',
}

async function loadModules() {
  loading.value = true
  loadError.value = ''
  try {
    modules.value = (
      await http.get<{ modules: ModuleInfo[] }>('/modules')
    ).modules
  } catch (e) {
    loadError.value = (e as Error).message
  } finally {
    loading.value = false
  }
}
async function openModule(m: ModuleInfo) {
  if (!m.enabled) return
  try {
    await ensureLogin()
    const entry = MODULE_ENTRY[m.id]
    if (!entry) {
      uni.showToast({ icon: 'none', title: '这个玩法还在准备中' })
      return
    }
    uni.navigateTo({ url: entry })
  } catch (e) {
    uni.showToast({ icon: 'none', title: (e as Error).message })
  }
}
function selectFeature(index: number, module: ModuleInfo) {
  if (Date.now() < suppressClickUntil) return
  if (featureIndex.value !== index) {
    featureIndex.value = index
    return
  }
  void openModule(module)
}
function stackStyle(index: number) {
  const count = featureModules.value.length
  const depth = (index - featureIndex.value + count) % count
  if (depth === 0) {
    return {
      zIndex: count + 1,
      opacity: 1,
      transform: `translateY(${dragOffset.value}px) scale(1)`,
    }
  }
  return {
    zIndex: count - depth,
    opacity: Math.max(0.6, 0.9 - (depth - 1) * 0.12),
  }
}

function changeFeature(direction: number) {
  const count = featureModules.value.length
  if (count < 2) return
  featureIndex.value = (featureIndex.value + direction + count) % count
}

type StackTouch = { clientX: number; clientY: number }
function onStackTouchStart(event: Event) {
  const touch = (event as unknown as { touches?: StackTouch[] }).touches?.[0]
  if (!touch || featureModules.value.length < 2) return
  touchStart = { x: touch.clientX, y: touch.clientY }
  dragging.value = true
}

function onStackTouchMove(event: Event) {
  const touch = (event as unknown as { touches?: StackTouch[] }).touches?.[0]
  if (!touchStart || !touch) return
  // 随手指轻移当前卡片，保留后面一张的露出部分。
  const delta = touch.clientY - touchStart.y
  dragOffset.value = Math.max(-48, Math.min(48, delta * 0.3))
}

function onStackTouchEnd(event: Event) {
  const touch = (event as unknown as { changedTouches?: StackTouch[] }).changedTouches?.[0]
  if (touchStart && touch) {
    const x = touch.clientX - touchStart.x
    const y = touch.clientY - touchStart.y
    if (Math.max(Math.abs(x), Math.abs(y)) >= 40) {
      const delta = Math.abs(y) >= Math.abs(x) ? y : x
      changeFeature(delta < 0 ? 1 : -1)
      // 拖动后微信/H5 可能补发 click，不能误进入房间。
      suppressClickUntil = Date.now() + 450
    }
  }
  resetDrag()
}

function resetDrag() {
  touchStart = null
  dragging.value = false
  dragOffset.value = 0
}

function onStackWheel(event: Event) {
  const delta = (event as WheelEvent).deltaY
  if (Math.abs(delta) < 8 || Date.now() - wheelAt < 450) return
  wheelAt = Date.now()
  changeFeature(delta > 0 ? 1 : -1)
}
// 微信 2022 年后不再允许静默获取头像昵称，只能用 chooseAvatar + nickname 输入框，
// 因此「进入即获取」落地为：静默 wx.login 建号后，资料未完善则自动弹出补全弹层。
async function promptProfileIfIncomplete() {
  if (profilePromptChecked) return
  profilePromptChecked = true
  try {
    await ensureLogin()
    if (authState.user && !authState.user.profileCompleted) {
      editingProfile.value = true
    }
  } catch {
    // 网络异常时不阻断首页浏览，用户可在「我的」页手动登录补资料
  }
}

onShow(() => {
  uni.hideTabBar({ animation: false })
  if (!modules.value.length) void loadModules()
  void promptProfileIfIncomplete()
})
</script>

<style scoped>
.brand {
  display: flex;
  align-items: center;
  gap: 16rpx;
  font-size: 32rpx;
  font-weight: 650;
  letter-spacing: 2rpx;
}
.brand-mark {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 62rpx;
  height: 62rpx;
  color: #fff;
  font-size: 34rpx;
  background: linear-gradient(145deg, #528b6a, #1c5945);
  border: 1px solid rgba(255, 255, 255, 0.68);
  box-shadow: inset 0 2rpx 0 rgba(255, 255, 255, 0.42), 0 6rpx 16rpx rgba(32, 81, 50, 0.1);
  border-radius: 22rpx;
}
.intro {
  margin: 42rpx 0 34rpx;
}
.eyebrow {
  display: block;
  color: var(--ui-secondary);
  font-size: 24rpx;
}
.headline {
  display: block;
  margin-top: 14rpx;
  font-size: 48rpx;
  line-height: 1.5;
  letter-spacing: -1rpx;
  font-weight: 700;
}
.subtitle {
  display: block;
  margin-top: 12rpx;
  color: var(--ui-secondary);
  font-size: 26rpx;
  line-height: 1.7;
}
.feature-stack {
  position: relative;
  display: grid;
  padding: 8rpx 0 30rpx;
  touch-action: none;
}
.feature-stack.has-next {
  padding-top: 104rpx;
}
.feature-stack-card {
  position: relative;
  grid-area: 1 / 1;
  min-width: 0;
  transform: translate(10rpx, -84rpx) rotate(1deg) scale(0.94);
  transform-origin: top center;
  transition: transform 320ms cubic-bezier(0.22, 1, 0.36, 1), opacity 240ms ease;
}
.dragging .feature-stack-card.active {
  transition: none;
}
.feature-navigation {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: 20rpx;
  margin: 4rpx 0 28rpx;
}
.feature-choice {
  display: flex;
  align-items: center;
  margin: 0;
  padding: 12rpx 8rpx;
  min-width: 44rpx;
  min-height: 44rpx;
  justify-content: center;
  background: transparent;
  color: var(--ui-muted);
  font-size: 24rpx;
  line-height: 1.6;
}
.feature-choice::after { border: 0; }
.feature-choice.active { color: var(--ui-primary); font-weight: 600; }
.feature-dot-indicator {
  width: 10rpx;
  height: 10rpx;
  border-radius: 50%;
  background: currentColor;
  transition: width 240ms ease;
}
.active .feature-dot-indicator { width: 26rpx; border-radius: 10rpx; }
.feature-hint { color: var(--ui-muted); font-size: 22rpx; }
.glass-art {
  position: relative;
  width: 146rpx;
  padding: 0 10rpx;
  transform: rotate(12deg);
}
.glass {
  position: relative;
  width: 112rpx;
  height: 120rpx;
  margin: 0 auto;
  overflow: hidden;
  border: 4rpx solid #bfd5c5;
  border-top: 6rpx solid #e4f0d8;
  border-radius: 8rpx 8rpx 46rpx 46rpx;
}
.glass-liquid {
  position: absolute;
  left: 6rpx;
  right: 6rpx;
  bottom: 6rpx;
  height: 68rpx;
  border-radius: 0 0 36rpx 36rpx;
  background: #c5dfa9;
}
.glass-line {
  position: absolute;
  left: 20rpx;
  top: 18rpx;
  width: 7rpx;
  height: 58rpx;
  border-radius: 7rpx;
  background: rgba(255, 255, 255, 0.5);
}
.glass-stem {
  width: 4rpx;
  height: 32rpx;
  margin: 0 auto;
  background: #bfd5c5;
}
.glass-foot {
  width: 62rpx;
  height: 4rpx;
  margin: 0 auto;
  border-radius: 4rpx;
  background: #bfd5c5;
}
.glass-spark {
  position: absolute;
  top: -16rpx;
  right: -8rpx;
  color: #c5dfa9;
  font-size: 40rpx;
}
.mahjong-art {
  position: relative;
  width: 146rpx;
  height: 176rpx;
}
.tile-back,
.tile-front {
  position: absolute;
  width: 106rpx;
  height: 142rpx;
  border-radius: 18rpx;
}
.tile-back {
  top: 12rpx;
  left: 6rpx;
  transform: rotate(-15deg);
  background: #38664e;
  border: 3rpx solid #71947a;
  box-shadow: 0 7rpx 0 #244c38;
}
.tile-front {
  top: 22rpx;
  left: 32rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  transform: rotate(10deg);
  background: #fffefa;
  border: 2rpx solid #d7e2ce;
  box-shadow:
    0 7rpx 0 #d6e1cc,
    0 16rpx 24rpx rgba(40, 72, 45, 0.12);
}
.tile-front text {
  color: #376d4a;
  font-family: 'Songti SC', 'STSong', serif;
  font-size: 62rpx;
  font-weight: 600;
  line-height: 1.2;
}
.tile-line {
  position: absolute;
  top: 10rpx;
  left: 10rpx;
  right: 10rpx;
  height: 3rpx;
  border-radius: 3rpx;
  background: #eef1e8;
}
.tile-dots {
  display: flex;
  gap: 7rpx;
  margin-top: 12rpx;
}
.tile-dots view {
  width: 6rpx;
  height: 6rpx;
  border-radius: 50%;
  background: #9db58c;
}
.tile-spark {
  position: absolute;
  top: -10rpx;
  right: -6rpx;
  color: #8ba778;
  font-size: 36rpx;
}
.section-head {
  margin: 40rpx 0 22rpx;
  font-size: 32rpx;
  font-weight: 650;
}
.tool-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 20rpx;
}
.tool-card {
  flex: 0 0 calc(50% - 10rpx);
  min-width: 0;
  padding: 28rpx 24rpx;
}
.tool-title {
  display: block;
  font-size: 30rpx;
  font-weight: 650;
}
.tool-description {
  display: block;
  margin-top: 12rpx;
  color: var(--ui-secondary);
  font-size: 23rpx;
  line-height: 1.6;
}
.tool-link {
  display: block;
  margin-top: 28rpx;
  color: var(--ui-primary);
  font-size: 24rpx;
  font-weight: 600;
}
</style>
