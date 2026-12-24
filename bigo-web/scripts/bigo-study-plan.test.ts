import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import vm from 'node:vm'
import { compileTemplate, parse } from '@vue/compiler-sfc'
import ts from 'typescript'
import { ref } from 'vue'
const home = readFileSync(new URL('../src/views/bigo/user/home.vue', import.meta.url), 'utf8')
assert.match(home, /UserPlans|user-plans/, '首页应有学习规划入口')
const p = await import('../src/utils/bigo/study-plan')
let doc = p.newStudyDocument('我的考研规划', 'plan')
assert.equal(p.validateStudyDocument(doc), '')
const one = p.addStudyNode(doc, doc.rootId)
doc = one.document
const two = p.addStudyNode(doc, one.id)
doc = two.document
assert.throws(() => p.reparentStudyNode(doc, one.id, two.id))
assert.throws(() => p.deleteStudyBranch(doc, doc.rootId))
assert.equal(p.deleteStudyBranch(doc, one.id).nodes.length, 1)
doc = p.patchStudyNode(doc, two.id, {
  kind: 'task',
  startDate: '2028-02-28',
  endDate: '2028-02-29',
  estimateMinutes: 120
})
assert.equal(p.studyRange(doc, one.id)?.end, '2028-02-29')
const shifted = p.shiftStudyBranch(doc, one.id, 1)
assert.equal(shifted.nodes.find((n) => n.id === two.id)!.endDate, '2028-03-01')
assert.equal(doc.nodes.find((n) => n.id === two.id)!.endDate, '2028-02-29', '操作不能修改旧快照')
const template = p.createExamTemplate(
  '2027考研',
  '2027-01-01',
  '2027-12-20',
  ['408', '数学二', '英语二', '政治'],
  240
)
assert.equal(p.validateStudyDocument(template), '')
assert.equal(template.nodes.length, 5, '只保留输入的四个目标，不再强制细分')
assert.equal(template.endDate, '2027-12-20')
assert.equal(p.studyProgress(template).percent, 0)
const task = template.nodes.find((n) => n.kind === 'task')!
const completed = p.patchStudyNode(template, task.id, { status: 'done' })
assert.equal(p.studyProgress(completed).done, 1)
const history = new p.StudyHistory()
history.push(template)
assert.deepEqual(history.undo(completed), template)
assert.deepEqual(history.redo(template), completed)
const graph = p.layoutMindmap(template)
assert.equal(graph.positions.length, template.nodes.length)
assert.equal(graph.edges.length, template.nodes.length - 1)
assert.ok(graph.positions.every((n) => n.x >= 0 && n.y >= 0))
const collapsed = p.patchStudyNode(template, template.rootId, { collapsed: true })
assert.ok(p.layoutMindmap(collapsed).positions.length < template.nodes.length)
const bad = p.cloneStudyDoc(doc)
bad.nodes.find((n) => n.id === one.id)!.parentId = two.id
assert.ok(p.validateStudyDocument(bad))
const malicious = p.newStudyDocument('<script>alert(1)</script>', 'mindmap')
const svg = p.renderMindmapSVG(malicious)
assert.doesNotMatch(svg, /<script>/)
assert.match(svg, /&lt;script/)
assert.match(p.exportStudyFreeMind(malicious), /&lt;script/)
assert.match(p.exportStudyMarkdown(template), /^# 2027考研/)
assert.equal(p.addStudyDays('2027-02-29', 1), '')
const ui = readFileSync(new URL('../src/views/bigo/user/study-plans.vue', import.meta.url), 'utf8')
assert.match(ui, /StudyMindmap/)
assert.match(ui, /StudyTimeline/)
assert.match(ui, /revision/)
assert.match(ui, /onBeforeRouteLeave/)
console.log('bigo study planning tests passed')

for (const name of [
  'study-plans.vue',
  'components/StudyMindmap.vue',
  'components/StudyTimeline.vue'
]) {
  const { descriptor } = parse(
    readFileSync(new URL(`../src/views/bigo/user/${name}`, import.meta.url), 'utf8')
  )
  assert.deepEqual(
    compileTemplate({ source: descriptor.template!.content, filename: name, id: name }).errors,
    [],
    `${name} template must compile`
  )
}
function source(name: string) {
  const { descriptor } = parse(
    readFileSync(new URL(`../src/views/bigo/user/${name}`, import.meta.url), 'utf8')
  )
  return ts.createSourceFile(
    name,
    descriptor.scriptSetup!.content,
    ts.ScriptTarget.Latest,
    true,
    ts.ScriptKind.TS
  )
}
function actual(name: string, context: Record<string, any>, tree = source('study-plans.vue')) {
  let expression: ts.Expression | undefined
  for (const statement of tree.statements)
    if (ts.isVariableStatement(statement))
      for (const d of statement.declarationList.declarations)
        if (ts.isIdentifier(d.name) && d.name.text === name) expression = d.initializer
  assert.ok(expression, `actual handler ${name} exists`)
  const code = ts.transpileModule(`const handler=${expression.getText(tree)}; handler`, {
    compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.None }
  }).outputText
  return vm.runInNewContext(`(() => { ${code}; return handler })()`, context)
}
const errors: string[] = []
let resolveSave: (value: any) => void = () => {},
  rejectSave: (value: any) => void = () => {}
