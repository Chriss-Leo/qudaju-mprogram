<script setup lang="ts">
import { computed, onUnmounted, ref } from "vue";
import type { Form } from "../stores/publish";
import { regionCity } from "../utils/location";
import { theme } from "../theme";
import UiIcon from "./UiIcon.vue";

const props = defineProps<{ form: Form; address: string; visibility: string }>();
const emit = defineEmits<{ change: [patch: Partial<Form>]; pick: [] }>();
const f = computed(() => props.form);
const note = computed({ get: () => f.value.meeting, set: (meeting: string) => emit("change", { meeting }) });
const cityText = computed({ get: () => f.value.city, set: (city: string) => emit("change", { city, district: "" }) });
const landmark = computed({
  get: () => f.value.area === f.value.district ? "" : f.value.area,
  set: (value: string) => emit("change", { area: value || f.value.district }),
});
const markers = computed(() => {
  const { latitude, longitude, placeName } = f.value;
  if (latitude == null || longitude == null) return [];
  return [{ id: 1, latitude, longitude, width: 40, height: 50, iconPath: "/static/ui-icons/map-pin.png",
    callout: { content: Array.from(placeName).length > 12 ? Array.from(placeName).slice(0,12).join("") + "…" : placeName,
      color: theme.colors.white, bgColor: theme.colors.primary, padding: 8, borderRadius: 9, display: "ALWAYS" as const } }];
});
const publicArea = computed(() => {
  const { city, area } = f.value;
  return city && !area.startsWith(city) ? city + " · " + area : area;
});
let active = true;
onUnmounted(() => { active = false; });
const noPoint = { latitude: undefined, longitude: undefined, placeName: "" };
function confirmChange(title: string, content: string, patch: Partial<Form>) {
  uni.showModal({ title, content, confirmText: "确认更改", success: r => {
    if (active && r.confirm) emit("change", patch);
  } });
}
function removePoint() {
  confirmChange("移除地图标记？", "将保留文字说明。移除后无法导航或按距离找到这场活动。", noPoint);
}
// #ifdef MP-WEIXIN
function setRegion(event: { detail: { value: string[] } }) {
  const region = event.detail.value;
  if (region.length !== 3) return;
  const city = regionCity(region);
  const district = region[2];
  const old = f.value;
  if (old.city === city && old.district === district) return;
  const changed = !!old.city && (old.city !== city || (!!old.district && old.district !== district));
  if (changed && (old.placeName || old.meeting || old.area !== old.district)) {
    confirmChange("更换公开区域？", "请核对新区域与集合地点是否一致。地图标记和碰面说明会保留，公开区域将显示为" + district + "。",
      { city, district, area: district });
  } else {
    emit("change", { city, district, area: changed || !old.area || old.area === old.district ? district : old.area });
  }
}
// #endif
</script>

