<script setup lang="ts">
import BottomSheet from "./BottomSheet.vue";
import FlowAvatar from "./FlowAvatar.vue";
defineProps<{
  person: { nickname: string; avatar: string; hostedCount?: number };
  role: string;
  activity: string;
  note?: string;
}>();
defineEmits<{ close: [] }>();
</script>
<template>
  <BottomSheet visible title="用户信息" @close="$emit('close')">
    <view class="flow-row identity">
      <FlowAvatar :person="{ id: role, nickname: person.nickname, avatar: person.avatar }" />
      <view class="flow-copy">
        <text class="flow-name">{{ person.nickname }}</text>
        <text v-if="person.hostedCount != null" class="flow-muted">已发起 {{ person.hostedCount }} 场组局</text>
      </view>
      <text class="flow-badge">{{ role }}</text>
    </view>
    <view class="context">
      <text class="flow-muted">本次活动</text>
      <text class="flow-name">{{ activity }}</text>
      <template v-if="note">
        <text class="flow-muted note">报名留言</text>
        <text class="flow-name">{{ note }}</text>
      </template>
    </view>
  </BottomSheet>
</template>
<style scoped lang="scss">
.identity { padding: 30rpx 0; }
.context { border-top: 1rpx solid $color-border; padding: 16rpx 0 32rpx; }
.flow-name { overflow-wrap: anywhere; }
.note { margin-top: 24rpx; }
</style>