const posts: any[] = [],
  calls = { draft: 0, scheduled: 0, removed: 0, cleared: 0 }
const state = {
  document: ref(p.newStudyDocument('第一版', 'plan')),
  currentId: ref(7),
  owner: ref('3'),
  revision: ref(1),
  dirty: ref(true),
  saving: ref(false),
  saveError: ref(''),
  disposed: false,
  editVersion: 1,
  saveTimer: 0,
  plans: ref([{ id: 7, title: '第一版' }]),
  cloneStudyDoc: p.cloneStudyDoc,
  Error,
  clearTimeout: () => calls.cleared++,
  persistDraft: () => calls.draft++,
  scheduleSave: () => calls.scheduled++,
  removeDraft: () => calls.removed++,
  fetchSaveStudyPlan: (...args: any[]) => {
    posts.push(args)
    return new Promise((resolve, reject) => {
      resolveSave = resolve
      rejectSave = reject
    })
  }
}
const save = actual('saveDocument', state)
const first = save()
assert.equal(state.saving.value, true)
assert.equal(await save(), false, 'in-flight save must not start a duplicate request')
state.document.value.title = '请求期间的新编辑'
state.editVersion++
resolveSave({ id: 7, revision: 2, document: posts[0][2] })
assert.equal(await first, false)
assert.equal(state.revision.value, 2)
assert.equal(
  state.document.value.title,
  '请求期间的新编辑',
  'late reply must not replace new edits'
)
assert.equal(state.dirty.value, true)
assert.equal(calls.scheduled, 1)
const second = save()
assert.equal(posts[1][1], 2, 'next write must use returned revision')
resolveSave({ id: 7, revision: 3, document: posts[1][2] })
assert.equal(await second, true)
assert.equal(state.dirty.value, false)
assert.equal(calls.removed, 1)
state.dirty.value = true
state.saveTimer = 123
const failed = save()
rejectSave(new Error('规划已在其他窗口更新'))
assert.equal(await failed, false)
assert.equal(state.dirty.value, true)
assert.match(state.saveError.value, /其他窗口/)
assert.equal(state.saveTimer, undefined)
assert.equal(calls.scheduled, 1, 'conflicts must not automatically retry over another device')
const switched = save()
state.owner.value = '4'
state.currentId.value = 8
state.revision.value = 9
state.saving.value = false
resolveSave({ id: 7, revision: 4, document: posts[3][2] })
assert.equal(await switched, false)
assert.equal(state.revision.value, 9, 'another account must not accept the previous response')

const events: any[][] = []
const timeline = {
  drag: ref<any>(),
  dayWidth: ref(12),
  emit: (...a: any[]) => events.push(a),
  addStudyDays: p.addStudyDays,
  studyDay: p.studyDay,
  STUDY_DAY: p.STUDY_DAY
}
const tree = source('components/StudyTimeline.vue')
const begin = actual('begin', timeline, tree),
  move = actual('move', timeline, tree),
  finish = actual('finish', timeline, tree)
