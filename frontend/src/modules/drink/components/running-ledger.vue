<template>
  <view class="ledger-frame">
    <scroll-view
      scroll-x
      class="ledger-scroll"
      :scroll-into-view="focusMember ? `ledger-member-${focusMember}` : ''"
    >
      <view
        class="ledger-table"
        :style="{ width: `${Math.max(ledgers.length * 224, 640)}rpx` }"
      >
        <view
          v-for="ledger in ledgers"
          :key="ledger.member.userId"
          class="ledger-column"
          :id="`ledger-member-${ledger.member.userId}`"
          :class="{ focused: focusMember === ledger.member.userId }"
        >
          <view class="column-head">
            <UiAvatar
              :name="ledger.member.nickname"
              :src="ledger.member.avatarUrl"
              size="small"
              :tone="ledger.member.isGuest ? 'warm' : 'green'"
            />
            <text class="member-name">{{ ledger.member.nickname }}</text>
            <text class="member-role">
              {{
                ledger.member.role === 'owner'
                  ? '房主'
                  : ledger.member.isGuest
                    ? '代记'
                    : '成员'
              }}
            </text>
          </view>
          <view class="entries">
            <view v-if="initialScore" class="entry initial">
              <text class="entry-number">{{ initialScore }}</text>
              <text class="entry-detail">初始</text>
            </view>
            <text
              v-if="!ledger.entries.length && !initialScore"
              class="no-entries"
            >
              还没记账
            </text>
            <view
              v-for="entry in ledger.entries"
              :key="entry.id"
              class="entry"
              :class="{ 'bottle-entry': entry.kind === 'bottle' }"
            >
              <view v-if="entry.kind === 'bottle'" class="bottle-rule">
                <view />
                <text>划 1 瓶 · {{ entry.delta }}</text>
                <view />
              </view>
              <text class="entry-number" :class="{ debt: entry.balance < 0 }">
                {{ entry.balance }}
              </text>
              <text v-if="entry.kind !== 'bottle'" class="entry-detail">
                {{ entry.delta > 0 ? '+' : '' }}{{ entry.delta }}
              </text>
            </view>
          </view>
          <view class="column-foot">
            <text class="balance-label">{{ ledger.member.balance < 0 ? '还欠' : '还剩' }}</text>
            <text
              class="balance-number"
              :class="{ debt: ledger.member.balance < 0 }"
            >
              {{ Math.abs(ledger.member.balance) }}
              <text>{{ unitName }}</text>
            </text>
            <view v-if="canScore" class="column-actions">
              <UiButton size="small" @click="emit('score', ledger.member)">
                ＋ 记一笔
              </UiButton>
              <UiButton
                size="small"
                variant="secondary"
                @click="emit('bottle', ledger.member)"
              >
                划掉一瓶
              </UiButton>
            </view>
          </view>
        </view>
      </view>
    </scroll-view>
    <view class="ledger-note">
      <text>{{ bottleSize }} {{ unitName }} = 1 瓶 · 有横线的那笔是划瓶</text>
      <text v-if="members.length > 2">左右滑动看全桌</text>
    </view>
  </view>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import UiAvatar from '@/components/ui/ui-avatar.vue'
import UiButton from '@/components/ui/ui-button.vue'
import { buildLedger } from '@/modules/drink/ledger'
import type { DrinkRecord, MemberScore } from '@/types/api'
const props = defineProps<{
  focusMember?: number
  members: MemberScore[]
  records: DrinkRecord[]
  initialScore: number
  bottleSize: number
  unitName: string
  canScore: boolean
}>()
const emit = defineEmits<{
  (e: 'score', member: MemberScore): void
  (e: 'bottle', member: MemberScore): void
}>()
const ledgers = computed(() =>
  buildLedger(props.members, props.records, props.initialScore),
)
</script>
<style scoped>
.focused {
  background: #f4f8f4;
}
.ledger-frame {
  overflow: hidden;
  border: 1px solid var(--ui-border);
  border-radius: 32rpx;
  background: #fff;
  box-shadow: 0 4rpx 20rpx rgba(23, 51, 36, 0.035);
}
.ledger-scroll {
  width: 100%;
}
.ledger-table {
  display: flex;
  min-width: 100%;
  align-items: stretch;
}
.ledger-column {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
  padding: 24rpx 16rpx 20rpx;
  border-right: 1px solid var(--ui-border);
}
.ledger-column:last-child {
  border-right: 0;
}
.column-head {
  display: flex;
  flex-direction: column;
  align-items: center;
  min-height: 158rpx;
  padding-bottom: 20rpx;
  border-bottom: 2rpx solid #dce7df;
}
.member-name {
  display: block;
  max-width: 100%;
  margin-top: 16rpx;
  font-size: 27rpx;
  font-weight: 600;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.member-role {
  margin-top: 6rpx;
  color: var(--ui-muted);
  font-size: 20rpx;
}
.entries {
  flex: 1;
  min-height: 132rpx;
  padding: 20rpx 4rpx;
}
.entry {
  position: relative;
  min-height: 68rpx;
  text-align: center;
}
.entry-number {
  display: inline-block;
  color: var(--ui-primary);
  font-size: 38rpx;
  line-height: 1.7;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
}
.entry-detail {
  display: inline-block;
  margin-left: 10rpx;
  color: var(--ui-muted);
  font-size: 20rpx;
}
.initial .entry-number {
  color: var(--ui-secondary);
}
.no-entries {
  display: block;
  margin: 24rpx 0;
  color: var(--ui-muted);
  font-size: 23rpx;
  text-align: center;
}
.bottle-rule {
  display: flex;
  align-items: center;
  gap: 6rpx;
  margin: 4rpx 0 6rpx;
}
.bottle-rule view {
  flex: 1;
  height: 2rpx;
  background: #879c8c;
}
.bottle-rule text {
  color: var(--ui-secondary);
  font-size: 18rpx;
  white-space: nowrap;
}
.bottle-entry {
  margin-bottom: 10rpx;
}
.column-foot {
  padding-top: 20rpx;
  border-top: 1px solid var(--ui-border);
  text-align: center;
}
.balance-label {
  display: block;
  color: var(--ui-secondary);
  font-size: 21rpx;
}
.balance-number {
  display: block;
  margin-top: 8rpx;
  color: var(--ui-primary);
  font-size: 40rpx;
  font-weight: 650;
  font-variant-numeric: tabular-nums;
}
.balance-number text {
  margin-left: 6rpx;
  font-size: 21rpx;
  font-weight: 400;
}
.debt {
  color: var(--ui-danger);
}
.column-actions {
  display: flex;
  flex-direction: column;
  gap: 12rpx;
  margin-top: 20rpx;
}
.ledger-note {
  display: flex;
  flex-wrap: wrap;
  gap: 8rpx;
  justify-content: space-between;
  padding: 20rpx 24rpx;
  color: var(--ui-secondary);
  background: var(--ui-inset);
  border-top: 1px solid var(--ui-border);
  font-size: 21rpx;
  line-height: 1.6;
}
</style>
