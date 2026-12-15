<template>
  <UiSheet title="房间设置" description="按这一桌的习惯，设置记酒规则。" :busy="saving" scrollable @close="emit('close')">
    <view class="conversion-card">
      <text class="field-label">多少{{ unitName.trim() || '个' }}算一瓶</text>
      <view class="conversion-row">
        <button class="step-button" :disabled="saving || bottleValue <= 1" @click="step(-1)">−</button>
        <input v-model="bottleText" class="bottle-input" type="number" maxlength="4" :disabled="saving" aria-label="每瓶数量" />
        <text class="conversion-unit">{{ unitName.trim() || '个' }} = 1 瓶</text>
        <button class="step-button" :disabled="saving || bottleValue >= 1000" @click="step(1)">＋</button>
      </view>
      <view class="presets">
        <button v-for="size in [10, 20, 30, 40]" :key="size" class="preset" :class="{ selected: bottleValue === size }" :disabled="saving" @click="bottleText = String(size)">
          {{ size }} {{ unitName.trim() || '个' }}
        </button>
      </view>
      <text class="conversion-note">下次划掉一瓶，按这里的数量扣减。</text>
    </view>
    <view class="setting-field">
      <text class="field-label">记酒单位</text>
      <view class="unit-options">
        <button v-for="unit in ['个', '口', '盅']" :key="unit" class="unit-option" :class="{ selected: unitName === unit }" :disabled="saving" @click="unitName = unit">{{ unit }}</button>
        <input v-model="unitName" class="text-input custom-unit" maxlength="8" :disabled="saving" placeholder="自定义" aria-label="自定义记酒单位" />
      </view>
    </view>
    <view class="setting-field">
      <text class="field-label">酒局名称</text>
      <input v-model="title" class="text-input" maxlength="40" :disabled="saving" placeholder="好友酒局" />
    </view>
    <view class="debt-field">
      <view class="debt-copy">
        <text class="field-label">允许欠酒</text>
        <text class="field-hint">开启后，余额不足也可以划瓶。</text>
      </view>
      <switch :checked="allowDebt" :disabled="saving" color="#24634c" @change="changeDebt" />
    </view>
    <view class="history-note">
      <text>已经记下的酒账会保留，设置只影响后续记酒规则与瓶数换算。</text>
    </view>
    <text v-if="error" class="form-error">{{ error }}</text>
    <UiButton :loading="saving" @click="save">保存设置</UiButton>
  </UiSheet>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import UiSheet from '@/components/ui/ui-sheet.vue'
import UiButton from '@/components/ui/ui-button.vue'
import { updateRoomSettings } from '@/modules/room/api'
import type { RoomSettings, RoomSettingsPatch, RoomSnapshot } from '@/types/api'

const props = defineProps<{ roomCode: string; settings: RoomSettings }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'saved', snapshot: RoomSnapshot): void }>()
const original = { ...props.settings }
const bottleText = ref(String(original.bottleSize))
const bottleValue = computed(() => Number(bottleText.value))
const unitName = ref(original.unitName)
const title = ref(original.title)
const allowDebt = ref(original.allowDebt)
const saving = ref(false)
const error = ref('')

function step(delta: number) {
  const current = Number.isInteger(bottleValue.value) ? bottleValue.value : original.bottleSize
  bottleText.value = String(Math.min(1000, Math.max(1, current + delta)))
}

function changeDebt(event: Event) {
  allowDebt.value = (event as unknown as { detail: { value: boolean } }).detail.value
}

