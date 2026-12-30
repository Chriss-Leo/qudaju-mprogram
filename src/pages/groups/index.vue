<script setup lang="ts">
import { theme } from "../../theme";
import { computed, nextTick, onUnmounted, ref, watch } from "vue";
import { onLoad, onResize, onShow } from "@dcloudio/uni-app";
import AppTabBar from "../../components/AppTabBar.vue";
import GroupFeedCard from "../../components/GroupFeedCard.vue";
import { getGroup } from "../../stores/meetups";
import UiIcon from "../../components/UiIcon.vue";
import BottomSheet from "../../components/BottomSheet.vue";
import { authState } from "../../stores/auth";
import { usePosts } from "../../stores/online";
import { approximatePoint, cityName, regionCity, currentPoint, distanceLabel, within, rank, type Point } from "../../utils/location";
const origin = ref<Point>();
type Source = "device" | "map" | "city";
const source = ref<Source>("city");
const pendingSource = ref<Source>("city");
const devicePoint = ref<Point>();
const mapName = ref("");
const choosing = ref(false);
let sessionVersion = 0;
onUnmounted(() => { sessionVersion++; });
watch(() => authState.session?.user.id, (_, previous) => {
  if (!previous) return;
  sessionVersion++;
  origin.value = devicePoint.value = undefined;
  mapName.value = "";
  source.value = "city";
  locationVisible.value = false;
  appliedFilters.value.distance = "不限";
  if (quickFilter.value === "距离") quickFilter.value = "全部";
}, { flush: "sync" });
const { items, loading, error, refresh } = usePosts("", undefined, origin);
const locationVisible = ref(false);
const filterVisible = ref(false);
const locating = ref(false);
const currentCity = ref("");
const currentArea = ref("");
const locationLabel = computed(() => {
  if (source.value === "device") return "我的位置";
  if (source.value === "map") return mapName.value;
  return currentCity.value ? currentCity.value + (currentArea.value ? " · " + currentArea.value : "") : "全部城市";
});
const regionLabel = computed(() => {
  if (pendingSource.value === "device") return "查看附近组局";
  if (pendingSource.value === "map") return "查看选点附近";
  return "查看" + (draftArea.value || draftCity.value || "全部城市") + "的组局";
});
const regionTarget = ref("");
const draftCity = ref("");
const draftArea = ref("");
const cityInput = computed({ get: () => draftCity.value, set: (city: string) => selectCity(city) });
const cities = computed(() => Array.from(new Set([...items.value.map(p => cityName(p.city || "")), "上海", "北京", "杭州", "广州", "深圳"].filter(Boolean))).slice(0, 5));
const areas = computed(() => Array.from(new Set([...items.value.filter(p => cityName(p.city || "") === draftCity.value).map(p => p.district), draftArea.value].filter(Boolean))));
const quickFilter = ref("全部");
const blankFilters = () => ({ keyword: "", type: "不限", fee: "不限", distance: "不限", time: "不限", admission: "不限" });
const appliedFilters = ref(blankFilters());
const draftFilters = ref(blankFilters());
const filterGroups = [
  { key: "type" as const, label: "类型", options: ["不限", "桌游", "陪拍", "向导", "户外", "交友"] },
  { key: "fee" as const, label: "费用", options: ["不限", "免费", "收费"] },
  { key: "distance" as const, label: "距离", options: ["不限", "1km内", "3km内", "5km内"] },
  { key: "time" as const, label: "时间", options: ["不限", "今天", "明天", "本周"] },
  { key: "admission" as const, label: "报名方式", options: ["不限", "局主审核", "直接加入"] },
];
// 示例场次只提供星期和时刻，按设备本地时间匹配下一场。
const now = ref(new Date());
function matchesTime(time: string, filter: string) {
  if (filter === "不限") return true;
  if (/^\d{4}-/.test(time)) {
    const start = new Date(time.replace(/-/g, "/"));
    const today = new Date(now.value);
    today.setHours(0,0,0,0);
    const days = Math.floor((+start - +today) / 86400000);
    return filter === "本周" ? days >= 0 && days + (today.getDay()+6)%7 < 7 : days === (filter === "今天" ? 0 : 1);
  }
  const match = /^周([一二三四五六日]) (\d{2}):(\d{2})$/.exec(time);
  if (!match) return false;
  const today = (now.value.getDay() + 6) % 7;
  const day = "一二三四五六日".indexOf(match[1]);
  let days = (day - today + 7) % 7;
  if (!days && Number(match[2]) * 60 + Number(match[3]) < now.value.getHours() * 60 + now.value.getMinutes()) days = 7;
  return filter === "本周" ? today + days < 7 : days === (filter === "今天" ? 0 : 1);
}
const hasSearchFilters = computed(() => Object.entries(appliedFilters.value).some(([key, value]) => key === "keyword" ? !!value.trim() : value !== "不限"));
// #ifdef H5
let previousBodyOverflow = "";
watch(filterVisible, (visible) => {
  if (visible) { previousBodyOverflow = document.body.style.overflow; document.body.style.overflow = "hidden"; }
  else document.body.style.overflow = previousBodyOverflow;
});
onUnmounted(() => { if (filterVisible.value) document.body.style.overflow = previousBodyOverflow; });
// #endif
const windowInfo = uni.getWindowInfo();
const pageHeight = ref(windowInfo.windowHeight);
onResize(({ size }) => { if (size) pageHeight.value = size.windowHeight; });
// #ifdef MP-WEIXIN
onLoad(() => {
  source.value = "device";
  void locate(false, true);
});
// #endif
onShow(() => {
  now.value = new Date();
  uni.setNavigationBarColor({ frontColor: "#000000", backgroundColor: theme.colors.white });
});

