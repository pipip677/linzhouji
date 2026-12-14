<template>
  <UiSheet
    title="结束本次酒局"
    description="结束后保留所有成员、总账单和操作日志，可以随时回看；本局不再接受记分。"
    :busy="saving"
    @close="emit('close')"
  >
    <view class="end-note">
      <text>{{ title || '这场酒局' }}</text>
      <text>下次再开一局时，新账从零记，上次欠酒会单独提醒。</text>
    </view>
    <text v-if="error" class="error">{{ error }}</text>
    <view class="end-action">
      <UiButton variant="danger" :loading="saving" @click="save">
        确认结束本次酒局
      </UiButton>
    </view>
  </UiSheet>
</template>
<script setup lang="ts">
import { ref } from 'vue'
import UiSheet from '@/components/ui/ui-sheet.vue'
import UiButton from '@/components/ui/ui-button.vue'
import { closeRoom } from '@/modules/room/api'
const props = defineProps<{ roomCode: string; title?: string }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'ended'): void }>()
const saving = ref(false)
const error = ref('')
async function save() {
  if (saving.value) return
  saving.value = true
  error.value = ''
  try {
    await closeRoom(props.roomCode)
    uni.showToast({ icon: 'success', title: '本局已结束' })
    emit('ended')
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    saving.value = false
  }
}
</script>
<style scoped>
.end-note {
  display: flex;
  flex-direction: column;
  gap: 16rpx;
  padding: 28rpx;
  background: var(--ui-inset);
  border-radius: 24rpx;
}
.end-note text:first-child {
  font-size: 30rpx;
  font-weight: 600;
  color: var(--ui-text);
}
.end-note text:last-child {
  font-size: 25rpx;
  color: var(--ui-secondary);
  line-height: 1.7;
}
.end-action {
  margin-top: 28rpx;
}
.error {
  display: block;
  margin-top: 20rpx;
  color: var(--ui-danger);
  font-size: 25rpx;
}
</style>
