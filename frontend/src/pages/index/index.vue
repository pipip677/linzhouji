<template>
  <view class="page">
    <view class="hero">
      <text class="hero-title">麟州集</text>
      <text class="hero-sub">神木人的聚会工具箱</text>
    </view>

    <view class="section-title">玩法模块</view>
    <view v-if="loading" class="hint">加载中…</view>
    <view v-else class="grid">
      <view
        v-for="m in modules"
        :key="m.id"
        class="module-card lz-card"
        :class="{ disabled: !m.enabled }"
        @click="openModule(m)"
      >
        <text class="module-name">{{ m.name }}</text>
        <text class="module-meta">{{ m.enabled ? 'v' + m.version : '敬请期待' }}</text>
      </view>
    </view>

    <view class="footer-link" @click="goMine">我的房间 →</view>
  </view>
</template>

<script setup lang="ts">
import { onShow } from '@dcloudio/uni-app'
import { ref } from 'vue'
import { http } from '@/api/request'
import { useAuth } from '@/store/auth'
import type { ModuleInfo } from '@/types/api'

const modules = ref<ModuleInfo[]>([])
const loading = ref(true)
const { ensureLogin } = useAuth()

async function loadModules() {
  loading.value = true
  try {
    const res = await http.get<{ modules: ModuleInfo[] }>('/modules')
    modules.value = res.modules
  } catch (e) {
    uni.showToast({ icon: 'none', title: (e as Error).message })
  } finally {
    loading.value = false
  }
}

// 各模块的前端入口路由，新增模块在此登记。
const MODULE_ENTRY: Record<string, string> = {
  drink: '/pages/room/join',
  mahjong: '/pages/mahjong/index',
}

async function openModule(m: ModuleInfo) {
  if (!m.enabled) return
  await ensureLogin()
  const entry = MODULE_ENTRY[m.id]
  if (!entry) {
    uni.showToast({ icon: 'none', title: '模块入口未配置' })
    return
  }
  uni.navigateTo({ url: entry })
}

function goMine() {
  uni.navigateTo({ url: '/pages/mine/index' })
}

onShow(() => {
  void loadModules()
})
</script>

<style scoped>
.page {
  padding: 40rpx 32rpx;
}
.hero {
  padding: 48rpx 8rpx 32rpx;
}
.hero-title {
  display: block;
  font-size: 60rpx;
  font-weight: 800;
  color: var(--lz-primary);
  letter-spacing: 4rpx;
}
.hero-sub {
  display: block;
  margin-top: 12rpx;
  color: var(--lz-text-sub);
  font-size: 28rpx;
}
.section-title {
  margin: 24rpx 8rpx;
  font-size: 30rpx;
  font-weight: 600;
  color: var(--lz-text);
}
.grid {
  display: flex;
  flex-wrap: wrap;
  gap: 24rpx;
}
.module-card {
  width: calc(50% - 12rpx);
  padding: 40rpx 28rpx;
}
.module-card.disabled {
  opacity: 0.5;
}
.module-name {
  display: block;
  font-size: 34rpx;
  font-weight: 700;
  color: var(--lz-text);
}
.module-meta {
  display: block;
  margin-top: 12rpx;
  font-size: 24rpx;
  color: var(--lz-text-muted);
}
.hint {
  color: var(--lz-text-muted);
  padding: 0 8rpx;
}
.footer-link {
  margin-top: 56rpx;
  text-align: center;
  color: var(--lz-primary);
  font-size: 28rpx;
  font-weight: 600;
}
</style>