const statusBarHeight = windowInfo.statusBarHeight || 0;
const menuButtonRect = typeof uni.getMenuButtonBoundingClientRect === "function"
  ? uni.getMenuButtonBoundingClientRect()
  : null;
const menuTop = menuButtonRect?.top || statusBarHeight;
const menuRightReserve = menuButtonRect
  ? Math.max(12, windowInfo.windowWidth - menuButtonRect.left + 8)
  : 17;
const brandBarStyle = {
  "--menu-button-top": `${menuTop}px`,
  "--menu-right-reserve": `${menuRightReserve}px`,
};

const displayedServices = computed(() => {
  const filters = appliedFilters.value;
  const interests = new Set(items.value.filter(p => p.favorited || p.status === "joined").map(p => p.category));
  const result = items.value.filter((item) => {
    if (currentCity.value && cityName(item.city || "") !== currentCity.value) return false;
    if (currentArea.value && item.district !== currentArea.value) return false;
    if (!within(item.distanceM, filters.distance)) return false;
    const group = getGroup(item.id)!;
    if (filters.type !== "不限" && group.category !== filters.type) return false;
    if (filters.fee === "免费" && group.fund !== 0) return false;
    if (filters.fee === "收费" && group.fund === 0) return false;
    if (filters.admission !== "不限" && group.admission !== filters.admission) return false;
    const requestedTime = quickFilter.value === "本周" ? "本周" : filters.time;
    if (!matchesTime(group.time, requestedTime)) return false;
    const keyword = filters.keyword.trim().toLowerCase();
    if (keyword && ![group.title, group.description, group.host, group.category, item.city, item.district, item.area, ...item.tags].join(" ").toLowerCase().includes(keyword)) return false;
    return true;
  });
  if (quickFilter.value === "距离") {
    result.sort((a,b) => (a.distanceM ?? Infinity) - (b.distanceM ?? Infinity));
  } else if (quickFilter.value === "推荐") {
    result.sort((a,b) => rank(b, +now.value, interests) - rank(a, +now.value, interests));
  }
  return result.map(p => ({ id: p.id, distance: origin.value ? distanceLabel(p.distanceM, source.value === "map" ? "距选点" : "距你") : "" }));
});

