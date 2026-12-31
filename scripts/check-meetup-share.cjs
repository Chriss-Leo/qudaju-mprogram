// Run with node scripts/check-meetup-share.cjs from the project root.
const assert = require("node:assert/strict");
const fs = require("node:fs");
const ts = require("typescript");
const source = fs.readFileSync("src/utils/meetup-share.ts", "utf8");
const { outputText } = ts.transpileModule(source, {
  compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 },
});
const api = {};
new Function("exports", outputText)(api);
const post = {
  id: "act-" + "a".repeat(48), title: "周六桌游局", cancelled: false,
  meeting: "私密集合点", status: "joined", favorited: true,
};
const imageUrl = "https://example.org/v1/meetup-images/cover.jpg";
assert.deepEqual(api.meetupShare(post, imageUrl), {
  title: post.title, path: "/pages/service-detail/index?id=" + post.id, imageUrl,
});
const fallback = api.meetupShare();
assert.equal(fallback.title, "局社 · 发现同城好局");
assert.ok(fs.existsSync("src" + fallback.imageUrl));
assert.equal(api.meetupShare(post, "http://localhost/cover.jpg").imageUrl, fallback.imageUrl);
assert.equal(api.meetupShare(post).imageUrl, fallback.imageUrl);
assert.deepEqual(api.meetupShare({ ...post, cancelled: true }, imageUrl), fallback);
assert.deepEqual(api.meetupShare({ ...post, id: post.id + "&user=123" }, imageUrl), fallback);
console.log("Share: public fields, deep link and cover fallback passed.");
