<template>
  <UiCard tone="soft" class="previous-card">
    <view class="previous-head">
      <text class="previous-title">{{ title || '上次同桌的酒账' }}</text>
      <text class="previous-date">{{ dateText }}</text>
    </view>
    <text class="previous-sub">
      {{ session.title || '好友酒局' }} · {{ session.roomCode }}
    </text>
    <view class="previous-members">
      <view
        v-for="member in session.members"
        :key="member.userId"
        class="previous-member"
        @click="openBill(member.userId)"
      >
        <view>
          <text class="previous-name">{{ member.nickname }}</text>
          <text class="previous-balance" :class="{ debt: member.balance < 0 }">
            {{ member.balance < 0 ? '还欠' : '结余' }}
            {{ Math.abs(member.balance) }} {{ session.unitName }}
          </text>
        </view>
        <text class="previous-link">查看账单 ›</text>
      </view>
    </view>
    <text class="previous-note">旧账仅提醒，不计入本局；新账从零开始。</text>
    <slot />
  </UiCard>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import UiCard from '@/components/ui/ui-card.vue'
import type { PreviousSession } from '@/types/api'
const props = defineProps<{ session: PreviousSession; title?: string }>()
const dateText = computed(() => {
  const date = new Date(props.session.closedAt * 1000)
  return `${date.getMonth() + 1}月${date.getDate()}日`
})
function openBill(userId: number) {
  uni.navigateTo({
    url: `/pages/room/detail?code=${props.session.roomCode}&member=${userId}`,
  })
}
</script>
<style scoped>
.previous-card {
  margin-top: 26rpx;
}
.previous-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20rpx;
}
.previous-title {
  color: var(--ui-primary);
  font-size: 29rpx;
  font-weight: 600;
}
.previous-date {
  flex-shrink: 0;
  color: var(--ui-secondary);
  font-size: 22rpx;
}
.previous-sub {
  display: block;
  margin-top: 10rpx;
  color: var(--ui-secondary);
  font-size: 23rpx;
}
.previous-members {
  margin-top: 20rpx;
}
.previous-member {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20rpx;
  padding: 18rpx 0;
  border-bottom: 1px solid #d4e3d8;
}
.previous-name {
  color: var(--ui-text);
  font-size: 26rpx;
  font-weight: 600;
  overflow-wrap: break-word;
}
.previous-balance {
  display: block;
  margin-top: 8rpx;
  color: var(--ui-secondary);
  font-size: 24rpx;
}
.debt {
  color: var(--ui-danger);
}
.previous-link {
  flex-shrink: 0;
  color: var(--ui-primary);
  font-size: 22rpx;
}
.previous-note {
  display: block;
  margin-top: 20rpx;
  color: var(--ui-secondary);
  font-size: 23rpx;
  line-height: 1.7;
}
</style>
