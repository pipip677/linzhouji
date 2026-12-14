<template>
  <UiSheet
    :title="`给 ${member.nickname} 划掉一瓶`"
    :description="`本局 ${bottleSize} ${unitName}算一瓶，划掉后从当前结余中扣除。`"
    :busy="saving"
    @close="emit('close')"
  >
    <view class="preview">
      <text class="old-balance">{{ member.balance }} {{ unitName }}</text>
      <view class="rule">
        <view />
        <text>−{{ bottleSize }} {{ unitName }}</text>
        <view />
      </view>
      <text class="new-balance" :class="{ debt: nextBalance < 0 }">
        {{ nextBalance }}
        <text>{{ unitName }}</text>
      </text>
      <text class="preview-note">划瓶后的结余</text>
    </view>
    <text v-if="!canApply" class="error">
      当前结余不足一瓶，本局不允许欠酒。
    </text>
    <text v-else-if="nextBalance < 0" class="debt-note">
      划掉后将欠 {{ -nextBalance }} {{ unitName }}
    </text>
    <text v-if="error" class="error">{{ error }}</text>
    <view class="action">
      <UiButton :loading="saving" :disabled="!canApply" @click="save">
        确认划掉一瓶
      </UiButton>
    </view>
  </UiSheet>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import UiSheet from '@/components/ui/ui-sheet.vue'
import UiButton from '@/components/ui/ui-button.vue'
import { createRecord } from '@/modules/drink/api'
import type { MemberScore } from '@/types/api'
const props = defineProps<{
  roomCode: string
  member: MemberScore
  bottleSize: number
  unitName: string
  allowDebt: boolean
}>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'saved'): void }>()
const saving = ref(false)
const error = ref('')
const nextBalance = computed(() => props.member.balance - props.bottleSize)
const canApply = computed(() => props.allowDebt || nextBalance.value >= 0)
async function save() {
  if (saving.value || !canApply.value) return
  saving.value = true
  error.value = ''
  try {
    await createRecord(props.roomCode, {
      targetUserId: props.member.userId,
      kind: 'bottle',
    })
    uni.showToast({ icon: 'success', title: '已划掉一瓶' })
    emit('saved')
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    saving.value = false
  }
}
</script>
<style scoped>
.preview {
  padding: 30rpx;
  border-radius: 28rpx;
  background: var(--ui-inset);
  text-align: center;
}
.old-balance {
  color: var(--ui-secondary);
  font-size: 36rpx;
}
.rule {
  display: flex;
  align-items: center;
  gap: 20rpx;
  margin: 20rpx 0;
  color: var(--ui-secondary);
  font-size: 25rpx;
}
.rule view {
  flex: 1;
  height: 2rpx;
  background: #879c8c;
}
.new-balance {
  display: block;
  color: var(--ui-primary);
  font-size: 64rpx;
  font-weight: 650;
}
.new-balance text {
  font-size: 27rpx;
  font-weight: 400;
}
.preview-note {
  display: block;
  margin-top: 10rpx;
  color: var(--ui-secondary);
  font-size: 23rpx;
}
.debt,
.error {
  color: var(--ui-danger);
}
.error,
.debt-note {
  display: block;
  margin-top: 22rpx;
  font-size: 25rpx;
  line-height: 1.6;
}
.debt-note {
  color: var(--ui-secondary);
}
.action {
  margin-top: 28rpx;
}
</style>
