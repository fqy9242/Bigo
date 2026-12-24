import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import vm from 'node:vm'
import ts from 'typescript'
import { ref } from 'vue'
import { compileTemplate, parse } from '@vue/compiler-sfc'
import * as core from '../src/utils/bigo/study-plan'

const goals = ['数学二：学完函数与极限', '408：完成CPU章节', '英语二：精读两篇阅读']
const plan = core.createExamTemplate('考研', '2027-01-01', '2027-12-20', goals, 0)
assert.equal(
  plan.nodes.length,
  goals.length + 1,
  '新规划只保留用户写下的几件事，不自动拆成多层阶段和数十个任务'
)
assert.ok(plan.nodes.slice(1).every((n) => n.parentId === plan.rootId && n.kind === 'task'))
assert.deepEqual(
  plan.nodes.slice(1).map((n) => n.title),
  goals
)
assert.equal(core.validateStudyDocument(plan), '')
assert.equal(plan.nodes[1].estimateMinutes, 0, '不虚构每个任务的学习时长')
const week = await import('../src/utils/bigo/study-week')
assert.equal(week.studyWeekStart('2028-01-02'), '2027-12-27')
assert.equal(week.studyWeekStart('2028-01-03'), '2028-01-03')
assert.equal(week.studyWeekStart('2027-02-29'), '')
const added = week.addStudyTask(plan, '补充一个重点', '2027-01-04')
assert.equal(added.document.nodes.at(-1)!.endDate, '2027-01-10')
assert.equal(plan.nodes.length, 4)
const moved = week.scheduleStudyWeek(added.document, added.id, '2027-01-11')
assert.equal(moved.nodes.at(-1)!.startDate, '2027-01-11')
assert.equal(moved.nodes.at(-1)!.endDate, '2027-01-17')
assert.equal(added.document.nodes.at(-1)!.startDate, '2027-01-04')
const unscheduled = week.scheduleStudyWeek(moved, added.id, '')
assert.equal(unscheduled.nodes.at(-1)!.startDate, '')
assert.equal(unscheduled.nodes.at(-1)!.endDate, '')
const finished = core.patchStudyNode(added.document, added.id, { status: 'done' })
const advanced = week.carryStudyWeek(finished, '2027-01-04')
assert.equal(advanced.nodes.at(-1)!.startDate, '2027-01-04', '顺延不能移动已完成任务')
const advancedUnfinished = week.carryStudyWeek(added.document, '2027-01-04')
assert.equal(advancedUnfinished.nodes.at(-1)!.startDate, '2027-01-11')
assert.equal(advancedUnfinished.nodes.at(-1)!.endDate, '2027-01-17')
assert.throws(() => week.addStudyTask(plan, '  ', '2027-01-04'))
assert.throws(() => week.addStudyTask(plan, '日期错误', 'wrong'))
const review = await import('../src/utils/bigo/study-review')
let daily = review.newDailyStudyReview('2027-01-04')
assert.equal(daily.kind, 'review')
assert.equal(core.validateStudyDocument(daily), '')
const first = review.appendReviewTopic(daily, '数学', '函数与极限')
daily = first.document
const second = review.appendReviewTopic(daily, '数学', '连续性')
daily = second.document
assert.equal(daily.nodes.length, 4, '同一个科目应该复用，而不是重复创建')
assert.equal(
  daily.nodes.find((n) => n.id === first.id)!.parentId,
  daily.nodes.find((n) => n.id === second.id)!.parentId
)
assert.ok(
  daily.nodes.every((n) => n.kind === 'topic'),
  '每日复盘记录知识结构，而非刷题完成状态'
)
assert.equal(core.layoutMindmap(daily).edges.length, 3)
const noted = core.patchStudyNode(daily, first.id, {
  notes: String.raw`### 没弄懂\n$\lim_{x\to0}\frac{\sin x}{x}$`
})
assert.match(core.exportStudyMarkdown(noted), /函数与极限/)
assert.match(core.exportStudyMarkdown(noted), /没弄懂/)
assert.throws(() => review.newDailyStudyReview('2027-02-29'))
for (const name of [
  'study-plans.vue',
  'components/StudyWeekBoard.vue',
  'components/StudyDailyReview.vue'
]) {
  const { descriptor } = parse(
    readFileSync(new URL(`../src/views/bigo/user/${name}`, import.meta.url), 'utf8')
  )
  assert.deepEqual(
    compileTemplate({ source: descriptor.template!.content, filename: name, id: name }).errors,
    []
  )
}
console.log('practical weekly planning and hierarchical daily review tests passed')

