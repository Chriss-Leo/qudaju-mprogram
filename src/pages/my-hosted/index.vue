<script setup lang="ts">
// #ifdef MP-WEIXIN
import { useSubscriptions } from "../../stores/subscriptions";
import WechatReminders from "../../components/WechatReminders.vue";
useSubscriptions();
// #endif
import { computed, ref, watch } from "vue";
import { onShow } from "@dcloudio/uni-app";
import { authState } from "../../stores/auth";
import { library, type Published } from "../../stores/publish";
import FlowShell from "../../components/FlowShell.vue";
import ActivityContext from "../../components/ActivityContext.vue";
import { endGroup, getGroup, meetupState } from "../../stores/meetups";
import { flowError, openFlow } from "../../utils/flow-navigation";
import { usePosts, confirmChange } from "../../stores/online";
const { items, error, refresh, loading } = usePosts("hosted");
const posts = ref<Published[]>([]);
function refreshPosts() {
  const user = authState.session?.user.id;
  posts.value = user ? library(user).posts : [];
}
onShow(refreshPosts);
watch(() => authState.session?.user.id, refreshPosts);
const group = computed(() => getGroup("my-game"));
const ended = computed(() => meetupState.ended.includes("my-game"));
const waiting = computed(() => meetupState.registrations.filter(r => r.groupId === "my-game" && r.status === "review").length);
function finish() { uni.showModal({ title: "结束这个局？", content: "结束后停止报名及聊天发送，已接受的聊天记录保留可读。此操作不能撤销。", success: result => { if (result.confirm) try { endGroup("my-game"); } catch (error) { flowError(error); } } }); }
</script>
<template><FlowShell title="我发起的"><view class="flow-content">
  <button v-if="error" class="flow-button" @tap="refresh">{{ error }} · 重试</button>
  <view v-for="item in items" :key="item.id" class="flow-card">
    <ActivityContext :group-id="item.id" />
    <view class="hosted-summary">
      <text class="flow-badge">{{ item.cancelled ? '已取消' : item.ended ? '已结束' : item.closed ? '报名截止' : '招募中' }}</text>
      <text>{{ item.joined }} / {{ item.capacity }} 人报名</text>
    </view>
    <!-- #ifdef MP-WEIXIN -->
    <WechatReminders v-if="!item.closed && !item.cancelled && !item.ended" :meetup-id="item.id" status="host" />
    <!-- #endif -->
    <view class="flow-actions">
      <template v-if="!item.cancelled && !item.ended">
        <button class="flow-button flow-button--muted" @tap="confirmChange(item.id,'cancel',refresh)">取消活动</button>
        <button v-if="!item.closed" class="flow-button" @tap="openFlow('publish',item.id)">编辑</button>
      </template>
      <button class="flow-button" @tap="openFlow('group-members',item.id)">管理报名</button>
    </view>
  </view>
  <button v-for="post in posts" :key="post.id" class="flow-card flow-row local-post" @tap="openFlow('publish', post.id)">
    <image v-if="post.pictures.length" :src="post.pictures[0]" mode="aspectFill" />
    <view class="flow-copy">
      <text class="flow-badge">仅本机</text>
      <text class="flow-name">{{ post.title }}</text>
      <text class="flow-muted">{{ post.start }} · {{ post.area }}</text>
    </view>
  </button>
  <view v-if="group" class="flow-card"><ActivityContext group-id="my-game" /><view class="hosted-summary"><text class="flow-badge" :class="{ 'flow-badge--neutral': ended }">{{ ended ? '已结束' : '招募中' }}</text><text>{{ group.joined }} / {{ group.capacity }} 人报名 · {{ waiting }} 个待审核</text></view><view class="flow-actions"><button v-if="!ended" class="flow-button flow-button--muted" @tap="finish">结束活动</button><button class="flow-button" @tap="openFlow('group-members', 'my-game')">管理报名成员</button></view></view><view v-else-if="!posts.length && !items.length && !error && !loading" class="flow-empty"><text>还没有发起活动</text><text>你发布的活动会出现在这里。</text></view><view v-if="group" class="flow-notice">活动与成员为本地记录，用于体验报名管理流程。</view></view></FlowShell></template>
<style scoped lang="scss">
.local-post { background: $color-white; text-align: left; color: $color-text; overflow-wrap: anywhere; line-height: $line-height-v1p5; }
.local-post image { width: 144rpx; height: 144rpx; border-radius: $radius-v20rpx; }
.hosted-summary { display: flex; flex-wrap: wrap; gap: 16rpx; align-items: center; margin-top: 26rpx; color: $color-textMuted; font-size: $font-size-v25rpx; line-height: $line-height-v1p5; }
</style>
