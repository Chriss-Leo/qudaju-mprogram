import type { Consent } from "./subscriptions";
import { computed, reactive, ref, watch, type Ref } from "vue";
import { onShow } from "@dcloudio/uni-app";
import { imageErrors, request, UnauthorizedError } from "../api/identity";
import { identityBaseURL, requireIdentityURL } from "../config/identity";
import { authState, clearAuth, restoreAuth, assertAuthenticated } from "./auth";
import type { Registration, RegistrationStatus } from "./meetups";
import type { GroupCardData } from "../mocks/group-cards";
import type { Point } from "../utils/location";
import type { Form } from "./publish";
import { flowError } from "../utils/flow-navigation";

export interface Post extends Omit<Form, "count" | "paid" | "price"> {
  id: string; revision: number; capacity: number; feeCents: number;
  distanceM?: number; favorited: boolean; hostedCount: number; own: boolean; host: string; hostAvatar: string; joined: number;
  closed: boolean; ended: boolean; cancelled: boolean; status: RegistrationStatus | "";
}
export interface Member { hostedCount: number; userId: string; nickname: string; avatar: string; status: RegistrationStatus; note: string }
export const online = reactive<Record<string, Post>>(Object.create(null));
export const isRemote = (id: string) => /^act-[0-9a-f]{48}$/.test(id);
export const media = (key: string) => identityBaseURL + "/v1/meetup-images/" + key;
const avatar = (url: string) => url.startsWith("/v1/media/avatars/") ? identityBaseURL + url : url;
const token = () => authState.session?.accessToken;
watch(token, () => { for (const id of Object.keys(online)) delete online[id]; }, { flush: "sync" });

async function call<T>(path: string, data?: object, discovery = false): Promise<T> {
  const session = token();
  if (data && !discovery) assertAuthenticated();
  try {
    const result = await request<T>(discovery ? "/v1/meetup-discovery" : "/v1/meetups" + path, data ? "POST" : "GET", session, data);
    if (session !== token()) throw Error("登录状态已变化");
    return result;
  } catch (e) {
    if (e instanceof UnauthorizedError && session === token()) clearAuth();
    throw e;
  }
}
export function asCard(p: Post): GroupCardData {
  return {
    title: p.title, category: p.category, description: p.body, area: p.city && !p.area.startsWith(p.city) ? p.city + " · " + p.area : p.area, host: p.host, hostAvatar: avatar(p.hostAvatar),
    admission: p.review ? "局主审核" : "直接加入", fund: p.feeCents / 100,
    joined: p.joined, capacity: p.capacity, photos: p.pictures.map(media),
    time: p.start, participants: [], isJoinedByMe: p.status === "joined" || p.status === "ongoing",
  };
}
export function asRegistration(p: Post): Registration | undefined {
  return p.status ? { id: p.id, groupId: p.id, status: p.status, userId: "me", note: "" } : undefined;
}
export async function fetchPost(id: string) {
  if (!isRemote(id)) throw Error("活动编号无效");
  const [post] = await call<Post[]>("/" + id);
  online[id] = post;
  return post;
}
export function usePosts(scope: "mine" | "hosted" | "favorites" | "" = "", id?: Ref<string>, origin?: Ref<Point | undefined>) {
  const ids = ref<string[]>([]);
  const error = ref("");
  const loading = ref(false);
  let version = 0;
  async function refresh() {
    const seq = ++version;
    const key = id?.value;
    if (id && (!key || !isRemote(key))) { loading.value = false; return; }
    loading.value = true;
    error.value = "";
    try {
      const logged = await restoreAuth();
      if (seq !== version || (scope && !logged)) return;
      if (key) { await fetchPost(key); return; }
      const next: string[] = [];
      for (;;) {
        const page = origin?.value && !scope
          ? await call<Post[]>("", { ...origin.value, offset: next.length }, true)
          : await call<Post[]>("?scope=" + scope + "&offset=" + next.length);
        if (seq !== version) return;
        page.forEach(p => { online[p.id] = p; next.push(p.id); });
        if (page.length < 50) break;
      }
      ids.value = [...new Set(next)];
    } catch (e) {
      if (seq === version) {
        error.value = e instanceof Error ? e.message : "加载失败";
        if (key) delete online[key];
      }
    } finally { if (seq === version) loading.value = false; }
  }
  onShow(refresh);
  if (id) watch(id, refresh);
  if (origin) watch(origin, refresh);
  watch(token, () => { ids.value = []; void refresh(); });
  return { items: computed(() => ids.value.map(k => online[k]).filter(Boolean)), refresh, error, loading };
}
export async function members(id: string) {
  const list = await call<Member[]>("/" + id + "/members");
  return list.map(m => ({ ...m, avatar: avatar(m.avatar) }));
}
export function change(id: string, action: "apply"|"withdraw"|"cancel"|"approve"|"reject", extra = {}) {
  return call("/" + id + "/action", { action, revision: online[id]?.revision, ...extra });
}
export function confirmChange(id: string, action: "withdraw"|"cancel"|"approve"|"reject", refresh: () => void, userId?: string) {
  const title = { withdraw: "取消这次报名？", cancel: "取消活动并停止报名？", approve: "通过报名申请？", reject: "拒绝报名申请？" }[action];
  uni.showModal({ title, content: online[id]?.feeCents && action === "approve" ? "通过后待付款，暂不占名额。" : "确认后将更新服务器记录。",
    async success(r) {
      if (!r.confirm) return;
      try { await change(id, action, { userId }); } catch (e) { flowError(e); }
      refresh();
    },
  });
}

