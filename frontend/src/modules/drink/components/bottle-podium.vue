<template>
  <view v-if="hasLeaders" class="podium-section">
    <view class="podium-head">
      <view class="podium-title-wrap">
        <text class="podium-title">酒王领奖台</text>
        <text class="podium-caption">手动划掉一瓶，才计 1 瓶</text>
      </view>
      <text class="podium-total">已划 {{ totalBottles }} 瓶</text>
    </view>
    <view class="podium-stage">
      <view
        v-for="slot in slots"
        :key="slot.rank"
        class="podium-column"
        :class="`column-${slot.rank}`"
      >
        <view v-if="slot.member" class="podium-person">
          <view class="avatar-ring" :class="`ring-${slot.rank}`">
            <UiAvatar
              :name="slot.member.nickname"
              :src="slot.member.avatarUrl"
              size="small"
              :tone="slot.member.isGuest ? 'warm' : 'green'"
            />
          </view>
          <text class="podium-name">{{ slot.member.nickname }}</text>
        </view>
        <view v-else class="podium-person podium-person-empty">
          <text>虚位</text>
        </view>
        <view
          v-if="slot.member"
          class="podium-block"
          :class="`block-${slot.rank}`"
        >
          <text class="podium-rank">NO.{{ slot.rank }}</text>
          <view class="podium-count-row">
            <text class="podium-count">{{ slot.member.clearedBottles }}</text>
            <text class="podium-unit">瓶</text>
          </view>
        </view>
        <view v-else class="podium-block-empty" />
      </view>
    </view>
  </view>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import UiAvatar from '@/components/ui/ui-avatar.vue'
import { buildPodiumSlots } from '@/modules/drink/domain'
import type { MemberScore } from '@/types/api'

const props = defineProps<{ members: MemberScore[] }>()

const slots = computed(() => buildPodiumSlots(props.members))
const hasLeaders = computed(() => slots.value.some((slot) => slot.member))
const totalBottles = computed(() =>
  props.members.reduce(
    (total, member) => total + Math.max(0, member.clearedBottles || 0),
    0,
  ),
)
</script>
<style scoped>
.podium-section {
  position: relative;
  margin-top: 24rpx;
  padding: 28rpx 24rpx 24rpx;
  overflow: hidden;
  border: 1px solid rgba(255, 255, 255, 0.9);
  border-radius: 28rpx;
  background:
    radial-gradient(ellipse at 50% 12%, rgba(255, 250, 229, 0.92), transparent 42%),
    linear-gradient(145deg, rgba(237, 248, 240, 0.94), rgba(214, 233, 221, 0.78));
  box-shadow:
    inset 0 2rpx 0 rgba(255, 255, 255, 0.96),
    0 14rpx 38rpx rgba(28, 70, 48, 0.075);
}
.podium-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16rpx;
}
.podium-title-wrap {
  min-width: 0;
}
.podium-title {
  display: block;
  color: var(--ui-primary);
  font-size: 31rpx;
  font-weight: 650;
}
.podium-caption {
  display: block;
  margin-top: 6rpx;
  color: var(--ui-secondary);
  font-size: 21rpx;
}
.podium-total {
  flex: none;
  padding: 8rpx 14rpx;
  color: var(--ui-primary);
  font-size: 21rpx;
  font-weight: 600;
  background: rgba(255, 255, 255, 0.7);
  border: 1px solid rgba(255, 255, 255, 0.92);
  border-radius: 14rpx;
}
.podium-stage {
  display: grid;
  grid-template-columns: 1fr 1.14fr 1fr;
  gap: 12rpx;
  align-items: end;
  height: 340rpx;
  margin-top: 22rpx;
  padding: 0 8rpx;
}
.podium-column {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-end;
  height: 100%;
  min-width: 0;
}
.podium-person {
  display: flex;
  flex-direction: column;
  align-items: center;
  width: 100%;
  min-width: 0;
  margin-bottom: 12rpx;
}
.avatar-ring {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 5rpx;
  border-radius: 26rpx;
  background: rgba(255, 255, 255, 0.76);
  box-shadow: 0 5rpx 14rpx rgba(31, 79, 53, 0.1);
}
.ring-1 {
  background: linear-gradient(145deg, #fff3c9, #dfbd6a);
  box-shadow:
    0 0 0 4rpx rgba(255, 247, 215, 0.68),
    0 8rpx 20rpx rgba(146, 109, 40, 0.18);
}
.ring-2 {
  background: linear-gradient(145deg, #f7fffb, #b9d6c8);
}
.ring-3 {
  background: linear-gradient(145deg, #fff6ec, #d9b08e);
}
.podium-name {
  display: block;
  width: 100%;
  margin-top: 10rpx;
  overflow: hidden;
  color: var(--ui-text);
  font-size: 23rpx;
  font-weight: 600;
  text-align: center;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.podium-person-empty {
  color: rgba(111, 129, 120, 0.42);
  font-size: 20rpx;
}
.podium-block {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  width: 100%;
  color: #fff;
  border: 1px solid rgba(255, 255, 255, 0.48);
  border-bottom: 0;
  border-radius: 18rpx 18rpx 0 0;
  box-shadow:
    inset 0 2rpx 0 rgba(255, 255, 255, 0.26),
    0 -4rpx 18rpx rgba(26, 67, 46, 0.06);
}
.block-1 {
  height: 162rpx;
  background: linear-gradient(160deg, #34765b, #194c3a);
}
.block-2 {
  height: 118rpx;
  background: linear-gradient(160deg, #7daa94, #557f6c);
}
.block-3 {
  height: 86rpx;
  background: linear-gradient(160deg, #c49870, #9f7250);
}
.podium-rank {
  color: rgba(255, 255, 255, 0.72);
  font-size: 18rpx;
  font-weight: 600;
}
.podium-count-row {
  display: flex;
  align-items: baseline;
  gap: 4rpx;
  margin-top: 3rpx;
}
.podium-count {
  font-size: 40rpx;
  font-weight: 700;
  line-height: 1;
}
.podium-unit {
  font-size: 20rpx;
}
.podium-block-empty {
  width: 100%;
  height: 38rpx;
  border: 1px dashed rgba(111, 129, 120, 0.22);
  border-bottom: 0;
  border-radius: 16rpx 16rpx 0 0;
}
</style>