function openSearch() {
  draftFilters.value = { ...appliedFilters.value };
  filterVisible.value = true;
}
function openService(id: string) { uni.navigateTo({ url: `/pages/service-detail/index?id=${id}` }); }
function openPlaces() {
  pendingSource.value = source.value;
  regionTarget.value = "";
  draftCity.value = currentCity.value;
  draftArea.value = currentArea.value;
  locationVisible.value = true;
}
function selectCity(city: string, district = "") {
  pendingSource.value = "city";
  draftCity.value = cityName(city);
  draftArea.value = district;
  regionTarget.value = "";
  if (draftCity.value) nextTick(() => { regionTarget.value = "districts"; });
}
function selectDevice() {
  pendingSource.value = "device";
  draftCity.value = draftArea.value = "";
}
async function applyRegion() {
  if (pendingSource.value === "device" && !devicePoint.value && !await relocate()) return;
  if (!locationVisible.value) return;
  const previousSource = source.value;
  source.value = pendingSource.value;
  if (source.value === "device" && (previousSource !== "device" || quickFilter.value === "全部")) quickFilter.value = "距离";
  if (source.value !== "map") {
    origin.value = devicePoint.value;
    mapName.value = "";
  }
  if (!origin.value) {
    appliedFilters.value.distance = "不限";
    if (quickFilter.value === "距离") quickFilter.value = "全部";
  }
  currentCity.value = draftCity.value;
  currentArea.value = draftArea.value;
  locationVisible.value = false;
}
function changeRegion(event: { detail: { value: string[] } }) {
  const value = event.detail.value;
  if (value.length === 3) selectCity(regionCity(value), value[2]);
}
async function locate(force = false, silent = false) {
  if (locating.value) return false;
  if (origin.value && !force) return true;
  const version = sessionVersion;
  locating.value = true;
  try {
    const point = await currentPoint(silent);
    if (version !== sessionVersion) return false;
    if (!point) {
      if (silent && source.value === "device" && !origin.value) {
        source.value = "city";
        if (pendingSource.value === "device") pendingSource.value = "city";
      }
      return false;
    }
    devicePoint.value = point;
    if (source.value !== "map") origin.value = point;
    return true;
  } finally { locating.value = false; }
}
async function relocate() {
  if (!await locate(true) || !locationVisible.value) return false;
  selectDevice();
  return true;
}
// #ifdef MP-WEIXIN
async function chooseOnMap() {
  if (choosing.value) return;
  const version = sessionVersion;
  choosing.value = true;
  try {
    const result = await uni.chooseLocation(origin.value ? { ...origin.value } : {});
    if (version !== sessionVersion || !locationVisible.value) return;
    const point = approximatePoint(result);
    if (!point) return uni.showToast({ title: "未获取到选点，请重试", icon: "none" });
    source.value = "map";
    origin.value = point;
    mapName.value = result.name?.trim() || result.address?.trim() || "地图选点";
    currentCity.value = currentArea.value = "";
    quickFilter.value = "距离";
    locationVisible.value = false;
  } catch (e) {
    if (!String((e as { errMsg?: string })?.errMsg).includes("cancel")) {
      uni.showToast({ title: "无法打开地图，可手动选择城市", icon: "none" });
    }
  } finally { choosing.value = false; }
}
// #endif
async function selectQuick(value: string) {
  if (value === "距离" && !await locate()) return;
  now.value = new Date();
  quickFilter.value = value;
  if (value === "全部") appliedFilters.value = blankFilters();
}
function resetFilters() {
  appliedFilters.value = blankFilters();
  quickFilter.value = "全部";
  currentCity.value = currentArea.value = "";
}
async function applyFilters() {
  if (draftFilters.value.distance !== "不限" && !await locate()) return;
  now.value = new Date();
  appliedFilters.value = { ...draftFilters.value };
  quickFilter.value = "全部";
  filterVisible.value = false;
}
</script>

