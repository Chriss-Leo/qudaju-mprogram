const assert = require("node:assert/strict");
const fs = require("node:fs");
const ts = require("typescript");
const vm = require("node:vm");
const vue = require("vue");
const { outputText } = ts.transpileModule(fs.readFileSync("src/stores/subscriptions.ts", "utf8").replaceAll("import.meta.env.DEV", "true"), {
  compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 },
});
const authState = vue.reactive({session: {accessToken: "one"}});
const templates = {application:"new",review:"result",invite:"chat",cancel:"cancel",start:"start"};
const saved = [];
let refresh, dialog, config = {templates: {}, active: []};
const deps = {
  vue, "@dcloudio/uni-app": {onShow(fn) { refresh = fn; }}, "./auth": {authState},
  "../api/identity": {async request(path, method, token, body) {
    assert.equal(path, "/v1/wechat/subscriptions");
    if (method === "GET") return config;
    saved.push({token, body});
  }},
};
const store = {};
let calls = 0;
const warnings = [];
vm.runInNewContext(outputText, {exports:store, console:{warn:(_, reason)=>warnings.push(reason)}, require: key => deps[key], uni: {
  requestSubscribeMessage(opts) { calls++; dialog = opts; }, showToast() {},
}});
(async () => {
  store.useSubscriptions();
  await refresh();
  assert.equal(store.reminders("a","host").length,0);
  const ask = store.useSubmitSubscriptions();
  assert.equal((await ask()).length, 0);
  assert.equal(calls, 0);
  assert.match(warnings.at(-1), /未配置当前场景/);
  config = {templates,active:[]};
  await refresh();
  assert.equal(store.reminders("a","host")[0].topic,"application");
  assert.equal(store.reminders("a","withdrawn").length,0);
  assert.equal(store.reminders("a","joined",true).length,2);
  const items = store.reminders("a","review",false);
  let done = store.subscribe(items);
  assert.deepEqual(Array.from(dialog.tmplIds),["result","cancel","chat"]);
  await store.subscribe(items);
  assert.equal(calls,1);
  dialog.success({result:"accept",cancel:"reject",chat:"ban"});
  await done;
  assert.equal(saved.length,1);
  assert.equal(saved[0].body.topic,"review");
  assert.ok(store.reminders("a","review",false)[0].active);
  done = store.subscribe(store.reminders("a","review",false));
  assert.deepEqual(Array.from(dialog.tmplIds),["cancel","chat"]);
  dialog.fail({});
  await done;
  assert.equal(saved.length,1);
  done = store.subscribe(store.reminders("a","joined",true));
  authState.session = {accessToken:"two"};
  dialog.success({start:"accept"});
  await done;
  assert.equal(saved.length,1);
  assert.equal(store.subscribing.value,false);
  config = {templates,active:[]};
  await refresh();
  const publishing = ask();
  assert.deepEqual(Array.from(dialog.tmplIds), ["new"]);
  dialog.success({new:"accept"});
  const choices = await publishing;
  assert.equal(choices[0].topic,"application");
  assert.equal(await ask(),choices);
  assert.equal(saved.length,1,"No standalone grant before publication");

  // Exercise the real confirmation handler, including duplicate taps and business retries.
  const item = vue.reactive({id:"b", review:true, feeCents:0, revision:1, joined:0, capacity:2, status:""});
  const requests = [], redirects = [], errors = [];
  const source = fs.readFileSync("src/pages/group-apply/index.vue","utf8").split('<script setup lang="ts">')[1].split("</script>")[0];
  const page = {};
  const modules = {
    vue, "../../stores/subscriptions":store,
    "../../utils/use-flow-id":{useFlowId:()=>vue.ref("b")},
    "../../utils/flow-navigation":{flowError:e=>errors.push(e)},
    "../../stores/online":{online:{b:item},isRemote:()=>true,usePosts:()=>({loading:vue.ref(false)}),
      change:async (id,action,data)=>{requests.push({id,action,data});if(requests.length===1) throw Error("retry");}},
  };
  const js = ts.transpileModule(source+"\nexport { submit };",{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText;
  vm.runInNewContext(js,{exports:page,require:key=>modules[key]||{},uni:{redirectTo:o=>redirects.push(o)}});
  await refresh();
  let submission=page.submit();
  assert.deepEqual(Array.from(dialog.tmplIds),["result","cancel","chat"]);
  const promptCount=calls;
  await page.submit();
  assert.equal(requests.length,0);
  dialog.success({result:"accept",cancel:"reject",chat:"accept"});
  await submission;
  assert.equal(errors.length,1);
  assert.equal(redirects.length,0);
  await page.submit();
  assert.equal(calls,promptCount);
  assert.equal(requests[1].data.subscriptions,requests[0].data.subscriptions);
  assert.deepEqual(Array.from(requests[1].data.subscriptions,x=>x.topic),["review","invite"]);
  assert.equal(redirects.length,1);
  item.review=false;
  submission=page.submit();
  assert.deepEqual(Array.from(dialog.tmplIds),["start","cancel","chat"]);
  dialog.fail({errCode:20001});
  await submission;
  assert.match(warnings.at(-1), /20001/);
  assert.equal(requests[2].data.subscriptions.length,0);
  item.feeCents=100;
  submission=page.submit();
  assert.deepEqual(Array.from(dialog.tmplIds),["cancel","chat"]);
  dialog.success({cancel:"reject",chat:"reject"});
  await submission;
  assert.equal(requests[3].data.subscriptions.length,0);
  const total=calls;
  item.joined=2;
  await page.submit();
  assert.equal(calls,total);
  assert.equal(requests.length,4);
  assert.equal(saved.length,1);
  console.log("Submit: publication, reviewed, direct, unpaid, failed authorization, retry and full capacity passed.");
  console.log("Subscription consent, disabled state, duplicate taps, partial acceptance, failure and account switching passed.");
})().catch(e=>{console.error(e);process.exit(1);});