const pointer = (x: number) => ({
  button: 0,
  clientX: x,
  pointerId: 1,
  currentTarget: { setPointerCapture: () => {} }
})
const row = { node: { id: 'task' }, range: { start: '2028-02-28', end: '2028-02-29' } }
begin(pointer(100), row, 'move')
move(pointer(136))
assert.equal(events.filter((e) => e[0] === 'shift').length, 0, 'pointer move is preview only')
finish()
assert.deepEqual(events.at(-1), ['shift', 'task', 3])
finish()
assert.equal(events.filter((e) => e[0] === 'shift').length, 1)
begin(pointer(100), row, 'start')
move(pointer(300))
finish()
assert.deepEqual(
  events.at(-1),
  ['resize', 'task', '2028-02-29', '2028-02-29'],
  'resize cannot reverse dates'
)
begin(pointer(100), row, 'end')
move(pointer(76))
timeline.drag.value = undefined
finish()
assert.equal(events.filter((e) => e[0] === 'resize').length, 1, 'cancelled drag makes no change')
const keyboard = actual(
  'keyDown',
  {
    emit: (...a: any[]) => events.push(a),
    beginTopic: (sibling: boolean) => events.push(['add', sibling]),
    props: { selectedId: 'task' },
    cancelPointer: () => {},
    finishRename: () => {},
    startRename: () => {}
  },
  source('components/StudyMindmap.vue')
)
const key = (key: string, extra = {}) => ({
  key,
  ctrlKey: false,
  metaKey: false,
  shiftKey: false,
  target: { matches: () => false },
  preventDefault: () => {},
  ...extra
})
keyboard(key('Tab'))
assert.deepEqual(events.at(-1), ['add', false])
keyboard(key('Enter'))
assert.deepEqual(events.at(-1), ['add', true])
keyboard(key('z', { metaKey: true }))
assert.deepEqual(events.at(-1), ['undo'])
keyboard(key('z', { ctrlKey: true, shiftKey: true }))
assert.deepEqual(events.at(-1), ['redo'])
keyboard(key('s', { metaKey: true }))
assert.deepEqual(events.at(-1), ['save'])
const beforeTyping = events.length
keyboard(key('Tab', { target: { matches: () => true } }))
assert.equal(events.length, beforeTyping, 'typing inside the editor must not add a node')
for (const link of [
  'javascript:alert(1)',
  '//example.com',
  '/\\example.com',
  'https://',
  'https://u:p@example.com'
])
  assert.equal(p.safeStudyLink(link), false)
assert.equal(p.safeStudyLink('/user-home'), true)
assert.equal(p.safeStudyLink('https://example.com'), true)
const loadDoc = p.newStudyDocument('负荷', 'plan')
loadDoc.dailyMinutes = 60
const loadTask = p.makeStudyNode('测试任务', loadDoc.rootId, 'task')
Object.assign(loadTask, { startDate: '2028-02-28', endDate: '2028-03-01', estimateMinutes: 240 })
loadDoc.nodes.push(loadTask)
assert.ok(p.studyWarnings(loadDoc).includes('3 天的均摊预估超过每日可用时间'))
loadTask.status = 'paused'
assert.ok(!p.studyWarnings(loadDoc).some((message) => message.includes('均摊')))
loadTask.status = 'pending'
const later = p.makeStudyNode('后续', loadDoc.rootId, 'task')
Object.assign(later, { startDate: '2028-02-29', endDate: '2028-03-02', dependsOn: [loadTask.id] })
loadDoc.nodes.push(later)
const repaired = p.repairStudyDependencies(loadDoc)
assert.equal(repaired.nodes.at(-1)!.startDate, '2028-03-02')
assert.equal(repaired.nodes.at(-1)!.endDate, '2028-03-04')
assert.equal(later.startDate, '2028-02-29', '顺延不应修改旧快照')
const longTitle = p.newStudyDocument('知识点', 'mindmap')
longTitle.nodes.push(p.makeStudyNode('概念'.repeat(70), longTitle.rootId))
const longGraph = p.layoutMindmap(longTitle)
assert.ok(
  longGraph.positions.find((node) => node.node.id !== longTitle.rootId)!.height >= 240,
  '长标题应扩展节点高度而非截断'
)
assert.equal(p.mindTitleLines('概念'.repeat(70)).join(''), '概念'.repeat(70))
const dependency = p.cloneStudyDoc(doc)
dependency.nodes.find((n) => n.id === one.id)!.dependsOn = [two.id]
assert.ok(p.validateStudyDocument(dependency))
assert.equal(errors.length, 0)
const apiSource = ts.createSourceFile(
  'api.ts',
  readFileSync(new URL('../src/api/bigo.ts', import.meta.url), 'utf8'),
  ts.ScriptTarget.Latest,
  true
)
const importFunction = apiSource.statements.find(
  (s) => ts.isFunctionDeclaration(s) && s.name?.text === 'fetchImportStudyPlan'
)!
const importCode = ts.transpileModule(
  importFunction.getText(apiSource).replace(/^export\s+/, '') + '\nfetchImportStudyPlan',
  { compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.None } }
).outputText
let transport: any
const importAPI = vm.runInNewContext(importCode, {
  FormData,
  request: {
    post: (config: any) => {
      transport = config
      return Promise.resolve({})
    }
  }
})
await importAPI(new File(['# 考研'], 'plan.md'))
assert.ok(transport.data instanceof FormData, '导图文件应放在上传正文，而非URL查询参数')
assert.equal(transport.data.get('file').name, 'plan.md')
assert.equal(transport.params, undefined)
console.log('study plan import multipart transport passed')
console.log(
  'study planning interactions, save conflicts, account isolation and template compilation passed'
)
