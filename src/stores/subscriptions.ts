import { ref, watch } from "vue";
import { onShow } from "@dcloudio/uni-app";
import { request } from "../api/identity";
import { authState } from "./auth";

export const labels = { application: "新报名", review: "审核结果", cancel: "活动取消", start: "开始前一小时", invite: "聊天邀请" };
type Topic = keyof typeof labels;
interface Grant { meetupId: string; topic: Topic; templateId: string }
export type Consent = Pick<Grant, "topic" | "templateId"> & { requestId: string };
interface Options { templates: Partial<Record<Topic, string>>; active: Grant[] }
const path = "/v1/wechat/subscriptions";
const token = () => authState.session?.accessToken;
const options = ref<Options>();
export const subscribing = ref(false);
function diagnostic(reason: string) {
  if (import.meta.env.DEV) console.warn("[微信订阅]", reason);
}
let revision = 0;
watch(token, () => { revision++; options.value = undefined; }, { flush: "sync" });

export function useSubscriptions() {
  async function refresh() {
    const session = token();
    if (!session || typeof uni.requestSubscribeMessage !== "function") return;
    const current = ++revision;
    try {
      const data = await request<Options>(path, "GET", session);
      if (current === revision && session === token()) options.value = data;
    } catch {
      // A reminder service outage must not prevent registration or member management.
      if (current === revision) {
        options.value = undefined;
        diagnostic("订阅配置请求失败，请检查 /v1/wechat/subscriptions");
      }
    }
  }
  onShow(refresh);
  watch(token, refresh);
}

export function reminders(meetupId: string, status: string, hasThread: boolean) {
  const config = options.value;
  if (!config) return [];
  const topics: Topic[] = [];
  if (status === "host") topics.push("application");
  if (["review", "joined", "payment", "ongoing"].includes(status)) {
    if (status === "review") topics.push("review");
    if (status === "joined") topics.push("start");
    topics.push("cancel");
    if (!hasThread) topics.push("invite");
  }
  return topics.flatMap(topic => {
    const templateId = config.templates[topic];
    if (!templateId) return [];
    const active = config.active.some(g => g.meetupId === meetupId && g.topic === topic && g.templateId === templateId);
    return [{ meetupId, topic, templateId, active }];
  });
}

// Call before any network work so WeChat still sees the original user gesture.
async function authorize(pending: ReturnType<typeof reminders>): Promise<Consent[]> {
  const result = await new Promise<Record<string, string>>((resolve, reject) => uni.requestSubscribeMessage({
    tmplIds: pending.map(i => i.templateId),
    success: value => resolve(value as unknown as Record<string, string>),
    fail: reject,
  }));
  return pending.filter(i => result[i.templateId] === "accept").map(({ topic, templateId }) => ({
    topic, templateId, requestId: "wx-" + Date.now() + "-" + Math.random().toString(36).slice(2),
  }));
}

// Keep decisions in this page only. A retry reuses the same request IDs, including after a lost response.
export function useSubmitSubscriptions() {
  useSubscriptions();
  let last: { session: string; key: string; choices: Consent[] } | undefined;
  return async (post?: { id: string; review: boolean; feeCents: number }): Promise<Consent[]> => {
    const session = token();
    const status = !post ? "host" : post.review ? "review" : post.feeCents ? "payment" : "joined";
    const items = reminders(post?.id || "", status, false);
    const pending = items.filter(i => !i.active);
    if (!session || !pending.length || subscribing.value) {
      if (!session) diagnostic("未登录，跳过授权");
      else if (typeof uni.requestSubscribeMessage !== "function") diagnostic("当前环境不支持微信订阅");
      else if (!options.value) diagnostic("订阅配置尚未就绪");
      else if (!items.length) diagnostic("服务端未配置当前场景的订阅模板，跳过授权");
      else if (!pending.length) diagnostic("已订阅当前场景的全部提醒");
      else diagnostic("正在请求授权，跳过重复调用");
      return [];
    }
    const key = JSON.stringify([post?.id, status, pending.map(i => i.templateId)]);
    if (last?.session === session && last.key === key) return last.choices;
    subscribing.value = true;
    try {
      const choices = await authorize(pending).catch((error: unknown) => {
        const code = (error as { errCode?: number } | null)?.errCode;
        diagnostic("微信授权调用失败，错误码 " + (typeof code === "number" ? code : "未知"));
        return [];
      });
      if (session !== token()) throw Error("登录状态已变化，请重新提交");
      last = { session, key, choices };
      return choices;
    } finally {
      subscribing.value = false;
    }
  };
}

export async function subscribe(items: ReturnType<typeof reminders>) {
  const session = token();
  const pending = items.filter(i => !i.active);
  if (!session || !pending.length || subscribing.value) return;
  subscribing.value = true;
  const toast = (title: string) => uni.showToast({ title, icon: "none" });
  try {
    const accepted = await authorize(pending);
    if (session !== token()) return;
    if (!accepted.length) return toast("未开启提醒，可在微信设置中调整");
    let saved = 0;
    for (const { topic, templateId, requestId } of accepted) {
      if (session !== token()) return;
      const grant = { meetupId: pending[0].meetupId, topic, templateId };
      try {
        await request(path, "POST", session, { ...grant, requestId });
        if (session !== token()) return;
        revision++;
        options.value?.active.push(grant);
        saved++;
      } catch { /* Other accepted reminders are independent. */ }
    }
    if (session === token()) toast(saved === accepted.length ? `已订阅 ${saved} 项一次性提醒` : "部分提醒未保存，请刷新后重试");
  } catch {
    if (session === token()) toast("微信订阅未完成，请稍后重试");
  } finally { subscribing.value = false; }
}
