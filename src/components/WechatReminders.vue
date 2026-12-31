<script setup lang="ts">
import { computed } from "vue";
import { labels, reminders, subscribe, subscribing } from "../stores/subscriptions";
const props = defineProps<{ meetupId: string; status: string; hasThread?: boolean; startOnly?: boolean }>();
const items = computed(() => reminders(props.meetupId, props.status, !!props.hasThread)
  .filter(item => !props.startOnly || item.topic === "start"));
const pending = computed(() => items.value.some(item => !item.active));
const summary = computed(() => items.value.map(item => labels[item.topic] + (item.active ? '（已订阅）' : '')).join('、'));
</script>

<template>
  <view v-if="items.length" class="reminders">
    <view class="flow-copy">
      <text class="flow-name">微信提醒</text>
      <text class="flow-muted">{{ summary }}</text>
    </view>
    <button v-if="pending" class="flow-button" :disabled="subscribing" @tap="subscribe(items)">订阅一次</button>
  </view>
</template>

<style scoped lang="scss">
.reminders { display: flex; gap: 16rpx; align-items: center; margin-top: 24rpx; }
.reminders text { display: block; }
</style>
