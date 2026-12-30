// Always supply an image so the mini program never shares a screenshot of a private meeting point.
export function meetupShare(post?: { id: string; title: string; cancelled: boolean }, cover?: string) {
  const imageUrl = "/static/entry/city-walk.jpg";
  if (!post || post.cancelled || !/^act-[0-9a-f]{48}$/.test(post.id)) {
    return { title: "趣搭局 · 发现同城好局", path: "/pages/groups/index", imageUrl };
  }
  return {
    title: post.title,
    path: "/pages/service-detail/index?id=" + post.id,
    imageUrl: cover?.startsWith("https://") ? cover : imageUrl,
  };
}
