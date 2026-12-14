<template>
  <UiPage active-tab="home">
    <view class="brand-row">
      <view class="brand">
        <view class="brand-mark">集</view>
        <text>麟州集</text>
      </view>
      <UiAvatar
        :name="authState.user?.nickname || '我'"
        size="small"
        @click="goMine"
      />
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
      <UiCard
        v-if="drinkModule"
        tone="primary"
        class="drink-hero"
        @click="openModule(drinkModule)"
      >
        <view class="hero-top">
          <view class="hero-tag">
            <view class="live-dot" />
            <text>好友相聚，轻松开局</text>
          </view>
          <text class="hero-arrow">↗</text>
        </view>
        <view class="hero-main">
          <view>
            <text class="hero-title">喝酒记分</text>
            <text class="hero-description">每个人的酒账， 一眼就明白。</text>
          </view>
          <view class="glass-art">
            <view class="glass">
              <view class="glass-liquid" />
              <view class="glass-line" />
            </view>
            <view class="glass-stem" />
            <view class="glass-foot" />
            <view class="glass-spark">＋</view>
          </view>
        </view>
        <view class="hero-action">
          <text>{{ drinkModule.enabled ? '开一场酒局' : '即将开放' }}</text>
          <text>→</text>
        </view>
        <text class="hero-note">手动添加成员，或分享给好友加入</text>
      </UiCard>
      <view class="section-head">
        <text class="section-title">更多聚会方式</text>
        <text class="section-sub">选个喜欢的，开一桌</text>
      </view>
      <view class="tool-grid">
        <UiCard
          v-for="m in otherModules"
          :key="m.id"
          class="tool-card"
          @click="openModule(m)"
        >
          <view class="tool-icon" :class="{ mahjong: m.id === 'mahjong' }">
            <text>{{ m.id === 'mahjong' ? '中' : '集' }}</text>
          </view>
          <text class="tool-title">{{ m.name }}</text>
          <text class="tool-description">
            {{
              m.enabled
                ? m.id === 'mahjong'
                  ? '输赢有数，专心打牌'
                  : '和好友一起玩'
                : '敬请期待'
            }}
          </text>
          <text class="tool-link">
            {{ m.enabled ? '去开局 ↗' : '即将开放' }}
          </text>
        </UiCard>
        <UiCard class="tool-card" @click="goMine">
          <view class="tool-icon history-icon">
            <view />
            <view />
            <view />
          </view>
          <text class="tool-title">我的房间</text>
          <text class="tool-description">进行中的局，过去的记录</text>
          <text class="tool-link">去看看 ↗</text>
        </UiCard>
      </view>
    </template>
  </UiPage>
</template>
<script setup lang="ts">
import { onShow } from '@dcloudio/uni-app'
import { computed, ref } from 'vue'
import UiPage from '@/components/ui/ui-page.vue'
import UiCard from '@/components/ui/ui-card.vue'
import UiButton from '@/components/ui/ui-button.vue'
import UiAvatar from '@/components/ui/ui-avatar.vue'
import UiEmpty from '@/components/ui/ui-empty.vue'
import { http } from '@/api/request'
import { useAuth } from '@/store/auth'
import type { ModuleInfo } from '@/types/api'