async function upload(path: string, session: string) {
  // #ifdef H5
  const blob = path.startsWith("data:") ? URL.createObjectURL(await (await fetch(path)).blob()) : "";
  if (blob) path = blob;
  // #endif
  try {
    const result = await uni.uploadFile({ url: requireIdentityURL() + "/v1/meetup-images", name: "image", filePath: path,
      header: { Authorization: "Bearer " + session }, timeout: 30000 });
    if (result.statusCode === 401) { if (token() === session) clearAuth(); throw Error("请重新登录"); }
    const body = JSON.parse(result.data);
    if (body.code !== "1000000" || !body.data?.name) throw Error(imageErrors[body?.code] || "图片上传失败，请检查图片格式和大小");
    return String(body.data.name);
  } finally {
    // #ifdef H5
    if (blob) URL.revokeObjectURL(blob);
    // #endif
  }
}
export async function publishPost(form: Form, requestId: string, original?: Post, subscriptions?: Consent[]) {
  assertAuthenticated();
  const session = token()!;
  const pictures: string[] = [];
  for (const src of form.pictures) {
    if (session !== token()) throw Error("账号已切换");
    const existing = original?.pictures.find(key => media(key) === src);
    try {
      pictures.push(existing || await upload(src, session));
    } catch (error) {
      if (error instanceof Error && Object.values(imageErrors).includes(error.message)) {
        throw Error(`第${pictures.length + 1}张${error.message}`);
      }
      throw error;
    }
  }
  if (session !== token()) throw Error("账号已切换");
  const { count, price, paid, ...rest } = form;
  return call<{id:string}>(original ? "/" + original.id : "", { ...rest, subscriptions, meeting: form.meeting.trim() || form.placeName, requestId, pictures,
    capacity: Number(count), revision: original?.revision || 0, feeCents: paid ? Math.round(Number(price)*100) : 0 });
}

const saving = reactive(new Set<string>());
export function savingFavorite(id: string) { return saving.has(id); }
export async function setFavorite(id: string, saved: boolean) {
  if (saving.has(id) || !isRemote(id)) return;
  saving.add(id);
  try {
    await call("/" + id + "/action", { action: saved ? "favorite" : "unfavorite" });
    if (online[id]) online[id].favorited = saved;
    uni.showToast({ title: saved ? "已加入我的收藏" : "已取消收藏", icon: "none" });
  } catch (e) { flowError(e); }
  finally { saving.delete(id); }
}
