<script setup lang="ts">
import type { Consent } from "../../stores/subscriptions";
import { computed, ref, watch } from "vue";
import { onBackPress, onLoad, onUnload } from "@dcloudio/uni-app";
import FlowShell from "../../components/FlowShell.vue";
import BottomSheet from "../../components/BottomSheet.vue";
import UiIcon from "../../components/UiIcon.vue";
import { authState } from "../../stores/auth";
import { type Form, categories, emptyForm, timeError, locationError, countError, signupError, contentError, library, saveLocal, removeImage } from "../../stores/publish";
import { fetchPost, publishPost, isRemote, media, type Post } from "../../stores/online";
import { clearPublishedDraft } from "../../stores/publish";
import { flowBack, flowError } from "../../utils/flow-navigation";
import PlaceEditor from "../../components/PlaceEditor.vue";
import { withNativeLoading } from "../../utils/loading";

// #ifdef MP-WEIXIN
import { useSubmitSubscriptions } from "../../stores/subscriptions";
const askForReminders = useSubmitSubscriptions();
// #endif

let nativeMap = false;
// #ifdef MP-WEIXIN
nativeMap = true;
// #endif
const titles = { location: "确认活动地点", edit: "发布组局", signup: "报名设置", preview: "组局预览", done: "发布结果", detail: "本机组局" };
type Step = keyof typeof titles;
const step = ref<Step>("edit");
const f = ref(emptyForm());
const busy = ref(false);
const original = ref<Post>();
const postedId = ref("");
const requestId = Date.now().toString(36) + "-" + Math.random().toString(36).slice(2);
const user = computed(() => authState.session?.user);
const categoryList = Object.keys(categories);
const now = new Date();
const today = [now.getFullYear(), String(now.getMonth()+1).padStart(2,"0"), String(now.getDate()).padStart(2,"0")].join("-");
const dates = [
  { key: "start", label: "开始时间" }, { key: "end", label: "结束时间" }, { key: "deadline", label: "报名截止" },
] as const;
type DateKey = typeof dates[number]["key"];
const period = computed(() => f.value.start && f.value.end
  ? f.value.start.slice(5) + " – " + f.value.end.slice(f.value.start.slice(0,10) === f.value.end.slice(0,10) ? 11 : 5) : "请选择");
const fee = computed(() => f.value.paid ? "¥" + f.value.price + " / 人" : "免费");
const checks = { time: timeError, location: locationError, count: countError, signup: signupError };
type Setting = keyof typeof checks;
const sheet = ref<"time" | "count" | "tags" | null>(null);
const sheetTitles = { tags: "分类与兴趣标签", time: "活动时间", count: "招募人数" };
const publicArea = computed(() => {
  const { city, area } = f.value;
  return city && !area.startsWith(city) ? city + " · " + area : area;
});
function updatePlace(patch: Partial<Form>) {
  if (patch.placeName === "") {
    pointAddress.value = "";
    f.value.latitude = f.value.longitude = undefined;
  }
  Object.assign(f.value, patch);
}
const rows = computed(() => [
  { key: "time", icon: "calendar", label: "活动时间", value: period.value },
  { key: "location", icon: "location", label: "活动地点", value: publicArea.value || "选择地点" },
  { key: "count", icon: "people", label: "招募人数", value: f.value.count ? f.value.count + " 人" : "请填写" },
  { key: "signup", icon: "settings", label: "报名设置", value: (f.value.review ? "局主审核" : "直接加入") + " · " + fee.value },
] as const);
let baseline = "";
const pending = new Set<string>();
onUnload(() => { if (!busy.value) pending.forEach(removeImage); });
function toast(title: string) { uni.showToast({ title, icon: "none" }); }
onLoad(options => {
  const id = options?.id;
  watch(() => user.value?.id, async uid => {
    sheet.value = null;
    original.value = undefined;
    postedId.value = "";
    pointAddress.value = "";
    f.value = emptyForm();
    if (!uid) return;
    const data = library(uid);
    if (id && isRemote(id)) {
      busy.value = true;
      try {
        const post = await fetchPost(id);
        if (!post.own || post.cancelled || post.ended) throw Error("无法编辑该活动");
        original.value = post;
        const { title, body, category, tags, start, end, deadline, area, meeting, review, usage } = post;
        f.value = { city: post.city || "", district: post.district || "", placeName: post.placeName || "",
          latitude: post.latitude, longitude: post.longitude, title, body, category, tags, start, end, deadline, area,
          meeting: post.placeName === meeting ? "" : meeting, review, usage,
          pictures: post.pictures.map(media), count: String(post.capacity), paid: post.feeCents > 0, price: String(post.feeCents / 100) };
      } catch (e) { flowError(e); flowBack(); }
      finally { busy.value = false; }
    } else if (id) {
      const post = data.posts.find(item => item.id === id);
      if (!post) { toast("找不到本机记录"); flowBack(); return; }
      f.value = post;
      step.value = "detail";
    } else {
      step.value = "edit";
      if (data.draft) { f.value = { ...emptyForm(), ...data.draft }; toast("已恢复本机草稿"); }
    }
    baseline = JSON.stringify(f.value);
  }, { immediate: true });
});

