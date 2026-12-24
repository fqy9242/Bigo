import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import vm from 'node:vm'
import ts from 'typescript'
import { computed, reactive, ref } from 'vue'
import { compileTemplate, parse } from '@vue/compiler-sfc'
import * as core from '../src/utils/bigo/study-plan'
import { newDailyStudyReview } from '../src/utils/bigo/study-review'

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
function actual(name: string, env: Record<string, any>) {
  let expr: ts.Expression | undefined
  for (const s of tree.statements)
    if (ts.isVariableStatement(s))
      for (const d of s.declarationList.declarations)
        if (ts.isIdentifier(d.name) && d.name.text === name) expr = d.initializer
  assert.ok(expr, name)
  const code = ts.transpileModule(`const handler=${expr.getText(tree)};return handler`, {
    compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.None }
  }).outputText
  return vm.runInNewContext(`(() => { ${code} })()`, env)
}
const keyboard = (key: string, extra = {}) => ({
  key,
  repeat: false,
  isComposing: false,
  ctrlKey: false,
  metaKey: false,
  altKey: false,
  shiftKey: false,
  target: { matches: () => false },
  preventDefault: () => {},
  stopPropagation: () => {},
  ...extra
})
let original = newDailyStudyReview('2027-01-04')
assert.equal(original.nodes.length, 1)
const initial = {
  props: { document: original, selectedId: original.rootId },
  beginTopic: () => {},
  emit: (event: string, sibling: boolean) => {
    if (event === 'add') original = core.addStudyNode(original, original.rootId, sibling).document
  }
}
actual('keyDown', initial)(keyboard('Tab'))
assert.equal(
  original.nodes.length,
  1,
  '新增主题必须先输入再确认，不能立即把“新主题”占位节点写进真实文档'
)

const ux = await import('../src/utils/bigo/mindmap-interactions')
const root = core.newStudyDocument('2027考研', 'mindmap')
const draft = ux.draftMindTopic(root, root.rootId, false)
const preview = ux.previewMindTopic(root, draft, '')
assert.equal(root.nodes.length, 1)
assert.equal(preview.nodes.length, 2)
assert.throws(() => ux.insertMindTopic(root, draft, '  '))
let named = ux.insertMindTopic(root, draft, '数学')
assert.equal(named.nodes[1].title, '数学')
assert.equal(named.nodes[1].side, 'right')
const sibling = ux.draftMindTopic(named, draft.id, true)
named = ux.insertMindTopic(named, sibling, '英语')
assert.equal(named.nodes[2].parentId, root.rootId)
assert.equal(named.nodes[2].side, named.nodes[1].side)
const bad = core.makeStudyNode('新主题', root.rootId)
const nested = core.makeStudyNode('新主题', bad.id)
const protectedNode = core.makeStudyNode('新主题', root.rootId)
protectedNode.notes = '这里有真实笔记，不能删除'
const fixture = core.cloneStudyDoc(named)
fixture.nodes.push(bad, nested, protectedNode)
assert.deepEqual([...ux.emptyMindTopicIds(fixture)].sort(), [bad.id, nested.id].sort())
const cleaned = ux.cleanEmptyMindTopics(fixture)
assert.ok(cleaned.nodes.some((n) => n.id === protectedNode.id))
assert.ok(cleaned.nodes.some((n) => n.id === root.rootId))
assert.equal(fixture.nodes.length, 6)
assert.equal(core.validateStudyDocument(cleaned), '')
const legacy = core.newStudyDocument('旧导图', 'mindmap')
legacy.nodes.push(
  core.makeStudyNode('新主题', legacy.rootId),
  core.makeStudyNode('真实内容', legacy.rootId)
)
const legacyDirection = core
  .layoutMindmap(legacy)
  .positions.find((p) => p.node.title === '真实内容')!.side
assert.equal(
  core
    .layoutMindmap(ux.cleanEmptyMindTopics(legacy))
    .positions.find((p) => p.node.title === '真实内容')!.side,
  legacyDirection,
  '整理空白不能把有效分支翻到另一侧'
)
assert.equal(
  core.mindTitleLines('2026-12-24 学习复盘', 14).length,
  1,
  '日期和中文标题不能按固定字符数硬拆成两行'
)
const compact = core.layoutMindmap(named)
assert.ok(compact.positions.find((p) => p.node.id === draft.id)!.width < 150)
assert.equal(ux.mindNeighbor(compact, root.rootId, 'ArrowRight'), draft.id)
const events: any[][] = [],
  errors: string[] = []
