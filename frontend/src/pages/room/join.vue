<template>
  <UiPage>
    <view class="page-intro">
      <UiBadge>喝酒记分</UiBadge>
      <text class="page-title">今天，聚一桌。</text>
      <text class="page-subtitle">不管来了几个人，都能轻松记清酒账。</text>
    </view>
    <UiCard tone="primary" class="create-card">
      <view class="create-top">
        <text class="create-label">我来做东</text>
        <text class="create-symbol">＋</text>
      </view>
      <text class="create-title">开一场新酒局</text>
      <text class="create-description">
        自己记一桌，或把朋友们都叫上。 填写名字就能添加成员，不用等人进来。
      </text>
      <UiButton
        variant="light"
        :loading="creating"
        :disabled="joining"
        @click="onCreateRoom"
      >
        {{ creating ? '正在开局…' : '创建酒局' }}
      </UiButton>
    </UiCard>
    <view class="divider">
      <view />
      <text>朋友已经开好局？</text>
      <view />
    </view>
    <UiCard>
      <text class="join-title">加入朋友的酒局</text>
      <text class="join-description">输入好友发来的 6 位房间号</text>
      <UiInput
        :model-value="code"
        placeholder="例如 ABC234"
        :maxlength="6"
        monospace
        @update:model-value="onInput"
        @confirm="joinByCode"
      />
      <view class="join-action">
        <UiButton
          :disabled="!codeValid || creating"
          :loading="joining"
          @click="joinByCode"
        >
          {{ joining ? '正在加入…' : '加入酒局' }}
        </UiButton>
      </view>
      <!-- #ifdef MP-WEIXIN -->
      <view class="scan-action">
        <UiButton variant="secondary" @click="scanCode">扫一扫房间码</UiButton>
      </view>
      <!-- #endif -->
    </UiCard>
    <text class="footnote">只有房主和管理员可以记分 · 酒账自动保存</text>
  </UiPage>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import UiPage from '@/components/ui/ui-page.vue'
import UiCard from '@/components/ui/ui-card.vue'
import UiButton from '@/components/ui/ui-button.vue'
import UiInput from '@/components/ui/ui-input.vue'
import UiBadge from '@/components/ui/ui-badge.vue'

import { onLoad } from '@dcloudio/uni-app'
import { createRoom, joinRoom } from '@/modules/room/api'
import { useAuth } from '@/store/auth'
import { parseScanScene } from '@/modules/room/scene'

const code = ref('')
const joining = ref(false)
const creating = ref(false)
const { ensureLogin } = useAuth()

const codeValid = computed(() => code.value.length === 6)

// 手输统一大写（房号字符集无小写易混字符）。
function onInput(value: string) {
  code.value = value
    .toUpperCase()
    .replace(/[^A-Z2-9]/g, '')
    .slice(0, 6)
}

// 小程序冷启动扫码进入时，scene 在 onLoad query 里。
onLoad((query?: Record<string, string>) => {
  if (query?.scene) {
    const parsed = parseScanScene(decodeURIComponent(query.scene))
    if (parsed) code.value = parsed
  } else if (query?.room) {
    code.value = String(query.room).toUpperCase()
  }
})

async function joinByCode() {
  if (!codeValid.value) return
  if (joining.value) return
  joining.value = true
  try {
    await ensureLogin()
    const snap = await joinRoom(code.value)
    gotoDetail(snap.room.code)
  } catch (e) {
    uni.showToast({ icon: 'none', title: (e as Error).message })
  } finally {
    joining.value = false
  }
}

async function scanCode() {
  try {
    const res = await uni.scanCode({ onlyFromCamera: false })
    const parsed = parseScanScene(res.result)
    if (parsed) {
      code.value = parsed
      await joinByCode()
    } else {
      uni.showToast({ icon: 'none', title: '无法识别该房间码' })
    }
  } catch {
    // 用户取消扫码，不提示错误
  }
}

async function onCreateRoom() {
  if (creating.value) return
  creating.value = true
  try {
    await ensureLogin()
    const snap = await createRoom()
    gotoDetail(snap.room.code)
  } catch (e) {
    uni.showToast({ icon: 'none', title: (e as Error).message })
  } finally {
    creating.value = false
  }
}

function gotoDetail(roomCode: string) {
  uni.redirectTo({ url: `/pages/room/detail?code=${roomCode}` })
}
</script>
<style scoped>
.page-intro {
  margin: 8rpx 0 36rpx;
}
.page-title {
  display: block;
  margin-top: 24rpx;
  color: var(--ui-text);
  font-size: 52rpx;
  font-weight: 700;
  line-height: 1.5;
}
.page-subtitle {
  display: block;
  margin-top: 12rpx;
  color: var(--ui-secondary);
  font-size: 26rpx;
  line-height: 1.7;
}
.create-card {
  padding: 36rpx;
}
.create-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  color: #bdd7c9;
}
.create-label {
  font-size: 24rpx;
}
.create-symbol {
  font-size: 42rpx;
  line-height: 1;
}
.create-title {
  display: block;
  margin-top: 16rpx;
  font-size: 42rpx;
  font-weight: 650;
}
.create-description {
  display: block;
  margin: 20rpx 0 36rpx;
  color: #bdd7c9;
  font-size: 26rpx;
  line-height: 1.8;
  white-space: pre-line;
}
.divider {
  display: flex;
  align-items: center;
  gap: 24rpx;
  margin: 36rpx 12rpx;
  color: var(--ui-muted);
  font-size: 23rpx;
}
.divider view {
  flex: 1;
  height: 1px;
  background: var(--ui-border);
}
.join-title {
  display: block;
  font-size: 32rpx;
  font-weight: 650;
}
.join-description {
  display: block;
  margin: 12rpx 0 28rpx;
  color: var(--ui-secondary);
  font-size: 25rpx;
}
.join-action,
.scan-action {
  margin-top: 20rpx;
}
.footnote {
  display: block;
  margin-top: 32rpx;
  text-align: center;
  color: var(--ui-muted);
  font-size: 22rpx;
  line-height: 1.7;
}
</style>
