export type Point = { latitude: number; longitude: number };

export function cityName(city: string) {
  return city.trim().replace(/市$/, "");
}
export function regionCity(value: string[]) {
  return cityName(["北京市", "天津市", "上海市", "重庆市"].includes(value[0]) ? value[0] : value[1] || value[0]);
}

export function distanceLabel(m?: number, from = "距你") {
  if (m == null) return "";
  return from + (m < 100 ? "不足100m" : m < 1000 ? "约" + m + "m" : "约" + (m / 1000).toFixed(1) + "km");
}
export function within(m: number | undefined, range: string) {
  return range === "不限" || (m != null && m <= parseInt(range, 10) * 1000);
}

type Candidate = {
  distanceM?: number; category: string; closed: boolean; joined: number; capacity: number; start: string;
};
// Available seats first. Nearby starts and matching interests get a modest bonus.
export function rank(p: Candidate, now: number, interests: Set<string>) {
  const hours = Math.max(0, (Date.parse(p.start.replace(" ", "T") + ":00+08:00") - now) / 3600000);
  const nearby = p.distanceM == null ? 0 : 50 / (1 + p.distanceM / 3000);
  const seats = Math.max(0, p.capacity - p.joined);
  return (p.closed || !seats ? 0 : 100) + nearby + (interests.has(p.category) ? 15 : 0)
    + 20 / (1 + hours / 24) + 10 * seats / p.capacity;
}

export function approximatePoint({ latitude, longitude }: Point): Point | undefined {
  if (!Number.isFinite(latitude) || !Number.isFinite(longitude) || Math.abs(latitude) > 90 || Math.abs(longitude) > 180) return;
  return { latitude: +latitude.toFixed(3), longitude: +longitude.toFixed(3) };
}

export async function currentPoint(silent = false): Promise<Point | undefined> {
  // #ifdef MP-WEIXIN
  try {
    const { latitude, longitude } = await uni.getLocation({ type: "gcj02" });
    const point = approximatePoint({ latitude, longitude });
    if (point) return point;
  } catch {
    // Users may decline. Keep manual browsing available.
  }
  if (silent) return;
  uni.showModal({ title: "未获取到位置", content: "可以手动选择城市继续浏览。如需按距离查找，请检查手机定位和小程序位置权限。", confirmText: "去设置", cancelText: "暂不用",
    success: r => { if (r.confirm) uni.openSetting({}); },
  });
  // #endif
  // #ifndef MP-WEIXIN
  uni.showToast({ title: "请在微信小程序中使用定位", icon: "none" });
  // #endif
}