const pointAddress = ref("");
const visibility = computed(() => f.value.review ? "审核通过后" : f.value.paid ? "付款成功后" : "报名成功后");
const picking = ref(false);
let beforeAddress = "";
let beforeSettings = emptyForm();
function chooseTags() {
  beforeSettings = { ...f.value, tags: [...f.value.tags] };
  sheet.value = "tags";
}
async function pickPoint() {
  // #ifdef MP-WEIXIN
  if (picking.value) return;
  const form = f.value;
  const from = step.value;
  picking.value = true;
  try {
    const point = await uni.chooseLocation(form.latitude != null && form.longitude != null
      ? { latitude: form.latitude, longitude: form.longitude } : {});
    if (form !== f.value || from !== step.value) return;
    if (!Number.isFinite(point.latitude) || !Number.isFinite(point.longitude)) return toast("选点失败，请重新选择");
    const moved = form.latitude != null && (form.latitude !== point.latitude || form.longitude !== point.longitude);
    if (moved && form.meeting.trim()) {
      const result = await uni.showModal({ title: "更换集合点？", content: "原来的碰面说明将清除，请核对新地点和公开范围。", confirmText: "更换" });
      if (!result.confirm || form !== f.value || from !== step.value) return;
    }
    if (from === "edit") settings("location");
    if (moved) {
      form.meeting = "";
      if (!form.district || !point.address?.includes(form.district)) {
        form.city = form.district = form.area = "";
      }
    }
    pointAddress.value = point.address?.trim() || "";
    form.placeName = point.name?.trim() || pointAddress.value || "地图标记点";
    form.latitude = point.latitude;
    form.longitude = point.longitude;
  } catch (e) {
    if (!String((e as {errMsg?:string})?.errMsg).includes("cancel")) toast("地图暂时无法打开，可手动填写");
  } finally { picking.value = false; }
  // #endif
  // #ifndef MP-WEIXIN
  settings("location");
  // #endif
}
function settings(s: Setting) {
  beforeAddress = pointAddress.value;
  beforeSettings = { ...f.value };
  if (s === "signup" || s === "location") step.value = s;
  else sheet.value = s;
}
function back() {
  if (busy.value) return;
  if (sheet.value) {
    f.value = beforeSettings;
    sheet.value = null;
    return;
  }
  if (step.value === "done" || step.value === "detail") return flowBack();
  if (step.value !== "edit") {
    if (step.value === "location") pointAddress.value = beforeAddress;
    if (step.value !== "preview") f.value = beforeSettings;
    step.value = "edit";
    return;
  }
  if (baseline === JSON.stringify(f.value)) return flowBack("/pages/index/index");
  if (original.value) {
    uni.showModal({ title: "放弃本次修改？", success: r => { if (r.confirm) flowBack(); } });
    return;
  }
  uni.showActionSheet({ itemList: ["保存草稿并退出", "放弃本次更改"], success: r => {
    if (r.tapIndex === 0) void save(false, true);
    else flowBack("/pages/index/index");
  } });
}
onBackPress(e => {
  if (e.from === "navigateBack") return false;
  back();
  return true;
});
function setTime(key: DateKey, date: boolean, value: string) {
  const [day, hour] = f.value[key].split(" ");
  f.value[key] = date ? value + " " + (hour || "") : (day || "") + " " + value;
}
function chooseCategory(c: string) {
  if (f.value.category !== c) { f.value.category = c; f.value.tags = []; }
}
function toggleTag(t: string) {
  const tags = f.value.tags;
  if (tags.includes(t)) tags.splice(tags.indexOf(t), 1);
  else if (tags.length < 3) tags.push(t);
  else toast("最多选择 3 个标签");
}
function pick() {
  if (busy.value) return;
  const form = f.value;
  uni.chooseImage({
    count: 9 - form.pictures.length, sourceType: ["album", "camera"], sizeType: ["compressed"],
    async success(result) {
      busy.value = true;
      const files = Array.isArray(result.tempFiles) ? result.tempFiles : [result.tempFiles];
      let failed = false;
      for (const [index, file] of files.entries()) {
        const path = result.tempFilePaths[index];
        if (("type" in file && file.type && !/^image\/(jpe?g|png|webp)$/i.test(file.type)) || file.size > 10 * 1024 * 1024 || form.pictures.length >= 9) { failed = true; continue; }
        try {
          const info = await uni.getImageInfo({ src: path });
          if (info.type && !/^(jpe?g|png|webp)$/i.test(info.type)) { failed = true; continue; }
          form.pictures.push(path);
        } catch { failed = true; }
      }
      busy.value = false;
      if (failed) toast("部分图片无法添加，请选择 10 MB 内的 JPG、PNG 或 WebP");
    },
    fail(e) { if (!e.errMsg.includes("cancel")) toast("无法选择图片，请检查权限"); },
  });
}
function preview(i: number) { uni.previewImage({ urls: f.value.pictures, current: i }); }
function arrange(i: number) {
  const pics = f.value.pictures;
  const actions = [{ name: "预览图片", run: () => preview(i) }];
  const move = (to: number) => { pics.splice(to, 0, pics.splice(i, 1)[0]); };
  if (i > 0) actions.push({ name: "设为封面", run: () => move(0) });
  if (i > 1) actions.push({ name: "前移", run: () => move(i - 1) });
  if (i < pics.length - 1) actions.push({ name: "后移", run: () => move(i + 1) });
  actions.push({ name: "删除图片", run: () => { pics.splice(i, 1); } });
  uni.showActionSheet({ itemList: actions.map(a => a.name), success: r => actions[r.tapIndex]?.run() });
}
function adjustCount(delta: number) {
  const count = Number(f.value.count) + delta;
  if (Number.isSafeInteger(count) && count > 0) f.value.count = String(count);
}
function complete() {
  if (picking.value) return;
  if (sheet.value === "tags") {
    if (!f.value.category || !f.value.tags.length) return toast("请选择分类和至少一个标签");
    sheet.value = null;
    return;
  }
  const error = checks[sheet.value || (step.value === "location" ? "location" : "signup")](f.value);
  if (error) return toast(error);
  sheet.value = null;
  step.value = "edit";
}
function valid() {
  const message = contentError(f.value);
  if (message) {
    step.value = "edit";
    toast(message);
    return false;
  }
  for (const row of rows.value) {
    const error = checks[row.key](f.value);
    if (error) {
      step.value = "edit";
      settings(row.key);
      toast(error);
      return false;
    }
  }
  return true;
}
async function save(publish: boolean, exit = false) {
  const uid = user.value?.id;
  if (!uid || busy.value || (publish && !valid())) return;
  busy.value = true;
  try {
    if (publish) {
      let subscriptions: Consent[] | undefined;
      // #ifdef MP-WEIXIN
      if (!original.value) subscriptions = await askForReminders();
      if (uid !== user.value?.id) throw Error("登录状态已变化，请重新提交");
      // #endif
      const result = await withNativeLoading("正在提交", () => publishPost(f.value, requestId, original.value, subscriptions));
      postedId.value = result.id;
      if (!original.value) {
        try { clearPublishedDraft(uid); } catch { toast("发布成功，本机草稿清理失败"); }
      }
    } else await withNativeLoading("正在保存", () => saveLocal(uid, f.value, false, pending));
    baseline = JSON.stringify(f.value);
    if (publish) step.value = "done";
    else { toast("草稿已保存在本机"); if (exit) flowBack("/pages/index/index"); }
  } catch (e) {
    if (publish) flowError(e); else toast("本机保存失败，请检查剩余空间或减少图片后重试");
  } finally { busy.value = false; }
}
function hosted() { uni.redirectTo({ url: "/pages/my-hosted/index" }); }
function viewPublished() { uni.redirectTo({ url: "/pages/service-detail/index?id=" + postedId.value }); }
</script>

