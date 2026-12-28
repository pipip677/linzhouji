<template>
  <UiPage>
    <UiCard v-if="loading" class="panel load-panel">正在准备转盘…</UiCard>
    <UiCard v-else-if="loadError" class="panel">
      <UiEmpty title="转盘没加载出来" :description="loadError">
        <UiButton :block="false" @click="load">再试一次</UiButton>
      </UiEmpty>
    </UiCard>
    <template v-else>
      <UiCard class="panel wheel-panel">
        <view class="wheel-rim">
          <view class="wheel-pointer" />
          <view
            class="wheel-disc"
            :class="{ spinning }"
            :style="{
              background: gradient,
              transform: 'rotate(' + rotation + 'deg)',
              transitionDuration: spinDuration + 'ms',
            }"
          >
            <text
              v-for="(item, index) in items"
              :key="item.id"
              class="sector-label"
              :style="labelStyle(index, items.length)"
            >{{ item.label }}</text>
          </view>
          <button
            class="spin-button"
            :class="{ 'is-disabled': !canSpin }"
            :disabled="!canSpin"
            @click="spin"
          >
            {{ spinning ? '转动中' : '转一下' }}
          </button>
        </view>
        <view class="result" aria-live="polite">
          <template v-if="winner">
            <text class="result-caption">今天就吃</text>
            <text class="result-name">{{ winner }}</text>
          </template>
          <text v-else-if="items.length < 2" class="result-caption">加到两个选项就能转</text>
        </view>
      </UiCard>

      <UiCard class="panel">
        <view class="options-heading">
          <view class="options-title">
            <text class="title">转盘选项</text>
            <text class="count">{{ items.length }}/{{ maxItems }}</text>
          </view>
          <UiButton size="small" variant="ghost" :block="false" :disabled="busy" @click="confirmReset">
            恢复原菜单
          </UiButton>
        </view>
        <view class="add-row">
          <view class="add-field">
            <UiInput
              v-model="newLabel"
              placeholder="输入菜名或店名"
              :maxlength="-1"
              :disabled="busy || items.length >= maxItems"
              @confirm="add"
            />
          </view>
          <UiButton
            size="small"
            :block="false"
            :disabled="busy || !newLabel.trim() || items.length >= maxItems"
            @click="add"
          >添加</UiButton>
        </view>
        <text v-if="editError" class="edit-error" role="alert">{{ editError }}</text>
        <view v-for="item in items" :key="item.id" class="option">
          <text class="option-label">{{ item.label }}</text>
          <button
            class="remove-button"
            :aria-label="'移除' + item.label"
            :disabled="busy"
            @click="remove(item.id)"
          >移除</button>
        </view>
      </UiCard>
    </template>
  </UiPage>
</template>

<script setup lang="ts">
import { onLoad, onUnload } from '@dcloudio/uni-app'
import { computed, ref } from 'vue'
import UiButton from '@/components/ui/ui-button.vue'
import UiCard from '@/components/ui/ui-card.vue'
import UiEmpty from '@/components/ui/ui-empty.vue'
import UiInput from '@/components/ui/ui-input.vue'
import UiPage from '@/components/ui/ui-page.vue'
import { useAuth } from '@/store/auth'
import { addWheelItem, listWheelItems, removeWheelItem, resetWheelItems, type WheelItem } from '../api'
import { labelStyle, nextRotation, wheelGradient } from '../wheel'

const maxItems = 16
const maxLabelLength = 12
const spinDuration = 2800
const { ensureLogin } = useAuth()
const items = ref<WheelItem[]>([])
const newLabel = ref('')
const loading = ref(true)
const loadError = ref('')
const editError = ref('')
const saving = ref(false)
const spinning = ref(false)
const winner = ref('')
const rotation = ref(0)
const busy = computed(() => spinning.value || saving.value)
const canSpin = computed(() => !busy.value && items.value.length >= 2)
const gradient = computed(() => wheelGradient(items.value.length))
let spinTimer: ReturnType<typeof setTimeout> | undefined

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    await ensureLogin()
    items.value = await listWheelItems()
  } catch (error) {
    loadError.value = (error as Error).message
  } finally {
    loading.value = false
  }
}

async function save(edit: () => Promise<WheelItem[]>) {
  if (busy.value) return
  saving.value = true
  editError.value = ''
  try {
    await ensureLogin()
    items.value = await edit()
    winner.value = ''
    rotation.value = 0
  } catch (error) {
    editError.value = (error as Error).message
  } finally {
    saving.value = false
  }
}

function add() {
  const label = newLabel.value.trim()
  if (busy.value || !label || items.value.length >= maxItems) return
  if (Array.from(label).length > maxLabelLength) {
    editError.value = '名称最多 12 个字符'
    return
  }
  void save(async () => {
    const item = await addWheelItem(label)
    newLabel.value = ''
    return [...items.value, item]
  })
}