async function save() {
  if (saving.value) return
  const size = bottleValue.value
  const unit = unitName.value.trim()
  const name = title.value.trim()
  if (!Number.isInteger(size) || size < 1 || size > 1000) {
    error.value = '每瓶数量请输入 1–1000 的整数'
    return
  }
  if (!unit || Array.from(unit).length > 4) {
    error.value = '记酒单位请填写 1–4 个字'
    return
  }
  if (Array.from(name).length > 40) {
    error.value = '酒局名称最多 40 个字'
    return
  }
  // 仅提交修改过的字段，保留其他管理员同时调整的其他项。
  const patch: RoomSettingsPatch = {}
  if (size !== original.bottleSize) patch.bottleSize = size
  if (unit !== original.unitName) patch.unitName = unit
  if (name !== original.title) patch.title = name
  if (allowDebt.value !== original.allowDebt) patch.allowDebt = allowDebt.value
  if (!Object.keys(patch).length) {
    emit('close')
    return
  }
  saving.value = true
  error.value = ''
  try {
    const snapshot = await updateRoomSettings(props.roomCode, patch)
    uni.showToast({ title: '房间设置已保存', icon: 'success' })
    emit('saved', snapshot)
  } catch (e) {
    error.value = (e as Error).message || '保存失败，请重试'
  } finally {
    saving.value = false
  }
}
</script>
<style scoped>
.conversion-card { padding: 28rpx; border-radius: 26rpx; background: linear-gradient(145deg, rgba(248, 255, 249, 0.96), rgba(213, 233, 219, 0.76)); border: 1px solid var(--ui-glass-edge); box-shadow: inset 0 2rpx 0 #fff, 0 8rpx 22rpx rgba(32, 72, 45, 0.055); }
.field-label { display: block; color: var(--ui-text); font-size: 28rpx; font-weight: 600; }
.conversion-row { display: flex; align-items: center; gap: 14rpx; margin: 26rpx 0; }
.step-button { display: flex; flex-shrink: 0; align-items: center; justify-content: center; width: 62rpx; height: 62rpx; margin: 0; padding: 0; color: var(--ui-primary); background: var(--ui-glass-fill); font-size: 36rpx; border: 1px solid var(--ui-glass-edge); border-radius: 18rpx; box-shadow: inset 0 2rpx 0 #fff, 0 3rpx 10rpx rgba(33, 73, 51, 0.06); line-height: 1; }
.step-button::after, .preset::after, .unit-option::after { border: 0; }
.bottle-input { flex: 1; min-width: 0; height: 80rpx; color: var(--ui-primary-dark); font-size: 56rpx; font-weight: 700; text-align: center; }
.conversion-unit { flex-shrink: 0; color: var(--ui-primary); font-size: 28rpx; }
.presets { display: flex; gap: 12rpx; }
.preset { flex: 1; margin: 0; padding: 14rpx 6rpx; color: var(--ui-secondary); background: rgba(255,255,255,0.65); border-radius: 16rpx; font-size: 24rpx; line-height: 1.4; }
.preset.selected, .unit-option.selected { color: #fff; background: linear-gradient(145deg, #498162, #1c5945); box-shadow: inset 0 2rpx 0 rgba(255, 255, 255, 0.22), 0 4rpx 12rpx rgba(29, 79, 52, 0.1); }
.conversion-note { display: block; margin-top: 20rpx; color: var(--ui-secondary); font-size: 23rpx; line-height: 1.6; }
.setting-field { margin-top: 28rpx; }
.text-input { height: 86rpx; margin-top: 16rpx; padding: 0 22rpx; color: var(--ui-text); background: var(--ui-inset); border-radius: 18rpx; font-size: 28rpx; }
.unit-options { display: flex; align-items: center; gap: 14rpx; margin-top: 16rpx; }
.unit-option { flex-shrink: 0; width: 86rpx; margin: 0; padding: 20rpx 0; color: var(--ui-secondary); background: var(--ui-inset); border-radius: 18rpx; font-size: 28rpx; line-height: 1.4; }
.custom-unit { flex: 1; min-width: 0; margin-top: 0; }
.debt-field { display: flex; align-items: center; justify-content: space-between; gap: 12rpx; margin-top: 30rpx; }
.debt-copy { flex: 1; min-width: 0; }
.field-hint { display: block; margin-top: 12rpx; color: var(--ui-secondary); font-size: 24rpx; line-height: 1.6; }
.history-note { margin: 26rpx 0; color: var(--ui-muted); font-size: 23rpx; line-height: 1.7; }
.form-error { display: block; margin-bottom: 20rpx; color: var(--ui-danger); font-size: 25rpx; line-height: 1.6; }
</style>