<template>
  <view class="home-page" :style="{ '--groups-page-height': pageHeight + 'px' }" data-design-contract="group-social-feed">
    <view id="activity-discovery" class="activity-discovery">
    <view class="groups-header">
    <view class="discovery-location" :style="brandBarStyle">
      <button aria-label="切换所在区域" @tap="openPlaces"><uni-icons type="location" size="25" :color="theme.colors.text" /><text>{{ locationLabel }}</text><uni-icons type="down" size="14" :color="theme.colors.textMuted" /></button>
    </view>
    <view class="filter-rail">
      <button v-for="item in ['全部', '推荐', '距离', '本周']" :key="item" :class="{ active: quickFilter === item }" @tap="selectQuick(item)">{{ item }}</button>
      <button class="rail-search" :class="{ 'rail-search--filtered': hasSearchFilters }" aria-label="搜索与筛选" @tap="openSearch"><uni-icons type="search" size="25" :color="theme.colors.text" /></button>
    </view>
    </view>
    <scroll-view scroll-y class="groups-scroll">
    <view v-if="error" class="empty-poster"><text>{{ error }}</text><button @tap="refresh">重新加载</button></view>
    <view v-else-if="loading && (origin || !items.length)" class="flow-empty">正在加载活动</view>
    <view v-else-if="displayedServices.length" class="group-feed">
      <text v-if="origin && quickFilter === '推荐'" class="flow-muted">综合直线距离、兴趣、时间和剩余名额推荐</text>
      <text v-else-if="origin && quickFilter === '距离'" class="flow-muted">按直线距离估算排序，未选点的组局排在最后</text>
      <GroupFeedCard
        v-for="item in displayedServices"
        :key="item.id"
        :group-id="item.id"
        :group="getGroup(item.id)!"
        :distance="item.distance"
        @open="openService(item.id)"
      />
    </view>

    <view v-else class="empty-poster">
      <text>暂时没有匹配的活动</text><button @tap="resetFilters">清除筛选，查看全部</button>
    </view>
    </scroll-view>
    </view>

    <AppTabBar active="discover" owner-route="pages/groups/index" />

    <!-- #ifdef H5 -->
    <Teleport to="body">
    <!-- #endif -->
    <BottomSheet :visible="locationVisible" plain title="选择浏览范围" @close="locationVisible = false">
      <scroll-view scroll-y class="region-options" :scroll-into-view="regionTarget" @touchmove.stop>
        <!-- #ifdef MP-WEIXIN -->
        <view class="my-origin" :class="{ 'origin-selected': pendingSource === 'device' }">
          <button class="origin-name" @tap="selectDevice"><UiIcon name="locate" />我的位置</button>
          <button class="more-city" :disabled="locating || choosing" @tap="relocate">{{ locating ? '定位中…' : '重新定位' }}</button>
        </view>
        <!-- #endif -->
        <view class="city-row">
          <text class="flow-name">城市</text>
          <!-- #ifdef MP-WEIXIN -->
          <picker mode="region" @change="changeRegion"><view class="more-city">更多城市<UiIcon name="chevron" /></view></picker>
          <!-- #endif -->
          <!-- #ifndef MP-WEIXIN -->
          <input class="city-input" v-model="cityInput" placeholder="输入其他城市" :maxlength="40" />
          <!-- #endif -->
        </view>
        <view class="area-grid">
          <button :class="{ selected: !draftCity && pendingSource === 'city' }" @tap="selectCity('')"><UiIcon v-if="!draftCity && pendingSource === 'city'" name="check" />全部城市</button>
          <button v-for="city in cities" :key="city" :class="{ selected: city === draftCity }" @tap="selectCity(city)"><UiIcon v-if="city === draftCity" name="check" />{{ city }}</button>
        </view>
        <template v-if="draftCity">
          <view id="districts" class="flow-name">{{ draftCity }} · 区域</view>
          <view class="area-grid">
            <button :class="{ selected: !draftArea }" @tap="draftArea = ''"><UiIcon v-if="!draftArea" name="check" />全城</button>
            <button v-for="area in areas" :key="area" :class="{ selected: draftArea === area }" @tap="draftArea = area"><UiIcon v-if="area === draftArea" name="check" />{{ area }}</button>
          </view>
        </template>
      </scroll-view>
      <view class="region-actions">
        <!-- #ifdef MP-WEIXIN -->
        <button class="flow-button map-select" :disabled="choosing" @tap="chooseOnMap">从地图选择</button>
        <!-- #endif -->
        <button class="flow-button action-accent" :disabled="choosing || (pendingSource === 'device' && locating)" @tap="applyRegion">{{ regionLabel }}</button>
      </view>
    </BottomSheet>

    <view v-if="filterVisible" class="search-overlay" @keydown.esc="filterVisible = false">
      <view class="search-overlay__mask" @tap="filterVisible = false" @touchmove.stop.prevent />
      <view class="search-dialog" role="dialog" aria-modal="true" aria-label="找到想去的局">
        <view class="search-dialog__header"><text>找到想去的局</text><button aria-label="关闭搜索" @tap="filterVisible = false"><uni-icons type="closeempty" size="25" :color="theme.colors.text" /></button></view>
        <view class="search-dialog__input"><uni-icons type="search" size="22" :color="theme.colors.text" /><input v-model="draftFilters.keyword" placeholder="搜索标题、玩法或标签" confirm-type="search" @confirm="applyFilters" /></view>
        <scroll-view scroll-y class="search-dialog__filters">
          <view v-for="group in filterGroups" :key="group.key" class="search-choice">
            <text>{{ group.label }}</text>
            <view><button v-for="option in group.options" :key="option" :class="{ selected: draftFilters[group.key] === option }" @tap="draftFilters[group.key] = option">{{ option }}</button></view>
          </view>
        </scroll-view>
        <view class="search-dialog__actions"><button @tap="draftFilters = blankFilters()">重置</button><button @tap="applyFilters">搜索好局</button></view>
      </view>
    </view>
    <!-- #ifdef H5 -->
    </Teleport>
    <!-- #endif -->
  </view>
