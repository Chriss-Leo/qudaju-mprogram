import { readLocalRecord } from "../utils/brand-storage";
import { authState, assertAuthenticated } from "./auth";

export const categories: Record<string, string[]> = {
  陪拍: ["城市漫步", "人像互拍", "胶片", "夜景"],
  桌游: ["新手友好", "策略", "聚会"],
  向导: ["探店", "街区漫游", "人文"],
  户外: ["徒步", "骑行", "露营"],
  交友: ["咖啡", "读书", "观影"],
};

export function emptyForm() {
  return {
    pictures: [] as string[], title: "", body: "", category: "", tags: [] as string[],
    city: "", district: "", placeName: "", latitude: undefined as number | undefined, longitude: undefined as number | undefined,
    start: "", end: "", deadline: "", count: "", area: "", meeting: "",
    review: true, paid: false, price: "", usage: "",
  };
}
export type Form = ReturnType<typeof emptyForm>;
export type Published = Form & { id: string };
type Library = { draft?: Form; posts: Published[] };

export function timeError(f: Form) {
  if (![f.start, f.end, f.deadline].every(t => /^\d{4}-\d\d-\d\d \d\d:\d\d$/.test(t))) return "请补全活动时间和报名截止时间";
  if (new Date(f.deadline.replace(/-/g, "/")).getTime() <= Date.now()) return "报名截止时间须晚于现在";
  if (f.start >= f.end) return "结束时间须晚于开始时间";
  if (f.deadline > f.start) return "报名截止不能晚于活动开始";
}
export function countError(f: Form) {
  if (!/^[1-9]\d*$/.test(f.count) || !Number.isSafeInteger(+f.count)) return "招募人数请填写正整数";
}
export function locationError(f: Form) {
  if ((f.placeName || f.district) && !f.city?.trim()) return "请选择活动城市";
  if (!f.area.trim()) return "请填写公开区域或公共场所";
  if (!f.meeting.trim() && !f.placeName?.trim()) return "请在地图选点或填写集合地点";
}
export function signupError(f: Form) {
  if (!f.paid) return;
  if (!/^\d+(\.\d{1,2})?$/.test(f.price) || +f.price <= 0) return "请输入正数金额，最多两位小数";
  if (!f.usage.trim()) return "请说明费用用途和包含内容";
}
export function contentError(f: Form) {
  if (!f.title.trim() || !f.body.trim()) return "请填写标题和活动介绍";
  if (!f.category || !f.tags.length || f.tags.length > 3) return "请选择分类和 1～3 个标签";
}

function key(user: string) {
  assertAuthenticated();
  if (authState.session?.user.id !== user) throw new Error("账号已切换，请重新进入");
  return "jushe-publish-v1-" + user;
}
export function library(user: string): Library {
  return readLocalRecord<Library>(key(user)) || { posts: [] };
}

async function persistImage(path: string) {
  // #ifdef H5
  const blob = await (await fetch(path)).blob();
  return new Promise<string>((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(String(reader.result));
    reader.onerror = reject;
    reader.readAsDataURL(blob);
  });
  // #endif
  // #ifndef H5
  const result = await uni.saveFile({ tempFilePath: path });
  return result.savedFilePath;
  // #endif
}

export function removeImage(filePath: string) {
  // #ifndef H5
  uni.removeSavedFile({ filePath, fail: () => {} });
  // #endif
}

// Keep the previous draft until the entire replacement has been written.
export async function saveLocal(user: string, form: Form, publish: boolean, pending: Set<string>) {
  const data = library(user);
  const old = data.draft?.pictures || [];
  const saved = { ...form, tags: [...form.tags], pictures: [] as string[] };
  for (const [i, path] of form.pictures.entries()) {
    const file = old.includes(path) || pending.has(path) ? path : await persistImage(path);
    if (!old.includes(file)) pending.add(file);
    saved.pictures.push(file);
    // saveFile moves temporary files. Retain the usable path for retries.
    form.pictures[i] = file;
  }
  if (publish) {
    data.posts.unshift({ ...saved, id: String(Date.now()) });
    delete data.draft;
  } else data.draft = saved;
  uni.setStorageSync(key(user), data);
  for (const path of [...old, ...pending]) {
    if (!saved.pictures.includes(path)) removeImage(path);
  }
  pending.clear();
}

// Only discard the local draft after the server has committed the new activity.
export function clearPublishedDraft(user: string) {
  const data = library(user);
  const pictures = data.draft?.pictures || [];
  delete data.draft;
  uni.setStorageSync(key(user), data);
  pictures.forEach(removeImage);
}
