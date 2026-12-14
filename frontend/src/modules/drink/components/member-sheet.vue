<template>
  <UiSheet
    :title="
      mode === 'guest'
        ? '手动添加成员'
        : mode === 'invite'
          ? '邀请好友'
          : '添加成员'
    "
    :description="
      mode === 'guest'
        ? '填个名字就能记分，不需要对方登录。'
        : mode === 'invite'
          ? '把这场酒局分享给朋友，一起来记分。'
          : '朋友不方便加入？也可以由你代记。'
    "
    :busy="saving"
    :scrollable="mode === 'invite'"
    @close="close"
  >
    <view v-if="mode === 'choose'" class="choices">
      <UiCard
        v-if="canAddGuest"
        tone="soft"
        class="choice"
        @click="mode = 'guest'"
      >
        <view class="choice-content">
          <view class="choice-icon">＋</view>
          <view class="choice-copy">
            <text class="choice-title">不邀请，手动添加</text>
            <text class="choice-description">填写名字，直接代记酒账</text>
          </view>
          <text class="chevron">›</text>
        </view>
      </UiCard>
      <UiCard class="choice" @click="mode = 'invite'">
        <view class="choice-content">
          <view class="choice-icon invite-icon">↗</view>
          <view class="choice-copy">
            <text class="choice-title">邀请好友加入</text>
            <text class="choice-description">分享链接、微信或二维码</text>
          </view>
          <text class="chevron">›</text>
        </view>
      </UiCard>
    </view>
    <view v-else-if="mode === 'guest'">
      <UiInput
        v-model="nickname"
        label="成员名字"
        :maxlength="24"
        placeholder="例如：老张"
        :disabled="saving"
        @confirm="save"
      />
      <text v-if="error" class="error">{{ error }}</text>
      <view class="action">
        <UiButton :disabled="!nickname.trim()" :loading="saving" @click="save">
          {{ saving ? '正在添加…' : '添加成员' }}
        </UiButton>
      </view>
      <view class="back">
        <UiButton variant="ghost" :disabled="saving" @click="mode = 'choose'">
          返回选择
        </UiButton>
      </view>
    </view>
    <view v-else>
      <RoomInviteCard :room-code="roomCode" :title="title" />
      <!-- #ifdef MP-WEIXIN -->
      <view class="action">
        <UiButton open-type="share">分享给微信好友</UiButton>
      </view>
      <!-- #endif -->
      <view class="action">
        <UiButton variant="secondary" @click="copyLink">复制邀请链接</UiButton>
      </view>
      <view class="back">
        <UiButton variant="ghost" @click="mode = 'choose'">返回选择</UiButton>
      </view>
    </view>
  </UiSheet>
</template>
<script setup lang="ts">
import UiSheet from '@/components/ui/ui-sheet.vue'
import UiCard from '@/components/ui/ui-card.vue'
import UiButton from '@/components/ui/ui-button.vue'
import UiInput from '@/components/ui/ui-input.vue'
import { ref } from 'vue'
import RoomInviteCard from '@/components/room-invite-card.vue'
import { addGuest } from '@/modules/room/api'
import { buildRoomJoinUrl } from '@/modules/room/invite'

const props = defineProps<{
  roomCode: string
  title: string
  canAddGuest: boolean
}>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'added'): void }>()
const mode = ref<'choose' | 'guest' | 'invite'>('choose')
const nickname = ref('')
const saving = ref(false)
const error = ref('')

function close() {
  if (!saving.value) emit('close')
}

async function save() {
  if (!props.canAddGuest || !nickname.value.trim() || saving.value) return
  saving.value = true
  error.value = ''
  try {
    await addGuest(props.roomCode, nickname.value.trim())
    uni.showToast({ icon: 'success', title: '成员已添加' })
    emit('added')
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    saving.value = false
  }
}

function copyLink() {
  uni.setClipboardData({
    data: buildRoomJoinUrl(props.roomCode),
    success: () => uni.showToast({ icon: 'none', title: '邀请链接已复制' }),
  })
}
</script>
<style scoped>
.choice {
  margin-bottom: 20rpx;
  padding: 28rpx 24rpx;
}
.choice-content {
  display: flex;
  align-items: center;
  gap: 20rpx;
}
.choice-icon {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 78rpx;
  height: 78rpx;
  border-radius: 24rpx;
  color: var(--ui-primary);
  background: #d8e9dd;
  font-size: 38rpx;
}
.invite-icon {
  background: var(--ui-inset);
}
.choice-copy {
  flex: 1;
  min-width: 0;
}
.choice-title {
  display: block;
  color: var(--ui-text);
  font-size: 29rpx;
  font-weight: 600;
}
.choice-description {
  display: block;
  margin-top: 10rpx;
  color: var(--ui-secondary);
  font-size: 23rpx;
  line-height: 1.6;
}
.chevron {
  color: var(--ui-secondary);
  font-size: 40rpx;
}
.action {
  margin-top: 28rpx;
}
.back {
  margin-top: 12rpx;
}
.error {
  display: block;
  margin-top: 20rpx;
  color: var(--ui-danger);
  font-size: 25rpx;
  line-height: 1.6;
}
</style>
