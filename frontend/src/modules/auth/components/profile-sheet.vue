<template>
  <UiSheet
    :title="isLoggedIn ? '改头像和昵称' : '登录麟州集'"
    description="选一张头像，起个同桌朋友认得的名字。"
    :busy="saving"
    @close="emit('close')"
  >
    <form @submit="save">
      <view class="avatar-field">
        <!-- #ifdef MP-WEIXIN -->
        <button class="avatar-button" open-type="chooseAvatar" :disabled="saving" @chooseavatar="onChooseAvatar">
          <UiAvatar :src="avatarPath || state.user?.avatarUrl" :name="nickname || '我'" size="large" />
        </button>
        <!-- #endif -->
        <!-- #ifndef MP-WEIXIN -->
        <button class="avatar-button" :disabled="saving" @click="chooseImage">
          <UiAvatar :src="avatarPath || state.user?.avatarUrl" :name="nickname || '我'" size="large" />
        </button>
        <!-- #endif -->
        <text class="avatar-hint">点这里选头像</text>
      </view>
      <text class="field-label">昵称</text>
      <!-- #ifdef MP-WEIXIN -->
      <input name="nickname" class="nickname-input" type="nickname" :value="nickname" :disabled="saving" maxlength="48" placeholder="请输入昵称" @input="onNickname" @blur="onNickname" />
      <!-- #endif -->
      <!-- #ifndef MP-WEIXIN -->
      <input name="nickname" class="nickname-input" type="text" :value="nickname" :disabled="saving" maxlength="48" placeholder="请输入昵称" @input="onNickname" @blur="onNickname" />
      <!-- #endif -->
      <text class="form-hint">昵称 1–24 个字，头像支持 2 MiB 以内的 JPG、PNG。</text>
      <text v-if="error" class="form-error">{{ error }}</text>
      <button class="save-button" form-type="submit" :disabled="saving" :loading="saving">
        {{ isLoggedIn ? '保存资料' : '登录并保存' }}
      </button>
    </form>
  </UiSheet>
</template>
<script setup lang="ts">
import { ref } from 'vue'
import UiSheet from '@/components/ui/ui-sheet.vue'
import UiAvatar from '@/components/ui/ui-avatar.vue'
import { useAuth } from '@/store/auth'

const emit = defineEmits<{ (e: 'close'): void; (e: 'saved'): void }>()
const { state, isLoggedIn, updateProfile } = useAuth()
const nickname = ref(state.user?.nickname || '')
const avatarPath = ref('')
const saving = ref(false)
const error = ref('')

function onChooseAvatar(event: { detail: { avatarUrl?: string } }) {
  if (event.detail.avatarUrl) avatarPath.value = event.detail.avatarUrl
}

function onNickname(event: Event) {
  const input = event as unknown as {
    detail?: { value?: string }
    target?: { value?: string }
  }
  nickname.value = input.detail?.value ?? input.target?.value ?? ''
}

// #ifndef MP-WEIXIN
async function chooseImage() {
  try {
    const selected = await uni.chooseImage({ count: 1, sizeType: ['compressed'] })
    avatarPath.value = selected.tempFilePaths[0] || ''
  } catch {
    // 用户取消选择时保留当前头像。
  }
}
// #endif

async function save(event: Event) {
  if (saving.value) return
  // 使用表单提交的原生输入值，微信安全检测清空后不能回退到旧昵称。
  const values = (event as unknown as { detail?: { value?: { nickname?: string } } }).detail?.value
  const name = (values?.nickname ?? nickname.value).trim()
  if (!name || Array.from(name).length > 24) {
    error.value = '请填写 1–24 个字的昵称'
    return
  }
  saving.value = true
  error.value = ''
  try {
    await updateProfile(name, avatarPath.value || undefined)
    uni.showToast({ title: '资料已保存', icon: 'success' })
    emit('saved')
  } catch (e) {
    error.value = (e as Error).message || '保存失败，请重试'
  } finally {
    saving.value = false
  }
}
</script>
<style scoped>
.avatar-field { display: flex; flex-direction: column; align-items: center; gap: 18rpx; margin: 4rpx 0 32rpx; }
.avatar-button { display: flex; align-items: center; justify-content: center; width: 112rpx; height: 112rpx; margin: 0; padding: 0; border-radius: 50%; background: transparent; }
.avatar-button::after { border: 0; }
.avatar-hint, .form-hint { color: var(--ui-secondary); font-size: 24rpx; }
.field-label { display: block; margin-bottom: 14rpx; font-size: 28rpx; font-weight: 600; }
.nickname-input { height: 96rpx; padding: 0 24rpx; border-radius: 20rpx; background: var(--ui-inset); font-size: 30rpx; }
.form-hint { display: block; margin-top: 16rpx; line-height: 1.6; }
.form-error { display: block; margin-top: 16rpx; color: var(--ui-danger); font-size: 25rpx; }
.save-button { margin: 32rpx 0 8rpx; border-radius: 24rpx; color: #fff; background: var(--ui-primary); font-size: 30rpx; }
.save-button::after { border: 0; }
</style>