<template>
  <view class="places">
    <!-- #ifdef MP-WEIXIN -->
    <map v-if="markers.length" class="map" :latitude="f.latitude" :longitude="f.longitude"
      :markers="markers" :scale="16" :enable-zoom="false" :enable-scroll="false" :show-location="false" />
    <!-- #endif -->
    <view class="place-panel" :class="{ pinned: markers.length }">
      <view class="audience"><UiIcon name="lock" />{{ visibility }}可见</view>
      <view class="place-row">
        <text class="place-name">{{ f.placeName || '集合地点' }}</text>
        <!-- #ifdef MP-WEIXIN -->
        <button @tap="emit('pick')"><UiIcon name="edit" />{{ f.placeName ? '重新选点' : '地图选点' }}</button>
        <!-- #endif -->
      </view>
      <text v-if="f.placeName && address && address !== f.placeName" class="hint">{{ address }}</text>
      <view class="place-row label">
        <view>{{ f.placeName ? '碰面说明' : '具体地址与碰面说明' }}<text v-if="f.placeName" class="hint">　选填</text></view>
        <button v-if="f.placeName" class="remove-point" @tap="removePoint">移除标记</button>
      </view>
      <textarea class="entry note" v-model="note" :maxlength="-1" :cursor-spacing="80"
        :placeholder="f.placeName ? '例如，在武康路一侧的咖啡店门口集合' : '例如，静安寺地铁站 2 号口出站后左侧集合'" />
      <view class="place-row public-title">
        <text>公开范围</text><view class="hint"><UiIcon name="eye" tone="muted" />所有人可见</view>
      </view>
      <!-- #ifdef MP-WEIXIN -->
      <picker mode="region" @change="setRegion">
        <view class="region entry">
          <UiIcon name="location" />
          <text class="flow-copy">{{ f.city ? [f.city, f.district].filter(Boolean).join(' · ') : '选择城市和区县' }}</text>
          <view class="modify">{{ f.city ? '更换' : '选择' }}<UiIcon name="chevron" /></view>
        </view>
      </picker>
      <!-- #endif -->
      <!-- #ifndef MP-WEIXIN -->
      <input class="entry" v-model="cityText" :disabled="!!f.placeName" placeholder="活动城市，例如上海" :maxlength="40" />
      <!-- #endif -->
      <input v-if="(!f.district && !f.placeName) || (!!f.area && f.area !== f.district)" class="entry landmark" v-model="landmark" :cursor-spacing="80"
        placeholder="公开区域或地标，例如静安寺商圈" :maxlength="-1" />
      <text class="hint preview">{{ f.area ? '活动列表只显示「' + publicArea + '」' : '请勿填写门牌号等私密信息' }}</text>
    </view>
  </view>
</template>

<style scoped lang="scss">
.places { color: $color-text; overflow-wrap: anywhere; }
.map { width: 100%; height: 448rpx; }
.place-panel { position: relative; background: $color-white; padding: 42rpx 38rpx; }
.pinned { margin-top: -32rpx; border-radius: $radius-v44rpx_44rpx_0_0; }
.place-row, .audience, .public-title .hint, .region, .modify, button { display: flex; align-items: center; gap: 10rpx; }
.place-row { justify-content: space-between; min-height: 44px; }
.place-name { font-size: $font-size-v45rpx; font-weight: $font-weight-v600; line-height: $line-height-v1p4; min-width: 0; }
.audience { width: fit-content; font-size: $font-size-v23rpx; font-weight: $font-weight-v500; padding: 8rpx 14rpx; border-radius: $radius-v16rpx; background: $color-tag; color: $color-primary; margin-bottom: 10rpx; }
.places :deep(.ui-icon) { width: 30rpx; height: 30rpx; }
.hint { color: $color-textMuted; font-size: $font-size-v26rpx; font-weight: $font-weight-v400; line-height: $line-height-v1p5; }
button { flex-shrink: 0; margin: 0; padding: 0; color: $color-primary; font-size: $font-size-v27rpx; line-height: $line-height-v1p5; background: transparent; min-height: 44px; }
button::after { border: 0; }
.remove-point { color: $color-textMuted; font-size: $font-size-v24rpx; }
.label { margin-top: 20rpx; font-size: $font-size-v29rpx; font-weight: $font-weight-v600; }
.entry { display: flex; align-items: center; width: 100%; box-sizing: border-box; min-height: 46px; padding: 22rpx 26rpx; font-size: $font-size-v28rpx; background: $color-card; border-radius: $radius-v24rpx; }
.note { display: block; height: 136rpx; line-height: $line-height-v1p5; }
.public-title { border-top: 1rpx solid $color-border; margin: 42rpx 0 10rpx; padding-top: 24rpx; font-size: $font-size-v33rpx; font-weight: $font-weight-v600; }
.region { min-height: 98rpx; }
.modify { color: $color-primary; }
.preview, .landmark { display: block; margin-top: 20rpx; }
</style>
