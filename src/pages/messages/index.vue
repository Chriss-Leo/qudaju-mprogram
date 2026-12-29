<script setup lang="ts">
import { computed, ref, watch } from "vue";
import FlowShell from "../../components/FlowShell.vue";
import FlowAvatar from "../../components/FlowAvatar.vue";
import UiIcon from "../../components/UiIcon.vue";
import { useInbox, markNotices, person, timestamp } from "../../stores/chat";
import { flowError, openFlow } from "../../utils/flow-navigation";
import { onShow, onHide } from "@dcloudio/uni-app";
const tab = ref("聊天");
const tabs = ["聊天", "通知", "邀请"];
const { inbox, refresh, error, loading } = useInbox();
const invites = computed(() => inbox.value.threads.filter(t => t.incoming));
const chats = computed(() => inbox.value.threads.filter(t => t.status === "accepted"));
const dots = computed<Record<string,boolean>>(() => ({
  聊天: chats.value.some(t => t.unread > 0),
  通知: inbox.value.notices.some(n => !n.seen),
  邀请: invites.value.some(t => !t.seen && t.status === "pending" && !t.closed),
}));
const visible = ref(false);
onShow(() => { visible.value = true; });
onHide(() => { visible.value = false; });
watch([tab, inbox, visible], () => {
  if (tab.value === "通知" && visible.value) markNotices().catch(flowError);
});
</script>
<template>
  <FlowShell title="消息">
    <template #top><view class="flow-tabs"><button v-for="item in tabs" :key="item" class="flow-tab" :class="{ 'flow-tab--active': tab === item }" @tap="tab = item">{{ item }}<text v-if="dots[item]" class="message-dot" /></button></view></template>
    <view class="flow-content">
      <button v-if="error" class="flow-button" @tap="refresh">{{ error }} · 重试</button>
      <view v-else-if="loading && !inbox.threads.length && !inbox.notices.length" class="flow-empty">正在加载消息</view>
      <template v-else-if="tab === '邀请'">
        <view v-for="i in invites" :key="i.id" class="flow-card invitation-row">
          <view class="message-identity"><FlowAvatar :person="person(i)" /><view class="message-titles"><text class="flow-name message-name">{{ i.nickname }}</text><text class="message-heading">邀请你聊一聊</text></view><text class="flow-badge message-status" :class="{ 'flow-badge--neutral': i.status !== 'pending' || i.closed }">{{ i.closed ? i.status === 'accepted' ? '已关闭' : '已失效' : i.status === 'accepted' ? '已接受' : i.status === 'rejected' ? '已拒绝' : '待回应' }}</text></view>
          <view class="message-details"><view class="message-details__copy"><text class="message-activity">{{ i.title }}</text><text class="flow-muted message-note">{{ i.note }}</text></view><button class="flow-button message-action" @tap="openFlow(i.status === 'accepted' ? 'chat' : 'chat-invitation', i.id)">{{ i.status === 'accepted' ? '查看聊天' : '查看邀请' }}</button></view>
        </view>
        <view v-if="!invites.length" class="flow-empty"><text>暂时没有聊天邀请</text><text>报名活动后，局主可以邀请你交流。</text></view>
        <view class="flow-notice message-explanation"><UiIcon name="info" tone="muted" /><text>接受邀请后才可聊天；活动结束或退出后停止发送。</text></view>
      </template>
      <template v-else-if="tab === '聊天'">
        <button v-for="i in chats" :key="i.id" class="conversation-row" @tap="openFlow('chat', i.id)"><FlowAvatar :person="person(i)" /><view class="flow-copy"><text class="flow-name">{{ i.nickname }}</text><text class="flow-muted conversation-preview">{{ i.lastText || '邀请已接受，可以开始交流。' }}</text><text class="flow-muted">{{ i.title }} · {{ timestamp(i.updatedAt) }}</text></view><text v-if="i.unread" class="flow-badge">{{ i.unread }}</text><text v-if="i.closed" class="flow-muted">已关闭</text></button>
        <view v-if="!chats.length" class="flow-empty"><text>还没有开启的聊天</text><text>接受局主的邀请后，会话会出现在这里。</text></view>
      </template>
      <template v-else>
        <button v-for="n in inbox.notices" :key="n.id" class="conversation-row" @tap="openFlow('service-detail', n.groupId)">
          <UiIcon name="info" />
          <view class="flow-copy"><text class="flow-name">{{ n.body }}</text><text class="flow-muted">{{ n.title }} · {{ timestamp(n.createdAt) }}</text></view>
        </button>
        <view v-if="!inbox.notices.length" class="flow-empty"><text>暂无活动通知</text><text>报名、审核和活动变更会显示在这里。</text></view>
      </template>
    </view>
  </FlowShell>
</template>
<style scoped lang="scss">
.message-dot { width: 12rpx; height: 12rpx; margin-left: 12rpx; border-radius: $radius-v50percent; background: $color-accent; }
.invitation-row { padding: 24rpx; }
.message-identity { display: flex; align-items: center; gap: 20rpx; }
.message-titles { display: flex; flex: 1; min-width: 0; flex-direction: column; gap: 8rpx; }
.message-name { overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.message-status { flex-shrink: 0; align-self: flex-start; }
.message-heading { font-size: $font-size-v27rpx; font-weight: $font-weight-v600; line-height: $line-height-v1p5; }
.message-details { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: center; gap: 18rpx; margin-top: 22rpx; }
.message-details__copy { min-width: 0; }
.message-activity { display: block; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: $color-textSecondary; font-size: $font-size-v24rpx; line-height: $line-height-v1p5; }
.message-note { margin-top: 10rpx; overflow-wrap: anywhere; }
.message-action { width: auto; padding: 10rpx 16rpx; }
.message-explanation :deep(.ui-icon) { width: 32rpx; height: 32rpx; }
.message-explanation text { min-width: 0; }
.conversation-row { display: flex; align-items: flex-start; gap: 20rpx; width: 100%; padding: 28rpx 0; margin: 0; text-align: left; background: transparent; border-radius: $radius-v0; border-bottom: 1rpx solid $color-border; }
.conversation-preview { overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.conversation-row::after { border: 0; }
</style>