<template>
  <FlowShell :key="step" :title="titles[step]" custom-back @back="back">
    <view class="publish" :class="{ locating: step === 'location' }">
      <template v-if="step === 'edit'">
        <view class="photos">
          <view v-for="(src,i) in f.pictures" :key="i" class="tile" @tap="arrange(i)">
            <image :src="src" mode="aspectFill" />
            <text v-if="!i" class="cover">封面</text>
            <button class="remove" aria-label="删除图片" @tap.stop="f.pictures.splice(i,1)">×</button>
          </view>
          <button v-if="f.pictures.length < 9" class="tile add" aria-label="添加图片" @tap="pick">
            <text class="plus">＋</text><text>{{ f.pictures.length }} / 9</text>
          </button>
        </view>
        <text class="flow-muted" v-if="!f.pictures.length">可拍照或从相册选择，首张作为封面</text>
        <input v-model="f.title" class="title" placeholder="给这场局起个名字" :maxlength="-1" />
        <textarea v-model="f.body" class="body" placeholder="介绍玩法、行程和需要带的东西" auto-height :maxlength="-1" />
        <button aria-label="编辑分类与兴趣标签" class="choices tag-edit" @tap="chooseTags">
          <text v-if="!f.category" class="chip selected">＋ 选择分类与标签</text>
          <text v-else class="chip selected">{{ f.category }}</text>
          <text v-for="t in f.tags" :key="t" class="chip selected">{{ t }}</text>
        </button>
        <view class="divider" />
        <template v-for="row in rows" :key="row.icon">
          <!-- #ifdef MP-WEIXIN -->
          <view v-if="row.key === 'location'" class="place-block">
            <view class="setting place-heading">
              <UiIcon name="location" /><text>活动地点</text>
              <button class="manual" @tap="settings('location')"><UiIcon name="edit" />{{ f.placeName || f.meeting ? '编辑地点' : '手动填写' }}</button>
            </view>
            <button class="map-entry" :disabled="picking" @tap="f.placeName ? settings('location') : pickPoint()">
              <view class="map-copy">
                <view class="map-title"><text>{{ f.placeName || '在地图上选点' }}</text><UiIcon name="chevron" /></view>
                <text class="map-hint">{{ f.placeName ? publicArea : '搜地点，或拖动地图选位置' }}</text>
              </view>
              <image src="/static/ui-icons/map-entry.svg" mode="aspectFit" class="map-art" />
            </button>
            <view class="place-privacy"><UiIcon name="lock" tone="muted" />具体集合点仅{{ visibility }}可见</view>
          </view>
          <!-- #endif -->
          <button v-if="row.key !== 'location' || !nativeMap" class="setting" @tap="settings(row.key)">
            <UiIcon :name="row.icon" /><text>{{ row.label }}</text><text class="value">{{ row.value }}</text>
            <image class="arrow" src="/static/ui-icons/chevron-muted.svg" />
          </button>
        </template>
        <text class="flow-muted">{{ original ? '已有有效报名或申请时无法修改活动。' : '草稿仅保存在本机，确认发布后活动将公开。' }}</text>
        <BottomSheet :visible="!!sheet" :title="sheet ? sheetTitles[sheet] : ''" @close="back">
          <template v-if="sheet === 'tags'">
        <text class="heading">活动分类</text>
        <view class="choices">
          <button v-for="c in categoryList" :key="c" class="chip" :class="{selected:f.category === c}" @tap="chooseCategory(c)">{{ c }}</button>
        </view>
        <view class="line"><text class="heading">兴趣标签</text><text class="flow-muted">已选 {{ f.tags.length }} / 3</text></view>
        <view v-if="f.category" class="choices">
          <button v-for="tag in categories[f.category]" :key="tag" class="chip" :class="{selected:f.tags.includes(tag)}" @tap="toggleTag(tag)">{{ tag }}</button>
        </view>
        <text v-else class="flow-muted">先选活动分类，再选 1～3 个标签</text>
          </template>
          <template v-else-if="sheet === 'time'">
            <view v-for="item in dates" :key="item.key">
              <text class="heading">{{ item.label }}</text>
              <view class="field line">
                <picker mode="date" :start="today" :value="f[item.key].split(' ')[0] || today" @change="setTime(item.key,true,$event.detail.value)">
                  <view>{{ f[item.key].split(' ')[0] || '选择日期' }}</view>
                </picker>
                <picker mode="time" :value="f[item.key].split(' ')[1] || '12:00'" @change="setTime(item.key,false,$event.detail.value)">
                  <view>{{ f[item.key].split(' ')[1] || '选择时间' }}</view>
                </picker>
                <UiIcon name="calendar" />
              </view>
            </view>
          </template>
          <view v-else-if="sheet === 'count'" class="field line capacity">
            <button aria-label="减少人数" :disabled="+f.count <= 1" @tap="adjustCount(-1)">−</button>
            <input v-model="f.count" type="number" placeholder="填写人数" confirm-type="done" @confirm="complete" />
            <button aria-label="增加人数" @tap="adjustCount(1)">＋</button>
          </view>
          <view class="actions sheet-actions"><button class="action-accent" @tap="complete">完成</button></view>
        </BottomSheet>
      </template>

      <PlaceEditor v-else-if="step === 'location'" :form="f" :address="pointAddress" :visibility="visibility" @change="updatePlace" @pick="pickPoint" />
      <template v-else-if="step === 'signup'">
        <text class="heading">报名方式</text>
        <view class="choices">
          <button class="chip" :class="{selected:f.review}" @tap="f.review=true">局主审核</button>
          <button class="chip" :class="{selected:!f.review}" @tap="f.review=false">直接加入</button>
        </view>
        <text>{{ f.review ? '你确认申请后，对方才能看到集合细节。' : '报名成功后，对方就能看到集合细节。' }}</text>
        <view class="divider" />
        <text class="heading">活动费用</text>
        <view class="choices">
          <button class="chip" :class="{selected:!f.paid}" @tap="f.paid=false">免费</button>
          <button class="chip" :class="{selected:f.paid}" @tap="f.paid=true">固定费用</button>
        </view>
        <template v-if="f.paid">
          <text class="heading">每人费用（元）</text>
          <input v-model="f.price" class="field" type="digit" placeholder="0.00" />
          <text class="heading">费用用途及包含内容</text>
          <input v-model="f.usage" class="field" placeholder="例如：场地费及一杯咖啡" />
        </template>
        <text class="flow-muted">{{ f.paid ? (f.review ? '审核通过后付款，' : '') + '付款成功才占名额。暂未接入支付。' : f.review ? '审核通过后占用名额。' : '报名成功后占用名额。' }}</text>
      </template>

      <view v-else-if="step === 'done'" class="done">
        <view class="mark"><UiIcon name="check" /></view>
        <text class="title">{{ original ? '活动已更新' : '组局发布成功' }}</text>
        <text class="flow-muted">可在「我发起的」中管理活动和报名。</text>
        <view class="ticket">
          <image v-if="f.pictures.length" :src="f.pictures[0]" mode="aspectFill" />
          <view class="flow-copy"><text class="flow-name">{{ f.title }}</text><text class="flow-muted">{{ period }}</text><text class="flow-muted">{{ publicArea }}</text></view>
        </view>
      </view>

      <template v-else>
        <swiper v-if="f.pictures.length" class="hero" :indicator-dots="f.pictures.length > 1">
          <swiper-item v-for="(src,i) in f.pictures" :key="i"><image :src="src" mode="aspectFill" @tap="preview(i)" /></swiper-item>
        </swiper>
        <text class="title">{{ f.title }}</text>
        <view class="choices"><text class="chip selected">{{ f.category }}</text><text v-for="tag in f.tags" :key="tag" class="chip selected">{{ tag }}</text></view>
        <view class="line">
          <image v-if="user?.avatarUrl" class="avatar" :src="user.avatarUrl" mode="aspectFill" />
          <text class="flow-copy">{{ user?.nickname || '我' }} · 局主</text><text class="price">{{ fee }}</text>
        </view>
        <view v-for="row in rows" :key="row.icon" class="setting">
          <UiIcon :name="row.icon" /><text>{{ row.label }}</text><text class="value">{{ row.value }}</text>
        </view>
        <view class="setting"><UiIcon name="clock" />报名截止<text class="value">{{ f.deadline }}</text></view>
        <text class="heading">活动介绍</text><text class="copy">{{ f.body }}</text>
        <template v-if="f.paid"><text class="heading">费用说明</text><text class="copy">{{ f.usage }}</text></template>
        <template v-if="step === 'detail'"><text class="heading">集合细节（仅自己）</text><text>{{ f.meeting }}</text><text class="flow-notice">本机记录，暂无报名。</text></template>
      </template>
    </view>

    <template #footer>
      <text v-if="step === 'preview'" class="flow-muted warning">{{ f.paid ? '活动将公开，暂不支持在线付款。' : '活动将公开，集合细节按报名规则展示。' }}</text>
      <view class="actions">
        <template v-if="step === 'edit'">
          <button v-if="!original" class="secondary" :disabled="busy" @tap="save(false)">存草稿</button>
          <button class="action-accent" :disabled="busy" @tap="valid() && (step='preview')">预览组局</button>
        </template>
        <template v-else-if="step === 'preview'">
          <button class="secondary" :disabled="busy" @tap="back">继续编辑</button>
          <button class="action-accent" :disabled="busy" @tap="save(true)">{{ original ? '确认修改' : '确认发布' }}</button>
        </template>
        <template v-else-if="step === 'done'">
          <button class="secondary" @tap="hosted">我发起的</button>
          <button class="action-accent" @tap="viewPublished">查看活动</button>
        </template>
        <button v-else-if="step === 'detail'" class="secondary" @tap="back">返回</button>
        <button v-else class="action-accent" @tap="complete">{{ step === 'location' ? '确认使用这个地点' : '完成' }}</button>
      </view>
    </template>
  </FlowShell>