let focused = 0
const input = { focus: () => focused++, select: () => {} }
const props = reactive({ document: core.newStudyDocument('中心主题', 'mindmap'), selectedId: '' })
props.selectedId = props.document.rootId
const env: Record<string, any> = {
  props,
  computed,
  pendingTopic: ref(),
  editingId: ref(''),
  editText: ref(''),
  editInput: ref(input),
  contextMenu: ref(),
  dragging: ref(),
  panning: undefined,
  pan: reactive({ x: 0, y: 0 }),
  zoom: ref(1),
  dragMode: ref('move'),
  draftMindTopic: ux.draftMindTopic,
  previewMindTopic: ux.previewMindTopic,
  mindNeighbor: ux.mindNeighbor,
  layoutMindmap: core.layoutMindmap,
  host: ref({
    focus: () => {},
    hasPointerCapture: () => false,
    releasePointerCapture: () => {},
    clientWidth: 1000,
    clientHeight: 600
  }),
  window: { innerWidth: 1000, innerHeight: 700 },
  ElMessage: { warning: (message: string) => errors.push(message) },
  nextTick: async () => {
    await Promise.resolve()
    env.setEditInput(input, env.activeId.value)
  },
  emit: (...args: any[]) => {
    events.push(args)
    if (args[0] === 'select') props.selectedId = args[1]
    if (args[0] === 'create-topic') {
      props.document = ux.insertMindTopic(props.document, args[1], args[1].title)
      props.selectedId = args[1].id
    }
    if (args[0] === 'patch') props.document = core.patchStudyNode(props.document, args[1], args[2])
  }
}
for (const name of [
  'activeId',
  'canvasDocument',
  'layout',
  'setEditInput',
  'cancelPointer',
  'cancelRename',
  'finishRename',
  'finishOnBlur',
  'startRename',
  'focusCanvas',
  'beginTopic',
  'renameKeyDown',
  'beginTyping',
  'editorKeyDown',
  'keyDown',
  'openContext',
  'menuCommand',
  'toggleFold'
])
  env[name] = actual(name, env)
await env.beginTopic(false)
assert.ok(env.pendingTopic.value)
assert.equal(env.editingId.value, env.pendingTopic.value.id, '新增后应立即编辑')
assert.equal(props.document.nodes.length, 1, '还没输入不能进入真实文档')
assert.equal(env.canvasDocument.value.nodes.length, 2, '只在画布里预览一个临时节点')
const pendingId = env.pendingTopic.value.id
env.finishOnBlur(props.document.rootId)
assert.equal(env.pendingTopic.value.id, pendingId, '旧输入框卸载失焦不能取消新主题')
env.renameKeyDown(keyboard('Tab', { repeat: true }))
assert.equal(env.pendingTopic.value.id, pendingId, '长按快捷键不能创建一堆占位主题')
env.renameKeyDown(keyboard('Escape'))
assert.equal(props.document.nodes.length, 1)
assert.equal(env.pendingTopic.value, undefined)
await env.beginTopic(false)
env.editText.value = '数学'
env.renameKeyDown(keyboard('Enter'))
const mathId = props.selectedId
assert.equal(props.document.nodes.length, 2)
assert.equal(props.document.nodes[1].title, '数学')
env.keyDown(keyboard('Enter', { repeat: true }))
assert.equal(env.pendingTopic.value, undefined)
env.keyDown(keyboard('Tab', { ctrlKey: true }))
assert.equal(env.pendingTopic.value, undefined, 'Ctrl+Tab不能意外新增主题')
await env.beginTopic(false)
assert.equal(env.pendingTopic.value.parentId, mathId)
env.editText.value = '函数与极限'
env.renameKeyDown(keyboard('Enter'))
const limitId = props.selectedId
assert.equal(props.document.nodes.length, 3)
assert.equal(props.document.nodes[2].parentId, mathId)
env.beginTyping({ type: 'compositionstart' }, limitId)
env.editText.value = '极限的定义'
env.renameKeyDown(keyboard('Enter', { isComposing: true, keyCode: 229 }))
assert.equal(props.document.nodes[2].title, '函数与极限', '选字时不提前提交')
env.renameKeyDown(keyboard('Enter'))
assert.equal(props.document.nodes[2].title, '极限的定义')
assert.equal(props.document.nodes.length, 3, '编辑文字不产生新节点')
await env.beginTopic(true)
env.finishOnBlur(env.pendingTopic.value.id)
assert.equal(props.document.nodes.length, 3, '空白失焦不留占位')
props.selectedId = props.document.rootId
env.keyDown(keyboard('ArrowRight'))
assert.equal(props.selectedId, mathId)
assert.equal(props.document.nodes.length, 3)
env.openContext({ clientX: 999, clientY: 699 }, mathId)
assert.ok(env.contextMenu.value.x <= 804)
await env.menuCommand('child')
assert.ok(env.pendingTopic.value)
env.cancelRename()
assert.equal(props.document.nodes.length, 3)
env.toggleFold(mathId)
assert.equal(props.selectedId, mathId)
assert.equal(props.document.nodes.find((n) => n.id === mathId)!.collapsed, true)
assert.equal(errors.length, 0)
assert.ok(focused > 0)
env.centerRoot = actual('centerRoot', env)
env.zoom.value = 0.2
await env.centerRoot()
assert.equal(env.zoom.value, 1, '默认回到可读的100%，不自动缩成小字')
const central = env.layout.value.positions.find((p: any) => p.node.id === props.document.rootId)!
assert.equal(central.x + central.width / 2 + env.pan.x, 500)
assert.deepEqual(
  compileTemplate({ source: descriptor.template!.content, filename: 'StudyMindmap.vue', id: 'map' })
    .errors,
  []
)
console.log(
  'mindmap draft editor, IME input, repeat guards, node navigation, context menu and blur ownership tests passed'
)
console.log(
  'mindmap confirmed creation, single-root start, safe cleanup and compact layout tests passed'
)
