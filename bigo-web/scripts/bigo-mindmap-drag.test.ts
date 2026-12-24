import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import vm from 'node:vm'
import ts from 'typescript'
import { computed, ref } from 'vue'
import { compileTemplate, parse } from '@vue/compiler-sfc'
import * as core from '../src/utils/bigo/study-plan'

const { descriptor } = parse(
  readFileSync(
    new URL('../src/views/bigo/user/components/StudyMindmap.vue', import.meta.url),
    'utf8'
  )
)
const tree = ts.createSourceFile(
  'map.ts',
  descriptor.scriptSetup!.content,
  ts.ScriptTarget.Latest,
  true,
  ts.ScriptKind.TS
)
function actual(name: string, context: Record<string, any>) {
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
let doc = core.newStudyDocument('复盘', 'review')
doc.startDate = doc.endDate = '2027-01-04'
const child = core.addStudyNode(doc, doc.rootId)
doc = child.document
const nested = core.addStudyNode(doc, child.id)
doc = nested.document
const other = core.addStudyNode(doc, doc.rootId)
doc = other.document
const events: any[][] = []
let captured = 0
const hostElement = {
  focus: () => {},
  setPointerCapture: () => captured++,
  hasPointerCapture: () => false,
  releasePointerCapture: () => {},
  getBoundingClientRect: () => ({ left: 0, top: 0 }),
  clientWidth: 2000,
  clientHeight: 2000
}
const context = {
  props: { document: doc, selectedId: child.id },
  emit: (...args: any[]) => events.push(args),
  host: ref(hostElement),
  layout: ref(core.layoutMindmap(doc)),
  zoom: ref(2),
  pan: { x: 0, y: 0 },
  editingId: ref(''),
  dragging: ref<any>(),
  panning: undefined as any,
  dragMode: ref('move'),
  studyBranch: core.studyBranch,
  capturePointer: () => captured++,
  focusCanvas: () => hostElement.focus(),
  window: { document: { elementFromPoint: () => null } },
  Math
}
context['computed'] = computed
context['translateMindmapBranch'] = core.translateMindmapBranch
const rendered = actual('renderedLayout', context)
const pointer = (x: number, y: number, extra = {}) => ({
  button: 0,
  isPrimary: true,
  pointerId: 1,
  clientX: x,
  clientY: y,
  altKey: false,
  preventDefault: () => {},
  currentTarget: hostElement,
  target: { closest: () => null },
  ...extra
})
const start = actual('startNode', context),
  move = actual('movePointer', context),
  finish = actual('endPointer', context),
  cancel = actual('cancelPointer', context)
start(pointer(100, 100), child.id)
move(pointer(160, 140))
assert.equal(
  context.dragging.value.dx,
  30,
  '节点应跟随鼠标实时移动，并按缩放比例换算，而不是只支持改层级'
)
assert.equal(context.dragging.value.dy, 20)
assert.equal(
  rendered.value.positions.find((p: any) => p.node.id === child.id).x -
    context.layout.value.positions.find((p) => p.node.id === child.id)!.x,
  30,
  '实际渲染使用实时位移，而不是只改变拖动状态'
)
move(pointer(300, 300, { pointerId: 2 }))
assert.equal(context.dragging.value.dx, 30, '第二个触点不能干扰正在拖动的节点')
finish(pointer(300, 300, { pointerId: 2 }))
assert.ok(context.dragging.value, '其他触点抬起不能结束当前拖动')
assert.equal(events.filter((e) => e[0] === 'patch').length, 0, '移动预览不得每帧写库')
finish()
assert.equal(events.filter((e) => e[0] === 'reparent').length, 0)
assert.equal(events.filter((e) => e[0] === 'patch').length, 1)
const patch = events.find((e) => e[0] === 'patch')!
assert.deepEqual(patch.slice(0, 2), ['patch', child.id])
assert.equal(patch[2].offsetX, 30)
assert.equal(patch[2].offsetY, 20)
assert.equal(
  events.filter((e) => e[0] === 'save').length,
  1,
  '松开触发一次保存，而不是每帧发送请求'
)
finish()
assert.equal(events.filter((e) => e[0] === 'patch').length, 1)

const moved = core.patchStudyNode(doc, child.id, { offsetX: 30, offsetY: 20 })
const before = core.layoutMindmap(doc),
  after = core.layoutMindmap(moved)
const relative = (layout: ReturnType<typeof core.layoutMindmap>, id: string) => {
  const node = layout.positions.find((p) => p.node.id === id)!,
    root = layout.positions.find((p) => p.node.id === doc.rootId)!
  return { x: node.x - root.x, y: node.y - root.y }
}
for (const id of [child.id, nested.id]) {
  assert.equal(relative(after, id).x - relative(before, id).x, 30)
  assert.equal(relative(after, id).y - relative(before, id).y, 20)
}
assert.deepEqual(relative(after, other.id), relative(before, other.id), '其他分支不能被拖动改写')
assert.equal(doc.nodes.find((n) => n.id === child.id)?.offsetX, undefined)
assert.equal(core.validateStudyDocument(moved), '')
const svg = core.renderMindmapSVG(moved)
assert.ok(svg.includes('<path'))
assert.deepEqual(
  JSON.parse(JSON.stringify(moved)).nodes.find((n: any) => n.id === child.id).offsetX,
  30
)

const preview = core.translateMindmapBranch(before, core.studyBranch(doc, child.id), 15, -10)
assert.equal(
  preview.positions.find((p) => p.node.id === nested.id)!.x -
    before.positions.find((p) => p.node.id === nested.id)!.x,
  15
)
assert.notDeepEqual(preview.edges, before.edges, '连线需要跟随预览移动')
assert.equal(
  before.positions.find((p) => p.node.id === child.id)!.x,
  core.layoutMindmap(doc).positions.find((p) => p.node.id === child.id)!.x
)
for (const value of [NaN, Infinity, 20001, -20001, 1.5])
  assert.ok(core.validateStudyDocument(core.patchStudyNode(doc, child.id, { offsetX: value })))
const saved = core.patchStudyNode(moved, nested.id, { offsetX: 10, offsetY: -5 })
assert.ok(core.resetMindmapOffsets(saved).nodes.every((n) => !n.offsetX && !n.offsetY))
assert.equal(
  core.reparentStudyNode(saved, child.id, other.id).nodes.find((n) => n.id === child.id)?.offsetX ||
    0,
  0
)

start(pointer(10, 20), doc.rootId)
move(pointer(35, 60))
assert.equal(context.pan.x, 25, '中心主题应可拖动整张导图')
assert.equal(context.pan.y, 40)
finish()
const eventCount = events.length
context['capturePointer'] = actual('capturePointer', context)
start(pointer(100, 100), child.id)
move(pointer(180, 190))
cancel()
finish()
assert.equal(events.length, eventCount + 1, '取消拖动只留下选中事件，不保存位置')
context.pan.x = context.pan.y = 0
context.dragMode.value = 'reparent'
const target = context.layout.value.positions.find((p) => p.node.id === other.id)!
start(pointer(10, 10), child.id)
move(pointer((target.x + 30) * 2, (target.y + 30) * 2))
assert.equal(context.dragging.value.over, other.id)
finish()
assert.deepEqual(events.filter((e) => e[0] === 'reparent').at(-1), ['reparent', child.id, other.id])
assert.ok(captured > 0)
assert.deepEqual(
  compileTemplate({ source: descriptor.template!.content, filename: 'StudyMindmap.vue', id: 'map' })
    .errors,
  []
)
console.log(
  'mindmap live drag, zoom, subtree, root pan, reparent, cancel and saved layout tests passed'
)