</template>

<style scoped lang="scss">
.publish {
  padding: 12rpx 36rpx 48rpx;
  font-size: $font-size-v30rpx;
  line-height: $line-height-v1p5;
  overflow-wrap: anywhere;
}
button { margin: 0; padding: 0; border: 0; line-height: $line-height-v1p5; }
button::after { border: 0; }
.photos, .choices, .line, .actions, .setting, .ticket {
  display: flex;
  align-items: center;
  gap: 16rpx;
}
.photos, .choices { flex-wrap: wrap; }
.tile {
  position: relative;
  width: calc((100% - 48rpx) / 4);
  aspect-ratio: 1;
  border-radius: $radius-v20rpx;
  overflow: hidden;
  background: $color-card;
}
.tile image, .hero image { width: 100%; height: 100%; display: block; }
.cover, .remove {
  position: absolute;
  padding: 4rpx 12rpx;
  background: $color-black;
  color: $color-white;
}
.cover { bottom: 0; left: 0; border-top-right-radius: $radius-v20rpx; font-size: $font-size-v24rpx; }
.remove { top: 0; right: 0; border-radius: $radius-v0; border-bottom-left-radius: $radius-v20rpx; font-size: $font-size-v30rpx; }
.add, .mark { display: flex; align-items: center; justify-content: center; flex-direction: column; }
.add { color: $color-textMuted; font-size: $font-size-v24rpx; }
.plus { font-size: $font-size-v48rpx; }
.title, .heading { display: block; margin: 32rpx 0 16rpx; font-weight: $font-weight-v600; }
.title { font-size: $font-size-v42rpx; min-height: 64rpx; }
.body { width: 100%; min-height: 92rpx; font-size: $font-size-v30rpx; line-height: $line-height-v1p6; }
.line { justify-content: space-between; }
.line .heading { margin-top: 0; }
.choices { margin: 12rpx 0 32rpx; gap: 12rpx; }
.chip { background: $color-card; padding: 12rpx 22rpx; border-radius: $radius-v20rpx; color: $color-text; font-size: $font-size-v28rpx; }
.selected, .mark { color: $color-primary; background: $color-tag; font-weight: $font-weight-v600; }
.divider { height: 1px; background: $color-registrationMuted; margin: 24rpx 0 0; }
.tag-edit { width: 100%; min-height: 44px; background: transparent; margin: 10rpx 0 0; }
.tag-edit .chip { padding: 9rpx 18rpx; font-size: $font-size-v25rpx; border-radius: $radius-v16rpx; }
.locating { padding: 0; }
.place-block { border-bottom: 1px solid $color-registrationMuted; }
.place-block .place-heading { border: 0; min-height: 96rpx; font-weight: $font-weight-v600; }
.manual, .map-title, .map-entry, .place-privacy { display: flex; align-items: center; gap: 8rpx; }
.place-block .manual { margin-left: auto; min-height: 44px; background: transparent; color: $color-primary; font-size: $font-size-v27rpx; }
.manual :deep(.ui-icon), .map-title :deep(.ui-icon), .place-privacy :deep(.ui-icon) { width: 30rpx; height: 30rpx; }
.place-block .map-entry { width: 100%; justify-content: space-between; padding: 6rpx 10rpx 6rpx 32rpx; text-align: left; color: $color-primary; background: linear-gradient(108deg, $color-input, $color-mapWash); border-radius: $radius-v34rpx; }
.map-copy { min-width: 0; flex: 1; }
.map-title { font-size: $font-size-v34rpx; font-weight: $font-weight-v600; }
.map-title text, .map-hint { overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.map-hint { display: block; margin-top: 8rpx; font-size: $font-size-v24rpx; }
.map-art { width: 276rpx; height: 192rpx; flex-shrink: 0; }
.place-privacy { min-height: 84rpx; font-size: $font-size-v24rpx; color: $color-textMuted; }
.setting {
  width: 100%;
  min-height: 104rpx;
  border-bottom: 1px solid $color-registrationMuted;
  border-radius: $radius-v0;
  background: transparent;
  color: $color-text;
  font-size: $font-size-v30rpx;
}
.value { flex: 1; min-width: 0; text-align: right; font-size: $font-size-v27rpx; color: $color-textSecondary; }
.arrow { width: 28rpx; height: 28rpx; }
.field { box-sizing: border-box; height: 92rpx; background: $color-card; padding: 0 24rpx; border-radius: $radius-v20rpx; font-size: $font-size-v30rpx; }
.sheet-actions, .capacity { margin-top: 36rpx; }
.capacity input { flex: 1; text-align: center; }
.capacity button { width: 84rpx; color: $color-primary; background: transparent; font-size: $font-size-v42rpx; }
.field picker { flex: 1; color: $color-primary; line-height: $line-height-v78rpx; }
.hero { margin: 0 -36rpx; height: 480rpx; }
.avatar { width: 64rpx; height: 64rpx; border-radius: $radius-v50percent; }
.price { color: $color-primary; font-weight: $font-weight-v600; }
.copy { white-space: pre-wrap; }
.done { text-align: center; padding-top: 100rpx; }
.mark { width: 148rpx; height: 148rpx; border-radius: $radius-v50percent; margin: auto; }
.mark :deep(.ui-icon) { width: 84rpx; height: 84rpx; }
.ticket { margin-top: 60rpx; padding: 24rpx; background: $color-card; border-radius: $radius-v20rpx; text-align: left; }
.ticket image { width: 160rpx; height: 160rpx; border-radius: $radius-v20rpx; }
.warning { text-align: center; margin: 0 0 14rpx; }
.actions button { flex: 2; min-height: 92rpx; display: flex; align-items: center; justify-content: center; font-size: $font-size-v30rpx; font-weight: $font-weight-v600; border-radius: $radius-v20rpx; }
.actions .secondary { flex: 1; background: $color-input; color: $color-primary; }
</style>
