// Node regression for the WeChat-only location path, with no access to device GPS.
const assert = require("node:assert/strict");
const ts = require("typescript");
const fs = require("node:fs");
const source = fs.readFileSync("src/utils/location.ts", "utf8")
  .replace(/\/\/ #ifndef MP-WEIXIN[\s\S]*?\/\/ #endif/g, "");
const { outputText } = ts.transpileModule(source, {
  compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 },
});
const location = {};
let refused = false;
const uni = {
  getLocation: async ({ type }) => {
    assert.equal(type, "gcj02");
    return { latitude: 31.223123, longitude: 121.445321 };
  },
  showModal() { refused = true; },
};
new Function("exports", "uni", outputText)(location, uni);
async function check() {
  const point = await location.currentPoint();
  assert.deepEqual(point, { latitude: 31.223, longitude: 121.445 });
  uni.getLocation = async () => { throw Error("denied"); };
  assert.equal(await location.currentPoint(), undefined);
  assert.ok(refused);
  refused = false;
  assert.equal(await location.currentPoint(true), undefined);
  assert.equal(refused, false);
  assert.equal(location.approximatePoint({latitude: 95, longitude: 0}), undefined);
  assert.equal(location.distanceLabel(1500, "距选点"), "距选点约1.5km");
  assert.equal(location.regionCity(["上海市", "市辖区", "静安区"]), "上海");
  assert.equal(location.regionCity(["浙江省", "杭州市", "西湖区"]), "杭州");
  for (const n of [1, 3, 5]) {
    const range = n + "km内";
    assert(location.within(n * 1000, range));
    assert(!location.within(n * 1000 + 100, range));
    assert(!location.within(undefined, range));
  }
  assert(location.within(undefined, "不限"));
  assert.equal(location.distanceLabel(0), "距你不足100m");
  const activity = { distanceM: 500, start: "2030-01-02 12:00", capacity: 5, joined: 2, category: "桌游" };
  const score = (extra, interests = []) => location.rank({ ...activity, ...extra }, Date.parse("2030-01-01T00:00Z"), new Set(interests));
  assert(score({}) > score({ distanceM: 4000 }));
  assert(score({ distanceM: 10000 }) > score({ joined: 5 }));
  assert(score({}, ["桌游"]) > score({}));
  if (process.argv[2]) {
    const response = await fetch(process.argv[2] + "/v1/meetup-discovery", {
      method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(point),
    });
    const { data } = await response.json();
    const samples = data.filter(p => ["静安寺","衡山路","苏州河","武康路","苏河湾"].includes(p.area));
    assert.deepEqual([1,3,5].map(n => samples.filter(p => location.within(p.distanceM,n+"km内")).length), [1,4,5]);
    for (const p of data) for (const key of ["latitude","longitude","placeName","meeting"]) assert(!(key in p));
  }
  console.log("Location tests passed");
}
check().catch(e => { console.error(e); process.exitCode = 1; });