</template>

<style scoped lang="scss">
.home-page { height: var(--groups-page-height, 100vh); overflow: hidden; color: $color-text; background: $color-white; }
.activity-discovery { height: 100%; display: flex; flex-direction: column; }
.groups-header { flex: 0 0 auto; background: $color-white; }
.groups-scroll { flex: 1; height: 0; min-height: 0; }
.discovery-location button::after, .search-dialog button::after, .filter-rail button::after { border: 0; }
.discovery-location { display: flex; align-items: center; gap: 16rpx; padding: calc(var(--menu-button-top, 0px) + 12rpx) var(--menu-right-reserve, 17px) 8rpx 30rpx; }
.discovery-location button, .region-trigger { display: flex; align-items: center; gap: 10rpx; width: max-content; min-height: 80rpx; margin: 0; padding: 0; color: $color-text; background: transparent; font-size: $font-size-v28rpx; line-height: $line-height-v1p5; font-weight: $font-weight-v500; }
.discovery-location button:first-child { min-width: 0; }
.discovery-location button:first-child text { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }


.filter-rail .rail-search { display: flex; align-items: center; justify-content: center; min-width: 60rpx; }
.rail-search--filtered::before { content: ""; position: absolute; top: 10rpx; right: 4rpx; width: 10rpx; height: 10rpx; border-radius: $radius-v50percent; background: $color-accent; }
.search-overlay { position: fixed; inset: 0; z-index: 100; }
.search-overlay__mask { position: absolute; inset: 0; background: $color-compatOverlay28; }
.search-dialog { position: absolute; left: 50%; top: 50%; transform: translate(-50%, -50%); width: 92%; max-height: 86vh; padding: 30rpx; border-radius: $radius-v32rpx; background: $color-inverseWarm; color: $color-text; display: flex; flex-direction: column; }
.search-dialog__header { display: flex; align-items: center; justify-content: space-between; gap: 20rpx; margin-bottom: 24rpx; font-size: $font-size-v35rpx; font-weight: $font-weight-v700; }
.search-dialog__header button { display: flex; align-items: center; justify-content: center; width: 60rpx; height: 60rpx; margin: 0; padding: 0; background: transparent; }
.search-dialog__input { display: flex; align-items: center; gap: 14rpx; min-height: 82rpx; padding: 0 22rpx; border-radius: $radius-v22rpx; background: $color-input; }
.search-dialog__input input { flex: 1; min-width: 0; font-size: $font-size-v27rpx; color: $color-text; }
.search-dialog__filters { min-height: 0; height: 560rpx; margin: 22rpx 0; }
.search-choice { display: flex; align-items: flex-start; gap: 18rpx; padding: 12rpx 0; }
.search-choice > text { width: 116rpx; flex-shrink: 0; padding-top: 17rpx; font-size: $font-size-v25rpx; line-height: $line-height-v1p35; font-weight: $font-weight-v600; }
.search-choice > view { flex: 1; min-width: 0; display: flex; flex-wrap: wrap; gap: 12rpx; }
.search-choice button { min-width: 112rpx; height: 66rpx; padding: 0 18rpx; margin: 0; border: 1rpx solid $color-border; border-radius: $radius-v14rpx; background: $color-white; color: $color-textSecondary; font-size: $font-size-v24rpx; line-height: $line-height-v64rpx; }
.search-choice button.selected { border-color: $color-primary; color: $color-white; background: $color-primary; }
.search-dialog__actions { display: flex; gap: 18rpx; }
.search-dialog__actions button { flex: 1; height: 80rpx; margin: 0; padding: 0; border: 1rpx solid $color-primary; border-radius: $radius-v20rpx; background: $color-primary; color: $color-white; font-size: $font-size-v28rpx; line-height: $line-height-v78rpx; }
.search-dialog__actions button:first-child { border-color: $color-primary; color: $color-primary; background: $color-white; }
.search-dialog__actions button:last-child { flex: 1.5; border-color: $color-primary; background: $color-primary; color: $color-white; font-weight: $font-weight-v600; }
/* #ifdef H5 */
@media (min-width: 600px) { .home-page { height: var(--qudaju-preview-layout-height, 100vh); } .search-dialog { width: 880px; max-height: calc(86vh / var(--qudaju-preview-scale, 1)); transform: translate(-50%, -50%) scale(var(--qudaju-preview-scale, 1)); } }
/* #endif */
@media (max-height: 700px) { .search-dialog__filters { height: 380rpx; } }
.activity-discovery { position: relative; background: $color-white; }
.group-feed { display: flex; flex-direction: column; gap: 24rpx; padding: 24rpx 24rpx calc(184rpx + env(safe-area-inset-bottom)); }
/* #ifdef H5 */
/* #endif */
button { transition: transform .16s ease, opacity .16s ease; }
button:active { transform: scale(.98); opacity: .86; }