function actual(name: string, context: Record<string, any>, filename = 'study-plans.vue') {
  const { descriptor } = parse(
    readFileSync(new URL(`../src/views/bigo/user/${filename}`, import.meta.url), 'utf8')
  )
  const tree = ts.createSourceFile(
    filename,
    descriptor.scriptSetup!.content,
    ts.ScriptTarget.Latest,
    true,
    ts.ScriptKind.TS
  )
  let expr: ts.Expression | undefined
  for (const statement of tree.statements)
    if (ts.isVariableStatement(statement))
      for (const d of statement.declarationList.declarations)
        if (ts.isIdentifier(d.name) && d.name.text === name) expr = d.initializer
  assert.ok(expr, name)
  const code = ts.transpileModule(`const handler=${expr.getText(tree)};return handler`, {
    compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.None }
  }).outputText
  return vm.runInNewContext(`(() => { ${code} })()`, context)
}
const events: any[][] = [],
  warnings: string[] = []
const board = {
  emit: (...args: any[]) => events.push(args),
  dragging: ref<any>(),
  window: {
    document: { elementFromPoint: () => ({ closest: () => ({ dataset: { studyWeek: 'next' } }) }) }
  },
  targetDate: (key: string) => (key === 'next' ? '2027-01-11' : '2027-01-04')
}
const begin = actual('startDrag', board, 'components/StudyWeekBoard.vue'),
  move = actual('moveDrag', board, 'components/StudyWeekBoard.vue'),
  finish = actual('finishDrag', board, 'components/StudyWeekBoard.vue')
begin(
  {
    button: 0,
    clientX: 0,
    clientY: 0,
    pointerId: 1,
    currentTarget: { setPointerCapture: () => {} }
  },
  added.id
)
move({ clientX: 40, clientY: 20 })
assert.equal(events.length, 0, '拖动时只预览，不写库')
finish()
finish()
assert.deepEqual(events, [['schedule', added.id, '2027-01-11']], '松开只触发一次改排')
const record = {
  props: { document: review.newDailyStudyReview('2027-01-04') },
  subject: ref('数学'),
  topic: ref('函数与极限'),
  appendReviewTopic: review.appendReviewTopic,
  emit: (...args: any[]) => events.push(args),
  ElMessage: { warning: (s: string) => warnings.push(s) },
  Error
}
actual('recordTopic', record, 'components/StudyDailyReview.vue')()
const replacement = events.find((e) => e[0] === 'replace')![1] as core.StudyDoc
assert.equal(replacement.nodes.at(-1)!.title, '函数与极限')
assert.equal(
  replacement.nodes.find((n) => n.id === replacement.nodes.at(-1)!.parentId)!.title,
  '数学'
)
assert.equal(record.topic.value, '')
assert.equal(warnings.length, 0)
let created = 0,
  opened = 0,
  listed = 0
const openContext = {
  studyDay: core.studyDay,
  reviewLoading: ref(false),
  loading: ref(false),
  creating: ref(false),
  owner: ref(3),
  dirty: ref(false),
  disposed: false,
  fetchStudyReviews: async () => {
    listed++
    return { items: [{ id: 42 }] }
  },
  openPlan: async (id: number, _discard: boolean, fromReview: boolean) => {
    assert.equal(id, 42)
    assert.equal(fromReview, true)
    opened++
  },
  createFromDocument: async (doc: core.StudyDoc) => {
    assert.equal(doc.kind, 'review')
    created++
  },
  newDailyStudyReview: review.newDailyStudyReview,
  saveDocument: async () => false,
  loadReviews: async () => {},
  ElMessage: { warning: (s: string) => warnings.push(s) },
  Error
}
const open = actual('openDailyReview', openContext)
await open('2027-01-04')
assert.equal(opened, 1)
assert.equal(created, 0, '当天已有复盘时应该继续，不重复新建')
openContext.fetchStudyReviews = async () => {
  listed++
  return { items: [] }
}
await open('2027-01-05')
assert.equal(created, 1)
openContext.dirty.value = true
const before = listed
await open('2027-01-06')
assert.equal(listed, before, '当前文档保存失败时不能丢弃草稿切换复盘')
assert.ok(warnings.some((s) => s.includes('先保存')))
const state = {
  cloneStudyDoc: core.cloneStudyDoc,
  validateStudyDocument: core.validateStudyDocument,
  Error,
  document: ref<core.StudyDoc>(),
  currentId: ref(0),
  revision: ref(0),
  selectedId: ref(''),
  editVersion: 0,
  dirty: ref(false),
  saving: ref(false),
  saveError: ref(''),
  draftCandidate: ref(),
  history: { past: [], future: [] },
  view: ref('timeline'),
  projectsVisible: ref(true),
  nodeVisible: ref(false),
  router: { replace: async () => {} }
}
const adopt = actual('adopt', state)
adopt({ id: 1, kind: 'plan', revision: 1, document: plan })
assert.equal(state.view.value, 'week', '普通计划默认打开能直接使用的周计划')
adopt({ id: 2, kind: 'review', revision: 1, document: daily })
assert.equal(state.view.value, 'review')
assert.equal(state.selectedId.value, daily.rootId)
console.log('weekly drag, daily review recording, resume and draft protection handlers passed')
