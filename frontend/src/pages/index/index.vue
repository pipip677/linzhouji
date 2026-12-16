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
              v-for="(module, index) in featureCards"
              :key="module.id"
              class="feature-stack-card"
              :class="{ active: featureIndex === index }"
              :style="stackStyle(index)"
            >
              <UiFeatureCard
                :title="module.copy.title"
                :eyebrow="module.copy.eyebrow"
                :description="module.copy.description"
                :action-text="module.copy.actionText"
                :note="module.copy.note"
                :tone="module.copy.tone"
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
                  <view v-else-if="module.id === 'mahjong'" class="mahjong-art">
                    <view class="tile-back" />
                    <view class="tile-front">
                      <view class="tile-line" /><text>發</text>
                      <view class="tile-dots"><view /><view /><view /></view>
                    </view>
                    <view class="tile-spark">＋</view>
                  </view>
                  <view v-else class="dice-art">
                    <view class="dice-cup-mini"><view class="dice-cup-band" /></view>
                    <view class="mini-die mini-die-one" />
                    <view class="mini-die mini-die-two" />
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
          <view v-for="m in otherModules" :key="m.id" class="tool-cell">
            <UiCard class="tool-card" @click="openModule(m)">
              <text class="tool-title">{{ m.name }}</text>
              <text class="tool-description">
                {{ m.enabled ? toolDescription(m.id) : '敬请期待' }}
              </text>
              <text class="tool-link">
                {{ m.enabled ? toolAction(m.id) + ' ↗' : '即将开放' }}
              </text>
            </UiCard>
          </view>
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
  ['drink', 'mahjong', 'dice'].flatMap((id) => modules.value.filter((module) => module.id === id)),
)
interface FeatureCopy {
  title: string
  eyebrow: string
  description: string
  actionText: string
  note: string
  tone: 'forest' | 'sage'
}
const FEATURE_COPY: Record<string, FeatureCopy> = {
  drink: {
    title: '喝酒记分',
    eyebrow: '好友相聚，轻松开局',
    description: '每个人的酒账，一眼就明白。',
    actionText: '开一场酒局',
    note: '手动添加成员，或分享给好友加入',
    tone: 'forest',
  },
  mahjong: {
    title: '麻将记账',
    eyebrow: '好友围坐，好牌开场',
    description: '输赢记得清，打牌更尽兴。',
    actionText: '开一桌麻将',
    note: '邀请好友入桌，每一笔输赢都有记录',
    tone: 'sage',
  },
  dice: {
    title: '吹牛骰子',
    eyebrow: '酒桌标配，摇盅叫点',
    description: '每人摇自己的，盖好再开。',
    actionText: '摇一把骰子',
    note: '可选 1–6 颗，酒局内也能一键进入',
    tone: 'forest',
  },
}
const featureCards = computed(() =>
  featureModules.value.map((module) => ({
    ...module,
    copy: FEATURE_COPY[module.id] ?? {
      title: module.name,
      eyebrow: '好友相聚，轻松开局',
      description: '好玩的聚会玩法都在这里。',
      actionText: '立即体验',
      note: '',
      tone: 'forest' as const,
    },
  })),
)
const featureIndex = ref(0)
const dragging = ref(false)
const dragOffset = ref(0)
let touchStart: { x: number; y: number } | null = null
let suppressClickUntil = 0
let wheelAt = 0
// 主卡轮播展示三个主推玩法；骰子同时保留在下方全部玩法网格，方便直接找到。
const otherModules = computed(() =>
  modules.value.filter((m) => !['drink', 'mahjong'].includes(m.id)),
)
const TOOL_COPY: Record<string, { description: string; action: string }> = {
  wheel: { description: '转一下，选今天吃什么', action: '去转转盘' },
  dice: { description: '摇一把，酒桌叫点神器', action: '去摇骰子' },
}
function toolDescription(id: string): string {
  return TOOL_COPY[id]?.description ?? '和好友一起玩'
}
function toolAction(id: string): string {
  return TOOL_COPY[id]?.action ?? '去开局'
}
const MODULE_ENTRY: Record<string, string> = {
  drink: '/pages/room/join',
  mahjong: '/pages/mahjong/index',
  dice: '/modules/dice/pages/index',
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
.dice-art {
  position: relative;
  width: 146rpx;
  height: 176rpx;
}
.dice-cup-mini {
  position: absolute;
  top: 0;
  left: 30rpx;
  width: 88rpx;
  height: 96rpx;
  border-radius: 12rpx 12rpx 18rpx 18rpx;
  background: linear-gradient(90deg, #8a5c1d, #e7c46f 42%, #c59037 78%, #754a13);
  box-shadow: inset 0 3rpx 0 rgba(255, 240, 183, 0.7), 0 8rpx 14rpx rgba(0, 0, 0, 0.28);
  transform: rotate(5deg);
}
.dice-cup-mini::before {
  position: absolute;
  top: -6rpx;
  left: -3rpx;
  right: -3rpx;
  height: 18rpx;
  border-radius: 50%;
  background: linear-gradient(180deg, #f4df9c, #a97628);
  content: '';
}
.dice-cup-band {
  position: absolute;
  top: 40rpx;
  left: 0;
  right: 0;
  height: 20rpx;
  background: linear-gradient(180deg, #151a20, #3a3f45);
}
.mini-die {
  position: absolute;
  width: 64rpx;
  height: 64rpx;
  border-radius: 14rpx;
  background-color: #fffefa;
  background-image:
    radial-gradient(circle at 28% 28%, #24428e 0 5rpx, transparent 6rpx),
    radial-gradient(circle at 72% 28%, #24428e 0 5rpx, transparent 6rpx),
    radial-gradient(circle at 50% 50%, #d13b40 0 6rpx, transparent 7rpx),
    radial-gradient(circle at 28% 72%, #24428e 0 5rpx, transparent 6rpx),
    radial-gradient(circle at 72% 72%, #24428e 0 5rpx, transparent 6rpx);
  box-shadow: 0 8rpx 14rpx rgba(0, 0, 0, 0.3);
}
.mini-die-one {
  bottom: 4rpx;
  left: 10rpx;
  transform: rotate(-13deg);
}
.mini-die-two {
  right: 4rpx;
  bottom: 18rpx;
  transform: rotate(12deg) scale(0.92);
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
/* 尺寸放在普通 view 上：UiCard 是自定义组件，类会同时落到宿主与内层节点，
   直接给它 flex-basis + padding 会按 content-box 撑宽，导致两列换行。 */
.tool-cell {
  flex: 0 0 calc(50% - 10rpx);
  min-width: 0;
}
.tool-card {
  width: 100%;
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