.filter-rail { height: 76rpx; padding: 0 30rpx; display: flex; align-items: stretch; justify-content: space-between; border-bottom: 1rpx solid $color-border; background: $color-white; }
.filter-rail button { position: relative; width: auto; height: 100%; flex: 0 0 auto; margin: 0; padding: 0; color: $color-textMuted; background: transparent; font-size: $font-size-v27rpx; line-height: $line-height-v76rpx; font-weight: $font-weight-v800; }.filter-rail button.active { color: $color-text; font-weight: $font-weight-v900; }.filter-rail button.active::after { content: ""; position: absolute; top: auto; right: auto; left: 50%; bottom: 2rpx; width: 40rpx; height: 3rpx; margin: 0; border: 0; border-radius: $radius-v0; background: $color-primary; transform: translateX(-50%); }

.empty-poster { margin: 28rpx 20rpx; padding: 56rpx 28rpx; display: flex; flex-direction: column; align-items: center; border: 2rpx dashed $color-compatBDADB4; background: $color-inverseWarm; }.empty-poster text { font-size: $font-size-v26rpx; font-weight: $font-weight-v800; }.empty-poster button { margin-top: 24rpx; padding: 0 28rpx; color: $color-white; background: $color-primary; }


@media (prefers-reduced-motion: reduce) { button { transition: none; } }

