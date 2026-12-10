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
        class="module-card"
        :class="{ disabled: !m.enabled }"
        @click="openModule(m)"
      >
        <text class="module-name">{{ m.name }}</text>
        <text class="module-meta">{{ m.enabled ? 'v' + m.version : '敬请期待' }}</text>
      </view>
    </view>

    <view class="footer-link" @click="goMine">我的酒局 →</view>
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

async function openModule(m: ModuleInfo) {
  if (!m.enabled) return
  await ensureLogin()
  uni.navigateTo({ url: '/pages/room/join' })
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
  padding: 48rpx 0 32rpx;
}
.hero-title {
  display: block;
  font-size: 56rpx;
  font-weight: 700;
  color: #8b2e1f;
}
.hero-sub {
  display: block;
  margin-top: 12rpx;
  color: #7a6657;
  font-size: 28rpx;
}
.section-title {
  margin: 24rpx 0;
  font-size: 30rpx;
  font-weight: 600;
}
.grid {
  display: flex;
  flex-wrap: wrap;
  gap: 24rpx;
}
.module-card {
  width: calc(50% - 12rpx);
  background: #fff;
  border-radius: 20rpx;
  padding: 36rpx 28rpx;
  box-shadow: 0 4rpx 16rpx rgba(43, 24, 16, 0.06);
}
.module-card.disabled {
  opacity: 0.5;
}
.module-name {
  display: block;
  font-size: 34rpx;
  font-weight: 600;
}
.module-meta {
  display: block;
  margin-top: 12rpx;
  font-size: 24rpx;
  color: #9a8a7d;
}
.hint {
  color: #9a8a7d;
}
.footer-link {
  margin-top: 56rpx;
  text-align: center;
  color: #8b2e1f;
  font-size: 28rpx;
}
</style>
