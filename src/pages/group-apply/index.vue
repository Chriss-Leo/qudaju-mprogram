<script setup lang="ts">
import type { Consent } from "../../stores/subscriptions";
import { usePosts, online, change, isRemote } from "../../stores/online";
import { registrationView } from "../../utils/registration-view";
import { computed, ref, watch } from "vue";
import { useFlowId } from "../../utils/use-flow-id";
import FlowShell from "../../components/FlowShell.vue";
import ActivityContext from "../../components/ActivityContext.vue";
import { applyToGroup, getGroup } from "../../stores/meetups";
import { flowError } from "../../utils/flow-navigation";
// #ifdef MP-WEIXIN
import { useSubmitSubscriptions } from "../../stores/subscriptions";
const askForReminders = useSubmitSubscriptions();
// #endif
const id = useFlowId("group-apply"); const note = ref(""); const submitting = ref(false);
const { loading, error } = usePosts("", id);
const post = computed(() => online[id.value]);
const group = computed(() => getGroup(id.value));
const info = computed(() => group.value && registrationView(group.value));
watch(id, () => { note.value = ""; });
const unavailable = computed(() => {
  if (!isRemote(id.value)) return false;
  const p = post.value;
  return !p || p.closed || p.own || p.cancelled || p.ended || p.joined >= p.capacity ||
    !["", "withdrawn", "rejected"].includes(p.status);
});
async function submit() {
  if (submitting.value || loading.value || unavailable.value) return;
  submitting.value = true;
  try {
    const item = post.value;
    if (isRemote(id.value) && item) {
      let subscriptions: Consent[] | undefined;
      // #ifdef MP-WEIXIN
      subscriptions = await askForReminders(item);
      if (id.value !== item.id || item.revision !== post.value?.revision || unavailable.value) {
        throw Error("活动状态已变化，请重新确认");
      }
      // #endif
      await change(item.id, "apply", { note: note.value, subscriptions });
    } else {
      applyToGroup(id.value, note.value);
    }
    uni.redirectTo({ url: "/pages/my-registrations/index" });
  } catch (error) {
    flowError(error);
  } finally {
    submitting.value = false;
  }
}
</script>
<template>
  <FlowShell title="确认报名" fallback="/pages/groups/index">
    <view v-if="group" class="flow-content">
      <ActivityContext :group-id="id" />
      <view class="apply-copy">
        <view class="apply-summary">
          <text class="flow-name">{{ group.fund ? '活动基金' : '活动费用' }}</text>
          <text class="flow-name">{{ group.fund ? '¥' + group.fund + ' / 人' : '免费' }}</text>
        </view>
        <text v-if="group.fund" class="flow-muted">{{ post?.usage || '此示例未提供基金用途和包含项目。' }}</text>
        <text class="flow-muted">{{ info?.rule }}</text>
      </view>
      <view class="apply-copy">
        <text class="flow-name">给局主留言（选填）</text>
        <textarea v-model="note" class="apply-note" :maxlength="120" placeholder="可以说说你的兴趣、经验或期待" />
        <text class="flow-muted apply-count">{{ note.length }} / 120</text>
      </view>
    </view>
    <view v-else class="flow-empty"><text>{{ loading ? '加载中' : error || '未找到这个活动' }}</text><text>返回列表，选择其他同城活动。</text></view>
    <template v-if="group" #footer>
      <text v-if="post" class="flow-muted apply-local">{{ post.feeCents ? '将提交真实报名，暂不支持在线付款。' : '确认后将向局主提交报名信息。' }}</text>
      <text v-else class="flow-muted apply-local">仅在本机演示，不会发送真实申请或扣款。</text>
      <button class="flow-button action-accent" :disabled="submitting || loading || unavailable" @tap="submit">
        {{ group.admission === '局主审核' ? '提交报名申请' : group.fund ? '提交报名，待付款' : '确认加入' }}
      </button>
    </template>
  </FlowShell>
</template>
<style scoped lang="scss">
.apply-copy { margin: 40rpx 0; }
.apply-note { box-sizing: border-box; width: 100%; height: 240rpx; margin-top: 24rpx; padding: 24rpx; color: $color-text; background: $color-input; border-radius: $radius-v24rpx; font-size: $font-size-v28rpx; line-height: $line-height-v1p6; }
.apply-summary { display: flex; justify-content: space-between; }
.apply-count { text-align: right; }
.apply-local { margin: 0 0 16rpx; text-align: center; }
</style>