.region-options { max-height: calc(81vh - 172px - env(safe-area-inset-bottom)); margin-top: 20rpx; }
.my-origin { display: flex; align-items: center; gap: 18rpx; padding: 16rpx 22rpx; margin-bottom: 14rpx; background: $color-input; border-radius: $radius-v28rpx; }
.my-origin.origin-selected { box-shadow: inset 0 0 0 1px $color-primary; }
.origin-name { display: flex; align-items: center; gap: 14rpx; flex: 1; min-height: 44px; margin: 0; padding: 0; color: $color-text; font-size: $font-size-v30rpx; font-weight: $font-weight-v600; background: transparent; }
.origin-name::after { border: 0; }
.origin-selected .origin-name { color: $color-primary; }
.area-grid :deep(.ui-icon), .more-city :deep(.ui-icon) { width: 26rpx; height: 26rpx; }
.city-row { display: flex; align-items: center; justify-content: space-between; gap: 16rpx; padding: 10rpx 0; }
.city-input { width: 55%; min-height: 44px; padding: 0 18rpx; background: $color-card; border-radius: $radius-v16rpx; font-size: $font-size-v26rpx; }
.more-city { display: flex; align-items: center; min-height: 44px; margin: 0; padding: 0; color: $color-primary; font-size: $font-size-v26rpx; background: transparent; }
.area-grid { display: grid; grid-template-columns: repeat(3, minmax(0,1fr)); gap: 14rpx; margin: 14rpx 0 30rpx; }
.area-grid button { min-height: 44px; display: flex; align-items: center; justify-content: center; gap: 6rpx; margin: 0; padding: 8rpx; color: $color-text; background: $color-card; font-size: $font-size-v26rpx; line-height: $line-height-v1p4; overflow-wrap: anywhere; border-radius: $radius-v16rpx; }
.area-grid button.selected { box-shadow: inset 0 0 0 1px $color-primary; background: $color-tag; color: $color-primary; font-weight: $font-weight-v600; }
.area-grid button::after, .more-city::after { border: 0; }
.region-actions { margin-top: 14rpx; display: grid; gap: 18rpx;
  /* #ifdef MP-WEIXIN */
  grid-template-columns: minmax(0, 3fr) minmax(0, 4fr);
  /* #endif */
}
.region-actions .flow-button { box-sizing: border-box; min-width: 0; min-height: max(44px, 96rpx); padding: 10rpx; border-radius: $radius-v28rpx; white-space: normal; overflow-wrap: anywhere; font-size: $font-size-v28rpx; }
.region-actions .map-select { background: $color-input; color: $color-primary; border-color: $color-input; }
@media (max-height: 640px) {
  .region-options { max-height: calc(84vh - 150px - env(safe-area-inset-bottom)); }
  .city-row { padding: 0; }
  .area-grid { margin: 8rpx 0 14rpx; gap: 10rpx; }
  .my-origin { padding: 8rpx 16rpx; margin-bottom: 4rpx; }
}
</style>
