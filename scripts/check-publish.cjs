// Run with node scripts/check-publish.cjs. Exercise the mini-program storage branch.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const ts = require('typescript');
const source = fs.readFileSync('src/stores/publish.ts', 'utf8')
  .replace(/\/\/ #ifdef H5[\s\S]*?\/\/ #endif/g, '');
const { outputText } = ts.transpileModule(source, {
  compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 },
});
const store = {};
const user = { id: '42' };
const db = new Map();
const removed = [];
let full = false;
const uni = {
  removeStorageSync: k => db.delete(k),
  getStorageSync: k => structuredClone(db.get(k)),
  setStorageSync(k, v) {
    if (full) throw Error('storage full');
    db.set(k, structuredClone(v));
  },
  async saveFile({ tempFilePath }) {
    assert(!tempFilePath.startsWith('saved/'));
    return { savedFilePath: 'saved/' + tempFilePath };
  },
  removeSavedFile: ({ filePath }) => removed.push(filePath),
};
const migration = {};
vm.runInNewContext(ts.transpileModule(fs.readFileSync('src/utils/brand-storage.ts','utf8'), {
  compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 },
}).outputText, { exports: migration, uni });
vm.runInNewContext(outputText, {
  exports: store, uni,
  require: name => name === "../utils/brand-storage" ? migration : ({ authState: { session: { user } }, assertAuthenticated() {} }),
});

async function run() {
  const oldKey = migration.legacyKey('jushe-publish-v1-42');
  db.set(oldKey, { posts: [], draft: { pictures: ['saved/original'] } });
  full = true;
  assert.equal(store.library('42').draft.pictures[0], 'saved/original');
  assert(db.has(oldKey));
  full = false;
  assert.equal(store.library('42').draft.pictures[0], 'saved/original');
  assert(!db.has(oldKey) && db.has('jushe-publish-v1-42'));
  db.clear();
  const form = store.emptyForm();
  assert(store.contentError(form));
  assert(store.timeError(form));
  Object.assign(form, {
    title: '周末互拍', body: '一起拍照', category: '陪拍', tags: ['人像互拍'],
    area: '武康路', meeting: '路牌下', count: '6', pictures: ['a', 'b'],
    deadline: '2099-01-01 12:00', start: '2099-01-01 14:00', end: '2099-01-01 16:00',
  });
  assert(!store.contentError(form) && !store.timeError(form));
  assert(store.timeError({ ...form, deadline: form.end }));
  assert(store.countError({ ...form, count: '0' }));
  assert(store.locationError({ ...form, meeting: '' }));
  assert(!store.locationError({ ...form, meeting: '', city: '上海', placeName: '武康大楼', latitude: 31.2, longitude: 121.43 }));
  assert(store.locationError({ ...form, meeting: '', city: '', placeName: '武康大楼' }));
  assert(!store.countError({ ...store.emptyForm(), count: '5' }));
  assert(!store.locationError({ ...store.emptyForm(), area: '徐汇区', meeting: '路牌下' }));
  assert(!store.timeError({ ...form, area: '', count: '' }));
  assert(store.signupError({ ...form, paid: true, price: '25' }));
  assert(store.signupError({ ...form, paid: true, price: '0.001', usage: '场地' }));
  assert(!store.signupError({ ...form, paid: true, price: '25.50', usage: '场地' }));
  const pending = new Set();
  await store.saveLocal('42', form, false, pending);
  form.pictures = ['c', 'saved/b'];
  full = true;
  await assert.rejects(store.saveLocal('42', form, true, pending), /storage full/);
  assert.equal(store.library('42').draft.pictures[0], 'saved/a');
  assert.equal(removed.length, 0);
  full = false;
  await store.saveLocal('42', form, true, pending);
  assert.deepEqual(removed, ['saved/a']);
  assert.equal(store.library('42').draft, undefined);
  assert.deepEqual(store.library('42').posts[0].pictures, ['saved/c', 'saved/b']);
  user.id = '43';
  assert.equal(store.library('43').posts.length, 0);
  assert.throws(() => store.library('42'));
  console.log('Publish validation, draft recovery, file retry and account isolation passed.');
}
run().catch(error => { console.error(error); process.exitCode = 1; });