const modules = ref<ModuleInfo[]>([])
const loading = ref(true)
const loadError = ref('')
const { ensureLogin, state: authState } = useAuth()
const drinkModule = computed(() => modules.value.find((m) => m.id === 'drink'))
const otherModules = computed(() =>
  modules.value.filter((m) => m.id !== 'drink'),
)
const MODULE_ENTRY: Record<string, string> = {
  drink: '/pages/room/join',
  mahjong: '/pages/mahjong/index',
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
function goMine() {
  uni.navigateTo({ url: '/pages/mine/index' })
}
onShow(() => {
  void loadModules()
})
</script>
<style scoped>
.brand-row,
.brand,
.hero-top,
.hero-action,
.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.brand {
  justify-content: flex-start;
  gap: 16rpx;
  font-size: 32rpx;
  font-weight: 650;
  letter-spacing: 2rpx;
}
.brand-mark {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 64rpx;
  height: 64rpx;
  color: #fff;
  font-size: 35rpx;
  background: var(--ui-primary);
  border-radius: 22rpx;
}
.intro {
  margin: 56rpx 0 36rpx;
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
.drink-hero {
  position: relative;
  overflow: hidden;
  padding: 36rpx;
}
.hero-tag {
  display: flex;
  align-items: center;
  gap: 12rpx;
  font-size: 23rpx;
  color: #c0d9cc;
}
.live-dot {
  width: 10rpx;
  height: 10rpx;
  border-radius: 50%;
  background: #b4d7a3;
}
.hero-arrow {
  font-size: 38rpx;
  color: #b5d0c0;
}
.hero-main {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20rpx;
  padding: 36rpx 0;
}
.hero-title {
  display: block;
  font-size: 52rpx;
  font-weight: 650;
}
.hero-description {
  display: block;
  margin-top: 16rpx;
  font-size: 28rpx;
  line-height: 1.7;
  color: #c0d9cc;
  white-space: pre-line;
}
.hero-action {
  padding: 24rpx 28rpx;
  color: var(--ui-primary-dark);
  background: #e4f0d8;
  border-radius: 22rpx;
  font-size: 29rpx;
  font-weight: 600;
}
.hero-note {
  display: block;
  margin-top: 20rpx;
  color: #b5d0c0;
  font-size: 23rpx;
  text-align: center;
}
.glass-art {
  position: relative;
  flex: 0 0 160rpx;
  padding: 0 10rpx;
  transform: rotate(12deg);
}
.glass {
  position: relative;
  width: 120rpx;
  height: 126rpx;
  margin: 0 auto;
  overflow: hidden;
  border: 4rpx solid #bfd5c5;
  border-top: 6rpx solid #e4f0d8;
  border-radius: 8rpx 8rpx 48rpx 48rpx;
}
.glass-liquid {
  position: absolute;
  left: 6rpx;
  right: 6rpx;
  bottom: 6rpx;
  height: 72rpx;
  border-radius: 0 0 38rpx 38rpx;
  background: #c5dfa9;
}
.glass-line {
  position: absolute;
  left: 20rpx;
  top: 18rpx;
  width: 7rpx;
  height: 62rpx;
  border-radius: 7rpx;
  background: rgba(255, 255, 255, 0.5);
}
.glass-stem {
  width: 4rpx;
  height: 36rpx;
  margin: 0 auto;
  background: #bfd5c5;
}
.glass-foot {
  width: 64rpx;
  height: 4rpx;
  margin: 0 auto;
  border-radius: 4rpx;
  background: #bfd5c5;
}
.glass-spark {
  position: absolute;
  top: -16rpx;
  right: -10rpx;
  color: #c5dfa9;
  font-size: 44rpx;
}
.section-head {
  margin: 44rpx 0 24rpx;
  flex-wrap: wrap;
  gap: 12rpx;
}
.section-title {
  font-size: 32rpx;
  font-weight: 650;
}
.section-sub {
  color: var(--ui-secondary);
  font-size: 23rpx;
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
.tool-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 76rpx;
  height: 76rpx;
  margin-bottom: 28rpx;
  border-radius: 24rpx;
  background: var(--ui-primary-soft);
  color: var(--ui-primary);
  font-size: 38rpx;
  font-weight: 650;
}
.mahjong {
  color: #ad6a35;
  background: var(--ui-warm-soft);
}
.history-icon {
  flex-direction: column;
  gap: 8rpx;
}
.history-icon view {
  width: 30rpx;
  height: 4rpx;
  border-radius: 4rpx;
  background: var(--ui-primary);
}
.history-icon view:last-child {
  width: 20rpx;
  margin-right: 10rpx;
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
.gentle-note {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12rpx;
  margin-top: 40rpx;
  color: var(--ui-muted);
  font-size: 22rpx;
}
.note-dot {
  width: 6rpx;
  height: 6rpx;
  border-radius: 50%;
  background: currentColor;
}
</style>
