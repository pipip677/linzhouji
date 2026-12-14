<template>
  <UiSheet
    :title="`给 ${member.nickname} 记分`"
    description="每一笔都会保存为流水，方便之后核对。"
    :busy="saving"
    @close="close"
  >
    <view class="direction">
      <view class="option-cell">
        <UiButton
          :variant="direction === 1 ? 'primary' : 'secondary'"
          :disabled="saving"
          @click="direction = 1"
        >
          记账 · 累加
        </UiButton>
      </view>
      <view class="option-cell">
        <UiButton
          :variant="direction === -1 ? 'primary' : 'secondary'"
          :disabled="saving"
          @click="direction = -1"
        >
          冲减 · 减分
        </UiButton>
      </view>
    </view>
    <view class="field">
      <UiInput
        v-model="amount"
        :label="`本次记多少${unitName}（1–100）`"
        type="number"
        :maxlength="3"
        :disabled="saving"
        placeholder="输入数量"
      />
    </view>
    <view class="quick-values">
      <view v-for="value in [1, 3, 5, 10]" :key="value" class="option-cell">
        <UiButton
          variant="secondary"
          size="small"
          :disabled="saving"
          @click="amount = String(value)"
        >
          {{ value }} {{ unitName }}
        </UiButton>
      </view>
    </view>
    <view class="field">
      <UiInput
        v-model="remark"
        :maxlength="100"
        :disabled="saving"
        placeholder="加个备注（选填）"
      />
    </view>
    <text v-if="error" class="error">{{ error }}</text>
    <view class="action">
      <UiButton :disabled="!valid" :loading="saving" @click="save">
        {{
          saving
            ? '正在记分…'
            : `确认${direction === 1 ? '加' : '减'} ${amount || '0'} ${unitName}`
        }}
      </UiButton>
    </view>
  </UiSheet>
</template>
<script setup lang="ts">
import UiSheet from '@/components/ui/ui-sheet.vue'
import UiButton from '@/components/ui/ui-button.vue'
import UiInput from '@/components/ui/ui-input.vue'
import { computed, ref } from 'vue'
import { createRecord } from '@/modules/drink/api'
import type { RoomMember, MemberScore } from '@/types/api'

const props = defineProps<{
  roomCode: string
  member: RoomMember | MemberScore
  unitName: string
}>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'saved'): void }>()
const direction = ref(1)
const amount = ref('1')
const remark = ref('')
const saving = ref(false)
const error = ref('')
const valid = computed(
  () =>
    /^\d+$/.test(amount.value) &&
    Number(amount.value) >= 1 &&
    Number(amount.value) <= 100,
)

function close() {
  if (!saving.value) emit('close')
}

async function save() {
  if (!valid.value || saving.value) return
  saving.value = true
  error.value = ''
  try {
    await createRecord(props.roomCode, {
      targetUserId: props.member.userId,
      delta: direction.value * Number(amount.value),
      remark: remark.value.trim(),
    })
    uni.showToast({ icon: 'success', title: '已记分' })
    emit('saved')
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    saving.value = false
  }
}
</script>
<style scoped>
.direction,
.quick-values {
  display: flex;
  gap: 16rpx;
}
.option-cell {
  flex: 1;
  min-width: 0;
}
.field {
  margin-top: 26rpx;
}
.quick-values {
  margin-top: 16rpx;
}
.action {
  margin-top: 28rpx;
}
.error {
  display: block;
  margin-top: 20rpx;
  color: var(--ui-danger);
  font-size: 25rpx;
  line-height: 1.6;
}
</style>
