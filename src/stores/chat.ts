import { computed, onUnmounted, ref, watch, type Ref } from "vue";
import { onHide, onShow } from "@dcloudio/uni-app";
import { request, UnauthorizedError } from "../api/identity";
import { identityBaseURL } from "../config/identity";
import { assertAuthenticated, authState, clearAuth, isAuthenticated } from "./auth";
import { flowError } from "../utils/flow-navigation";

export interface Thread {
  id: string; groupId: string; title: string; peerId: string; nickname: string; avatar: string;
  incoming: boolean; note: string; status: "pending" | "accepted" | "rejected";
  closed: boolean; seen: boolean; lastText: string; unread: number; updatedAt: string;
}
interface Notice { id: string; groupId: string; title: string; body: string; seen: boolean; createdAt: string }
interface Inbox { threads: Thread[]; notices: Notice[] }
interface Message { id: string; mine: boolean; text: string; createdAt: string }
interface Conversation { thread: Thread; messages: Message[] }
const session = () => authState.session?.accessToken;
export const unreadCount = ref(0);
const inbox = ref<Inbox>({ threads: [], notices: [] });
watch(session, () => {
  unreadCount.value = 0;
  inbox.value = { threads: [], notices: [] };
}, { flush: "sync" });

export function person(t: Thread) {
  return { id: t.peerId, nickname: t.nickname, avatar: t.avatar.startsWith("/v1/media/avatars/") ? identityBaseURL + t.avatar : t.avatar };
}
export function timestamp(value: string) {
  const d = new Date(value);
  const pad = (n: number) => String(n).padStart(2,"0");
  return [pad(d.getMonth()+1),pad(d.getDate())].join("/") + " " + pad(d.getHours()) + ":" + pad(d.getMinutes());
}
async function api<T>(path: string, data?: object) {
  assertAuthenticated();
  const token = session();
  try {
    const result = await request<T>("/v1" + path, data ? "POST" : "GET", token, data);
    if (token !== session()) throw Error("登录状态已变化");
    return result;
  } catch (e) {
    if (e instanceof UnauthorizedError && token === session()) clearAuth();
    throw e;
  }
}

// No polling or automatic read acknowledgements from hidden pages.
function poll(task: (current: () => boolean) => Promise<void>, delay: number) {
  const error = ref("");
  const loading = ref(false);
  const visible = ref(false);
  let timer: ReturnType<typeof setTimeout> | undefined;
  let version = 0;
  function stop() {
    version++;
    clearTimeout(timer);
    loading.value = false;
  }
  async function refresh() {
    stop();
    if (!visible.value || !isAuthenticated.value) return;
    const n = version;
    const current = () => n === version && visible.value && isAuthenticated.value;
    loading.value = true;
    try {
      await task(current);
      if (current()) error.value = "";
    } catch (e) {
      if (current()) error.value = e instanceof Error ? e.message : "加载失败";
    } finally {
      if (current()) {
        loading.value = false;
        timer = setTimeout(refresh, delay);
      }
    }
  }
  onShow(() => { visible.value = true; void refresh(); });
  onHide(() => { visible.value = false; stop(); });
  onUnmounted(() => { visible.value = false; stop(); });
  watch(session, refresh);
  return { refresh, loading, error };
}
export function useUnread() {
  poll(async current => {
    const n = await api<number>("/inbox/unread");
    if (current()) unreadCount.value = n;
  }, 12000);
  return unreadCount;
}
export function useInbox() {
  const state = poll(async current => {
    const data = await api<Inbox>("/inbox");
    if (current()) inbox.value = data;
  }, 6000);
  return { ...state, inbox };
}
export async function markNotices() {
  const list = inbox.value.notices;
  if (!list.some(n => !n.seen)) return;
  await api("/inbox/read", { through: list[0].id });
  list.forEach(n => { n.seen = true; });
}
export function invite(groupId: string, userId: string, note: string) {
  return api<{ id: string }>("/meetups/" + groupId + "/invite", { userId, note });
}
export function act(id: string, action: "send"|"read"|"accept"|"reject"|"block"|"report", extra = {}) {
  return api("/chats/" + encodeURIComponent(id) + "/action", { action, ...extra });
}

export function useConversation(id: Ref<string>, chat: boolean) {
  const thread = ref<Thread>();
  const messages = ref<Message[]>([]);
  const older = ref(false);
  const historyBusy = ref(false);
  const endpoint = () => "/chats/" + encodeURIComponent(id.value);
  const state = poll(async current => {
    if (!id.value) return;
    const last = messages.value[messages.value.length - 1]?.id;
    const result = await api<Conversation>(endpoint() + (last ? "?after=" + last : ""));
    if (!current()) return;
    thread.value = result.thread;
    if (!last) older.value = result.messages.length === 50;
    if (chat && result.messages.length) messages.value.push(...(last ? result.messages : result.messages.reverse()));
    const through = messages.value[messages.value.length - 1]?.id;
    if ((result.thread.incoming && !result.thread.seen) || (chat && through && result.thread.unread)) {
      await act(id.value, "read", { through });
    }
  }, chat ? 2500 : 6000);
  watch([id, session], () => {
    thread.value = undefined;
    messages.value = [];
    older.value = false;
    void state.refresh();
  }, { flush: "sync" });
  async function history() {
    if (historyBusy.value || !messages.value.length) return;
    const key = id.value;
    historyBusy.value = true;
    try {
      const res = await api<Conversation>(endpoint() + "?before=" + messages.value[0].id);
      if (key !== id.value) return;
      messages.value.unshift(...res.messages.reverse());
      older.value = res.messages.length === 50;
    } catch (e) { flowError(e); } finally { historyBusy.value = false; }
  }
  function safety() {
    const key = id.value;
    const reasons = ["骚扰或辱骂", "广告或诈骗", "其他违规内容"];
    uni.showActionSheet({ itemList: ["举报会话", "拉黑对方"], success: result => {
      if (result.tapIndex === 0) {
        uni.showActionSheet({ itemList: reasons, success: async r => {
          try {
            await act(key,"report",{text:reasons[r.tapIndex]});
            uni.showToast({ title: "举报已记录", icon: "none" });
          } catch (e) { flowError(e); }
        } });
      } else uni.showModal({ title: "拉黑对方？", content: "双方将不能再邀请或发送消息。历史保留，当前版本暂不支持解除拉黑。", success: async r => {
        if (!r.confirm) return;
        try { await act(key, "block"); await state.refresh(); } catch (e) { flowError(e); }
      } });
    } });
  }
  const peer = computed(() => thread.value && person(thread.value));
  return { ...state, thread, peer, messages, history, older, safety };
}
