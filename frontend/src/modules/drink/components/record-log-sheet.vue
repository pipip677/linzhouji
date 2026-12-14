<template>
  <UiSheet
    title="操作日志"
    description="按时间查看记账、冲减与划瓶记录。"
    scrollable
    @close="emit('close')"
  >
    <UiEmpty v-if="!records.length" title="还没有操作记录" />
    <view
      v-for="record in visibleRecords"
      :key="record.id"
      class="log-entry"
      :class="{ revoked: record.revoked }"
    >
      <view class="log-head">
        <text class="log-name">{{ record.targetNickname }}</text>
        <text class="log-delta">
          {{ record.delta > 0 ? '+' : '' }}{{ record.delta }} {{ unitName }}
        </text>
      </view>
      <text class="log-detail">
        {{ record.operatorNickname }} ·
        {{
          record.kind === 'bottle'
            ? '划掉一瓶'
            : record.delta > 0
              ? '记账'
              : '冲减'
        }}
        · {{ formatTime(record.createdAt) }}
      </text>
      <text v-if="record.remark" class="log-remark">{{ record.remark }}</text>
      <text v-if="record.revoked" class="log-remark">已撤销，不计入账单</text>
    </view>
    <view v-if="visibleCount < records.length" class="more">
      <UiButton variant="secondary" size="small" @click="visibleCount += 30">
        查看更多（{{ records.length - visibleCount }} 笔）
      </UiButton>
    </view>
    <text v-else-if="records.length" class="end">
      共 {{ records.length }} 笔记录
    </text>
  </UiSheet>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import UiSheet from '@/components/ui/ui-sheet.vue'
import UiEmpty from '@/components/ui/ui-empty.vue'
import UiButton from '@/components/ui/ui-button.vue'
import type { DrinkRecord } from '@/types/api'
const props = defineProps<{ records: DrinkRecord[]; unitName: string }>()
const emit = defineEmits<{ (e: 'close'): void }>()
const visibleCount = ref(30)
const visibleRecords = computed(() =>
  [...props.records].sort((a, b) => b.id - a.id).slice(0, visibleCount.value),
)
function formatTime(value: number) {
  const date = new Date(value * 1000)
  return `${date.getMonth() + 1}/${date.getDate()} ${String(date.getHours()).padStart(2, '0')}:${String(date.getMinutes()).padStart(2, '0')}`
}
</script>
<style scoped>
.log-entry {
  padding: 24rpx 0;
  border-bottom: 1px solid var(--ui-border);
}
.log-head {
  display: flex;
  justify-content: space-between;
  gap: 20rpx;
}
.log-name {
  color: var(--ui-text);
  font-size: 29rpx;
  font-weight: 600;
  overflow-wrap: break-word;
}
.log-delta {
  flex-shrink: 0;
  color: var(--ui-primary);
  font-size: 29rpx;
  font-weight: 600;
}
.log-detail,
.log-remark {
  display: block;
  margin-top: 12rpx;
  color: var(--ui-secondary);
  font-size: 23rpx;
  line-height: 1.6;
}
.log-remark {
  font-size: 24rpx;
}
.revoked {
  opacity: 0.5;
}
.more {
  margin: 26rpx 0;
}
.end {
  display: block;
  margin: 26rpx 0;
  color: var(--ui-muted);
  text-align: center;
  font-size: 23rpx;
}
</style>
