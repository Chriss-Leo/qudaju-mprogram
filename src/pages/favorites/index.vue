<script setup lang="ts">
import { computed } from "vue";
import FlowShell from "../../components/FlowShell.vue";
import ActivityContext from "../../components/ActivityContext.vue";
import { usePosts, setFavorite, savingFavorite } from "../../stores/online";
import { openFlow } from "../../utils/flow-navigation";

const { items, refresh, error, loading } = usePosts("favorites");
const saved = computed(() => items.value.filter(p => p.favorited && !p.cancelled));
</script>

<template>
  <FlowShell title="我的收藏">
    <view class="flow-content">
      <button v-if="error" class="flow-button" @tap="refresh">{{ error }} · 重试</button>
      <view v-else-if="loading && !saved.length" class="flow-empty">正在加载收藏…</view>
      <template v-else-if="saved.length">
        <view v-for="post in saved" :key="post.id" class="saved-row">
          <ActivityContext :group-id="post.id" />
          <view class="flow-row saved-meta">
            <text class="flow-copy">{{ post.ended ? '已结束' : post.closed ? '已截止' : post.joined >= post.capacity ? '已满员' : '可报名' }} · {{ post.feeCents ? '¥' + post.feeCents / 100 + '/人' : '免费' }}</text>
            <button class="remove" :disabled="savingFavorite(post.id)" :aria-label="'取消收藏' + post.title" @tap="setFavorite(post.id, false)">取消收藏</button>
          </view>
        </view>
      </template>
      <view v-else class="flow-empty">
        <text>还没有收藏的组局</text>
        <text class="flow-muted">在组局详情点「收藏」，下次就能在这里找到。</text>
        <button class="flow-button action-accent discover" @tap="openFlow('groups')">发现同城好局</button>
      </view>
    </view>
  </FlowShell>
</template>

<style scoped lang="scss">
.saved-row + .saved-row { margin-top: 20rpx; }
.saved-meta { padding-left: 20rpx; color: $color-textMuted; font-size: $font-size-v25rpx; }
.remove { margin: 0; padding: 0 20rpx; min-height: 44px; display: flex; align-items: center; background: transparent; color: $color-primary; font-size: $font-size-v25rpx; }
.remove::after { border: 0; }
.discover { margin: 32rpx auto; width: 320rpx; }
</style>