function remove(id: number) {
  void save(async () => {
    await removeWheelItem(id)
    return items.value.filter((item) => item.id !== id)
  })
}

function confirmReset() {
  if (busy.value) return
  uni.showModal({
    title: '换回原来的菜单？',
    content: '转盘会换回最初的八个选项，你加过的菜名和店名会被清掉。',
    confirmText: '恢复',
    success: ({ confirm }) => {
      if (confirm) void save(resetWheelItems)
    },
  })
}

function spin() {
  const count = items.value.length
  if (!canSpin.value) return
  const index = Math.floor(Math.random() * count)
  const selected = items.value[index].label
  spinning.value = true
  winner.value = ''
  rotation.value = nextRotation(rotation.value, index, count)
  spinTimer = setTimeout(() => {
    winner.value = selected
    spinning.value = false
  }, spinDuration)
}

onLoad(() => { void load() })
onUnload(() => clearTimeout(spinTimer))
</script>

<style scoped>
.panel + .panel {
  margin-top: 24rpx;
}
.load-panel {
  color: var(--ui-secondary);
  text-align: center;
}
.wheel-panel {
  padding: 42rpx 40rpx 24rpx;
}
.wheel-rim {
  position: relative;
  width: 100%;
  max-width: 360px;
  margin: 0 auto;
  border: 10rpx solid #fffdf1;
  border-radius: 50%;
  background: #e4eee2;
  box-shadow: 0 0 0 2rpx #afc6ac, 0 16rpx 40rpx rgba(36, 80, 54, 0.19);
}
.wheel-rim::before {
  display: block;
  padding-top: 100%;
  content: '';
}
.wheel-disc {
  position: absolute;
  inset: 0;
  overflow: hidden;
  border-radius: 50%;
  box-shadow: inset 0 0 16rpx rgba(41, 75, 47, 0.2);
}
.wheel-disc.spinning {
  transition-property: transform;
  transition-timing-function: cubic-bezier(0.12, 0.72, 0.12, 1);
}
.wheel-pointer {
  position: absolute;
  top: -20rpx;
  left: 50%;
  z-index: 2;
  width: 0;
  height: 0;
  transform: translateX(-50%);
  border-top: 44rpx solid #24533c;
  border-right: 23rpx solid transparent;
  border-left: 23rpx solid transparent;
  filter: drop-shadow(0 3rpx 3rpx rgba(34, 67, 47, 0.24));
}
.sector-label {
  position: absolute;
  width: 29%;
  overflow: hidden;
  color: #183b2b;
  font-size: 24rpx;
  font-weight: 650;
  line-height: 1.15;
  text-align: center;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.spin-button {
  position: absolute;
  top: 50%;
  left: 50%;
  z-index: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 122rpx;
  height: 122rpx;
  margin: 0;
  padding: 0;
  transform: translate(-50%, -50%);
  border: 5rpx solid #fffdf1;
  border-radius: 50%;
  color: #fff;
  font-size: 26rpx;
  font-weight: 650;
  line-height: 1;
  background: linear-gradient(145deg, #4e8d65, #1e5e45);
  box-shadow: 0 7rpx 18rpx rgba(27, 76, 50, 0.22);
}
.spin-button::after,
.remove-button::after {
  border: 0;
}
.spin-button.is-disabled {
  color: #eff5ed;
  background: #577a64;
}
.result {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 98rpx;
  margin-top: 16rpx;
  text-align: center;
}
.result-caption {
  color: var(--ui-secondary);
  font-size: 25rpx;
}
.result-name {
  max-width: 100%;
  color: var(--ui-primary-dark);
  font-size: 39rpx;
  font-weight: 700;
  overflow-wrap: anywhere;
}
.options-heading,
.options-title,
.add-row,
.option {
  display: flex;
  align-items: center;
}
.options-heading,
.option {
  justify-content: space-between;
}
.options-title,
.add-row {
  gap: 14rpx;
}
.title {
  color: var(--ui-text);
  font-size: 33rpx;
  font-weight: 700;
}
.count {
  color: var(--ui-secondary);
  font-size: 24rpx;
}
.add-row {
  margin: 12rpx 0 18rpx;
}
.add-field {
  flex: 1;
  min-width: 0;
}
.edit-error {
  display: block;
  margin: 8rpx 0;
  color: var(--ui-danger);
  font-size: 24rpx;
}
.option {
  gap: 16rpx;
  min-height: 76rpx;
  border-top: 1px solid rgba(54, 95, 69, 0.12);
}
.option-label {
  padding: 10rpx 0;
  font-size: 28rpx;
  overflow-wrap: anywhere;
}
.remove-button {
  flex: none;
  min-height: 68rpx;
  margin: 0;
  padding: 0 14rpx;
  color: var(--ui-danger);
  font-size: 25rpx;
  line-height: 68rpx;
  background: transparent;
}
</style>
