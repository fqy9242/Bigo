import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import vm from 'node:vm'
import ts from 'typescript'
import { ref } from 'vue'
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
const doc = core.newStudyDocument('我的备考规划', 'plan')
const events: any[][] = []
let captures = 0,
  prevents = 0,
  focuses = 0,
  selections = 0
const textarea = { focus: () => focuses++, select: () => selections++ }
const host = {
  focus: () => {},
  setPointerCapture: () => captures++,
  hasPointerCapture: () => false,
  releasePointerCapture: () => {},
  getBoundingClientRect: () => ({ left: 0, top: 0 })
}
const env: Record<string, any> = {
  props: { document: doc, selectedId: doc.rootId },
  emit: (...args: any[]) => {
    events.push(args)
    if (args[0] === 'patch')
      env.props.document = core.patchStudyNode(env.props.document, args[1], args[2])
  },
  host: ref(host),
  editingId: ref(''),
  editText: ref(''),
  editInput: ref<any>(),
  editInputs: ref<any>(),
  pendingTopic: ref<any>(),
  activeId: {
    get value() {
      return env.props.selectedId
    }
  },
  canvasDocument: {
    get value() {
      return env.props.document
    }
  },
  dragging: ref<any>(),
  panning: undefined,
  pan: { x: 0, y: 0 },
  zoom: ref(1),
  dragMode: ref('move'),
  studyBranch: core.studyBranch,
  layout: ref(core.layoutMindmap(doc)),
  Math,
  nextTick: async () => {
    if (env.editingId.value) env.setEditInput(textarea, env.editingId.value)
  }
}
for (const name of [
  'capturePointer',
  'cancelPointer',
  'focusCanvas',
  'startNode',
  'movePointer',
  'endPointer'
])
  env[name] = actual(name, env)
const pointer = (x: number, y: number) => ({
  button: 0,
  isPrimary: true,
  pointerId: 1,
  clientX: x,
  clientY: y,
  altKey: false,
  preventDefault: () => prevents++,
  target: { closest: () => null },
  currentTarget: host
})
env.startNode(pointer(100, 100), doc.rootId)
assert.equal(captures, 0, '普通点击不能立即捕获到画布，否则节点收不到原生双击')
assert.equal(prevents, 0, '普通点击应保留原生鼠标事件')
env.movePointer(pointer(102, 101))
assert.equal(env.pan.x, 0, '双击的轻微抖动不能变成画布拖动')
assert.equal(captures, 0)
env.endPointer(pointer(102, 101))
env.startNode(pointer(101, 100), doc.rootId)
env.endPointer(pointer(101, 100))
for (const name of ['setEditInput', 'cancelRename', 'finishRename', 'startRename', 'renameKeyDown'])
  env[name] = actual(name, env)
await env.startRename(doc.rootId)
assert.equal(env.editingId.value, doc.rootId)
assert.equal(env.editText.value, '我的备考规划')
assert.equal(focuses, 1)
assert.equal(selections, 1)
assert.equal(env.editInput.value?.focus, textarea.focus)
env.editText.value = '我的2027考研计划'
const key = (name: string, extra = {}) => ({
  key: name,
  isComposing: false,
  keyCode: 0,
  shiftKey: false,
  ctrlKey: false,
  metaKey: false,
  altKey: false,
  preventDefault: () => {},
  stopPropagation: () => {},
  ...extra
})
env.renameKeyDown(key('Enter', { isComposing: true, keyCode: 229 }))
assert.equal(env.editingId.value, doc.rootId, '中文选字时Enter不能提前结束编辑')
assert.equal(events.filter((e) => e[0] === 'patch').length, 0)
env.renameKeyDown(key('Enter', { shiftKey: true }))
assert.equal(env.editingId.value, doc.rootId, 'Shift+Enter应保留多行编辑')
env.renameKeyDown(key('Enter'))
assert.equal(env.editingId.value, '')
assert.equal(env.props.document.title, '我的2027考研计划')
assert.equal(events.filter((e) => e[0] === 'patch').length, 1)
assert.equal(events.filter((e) => e[0] === 'save').length, 1)
env.finishRename()
assert.equal(events.filter((e) => e[0] === 'patch').length, 1, '失焦不能重复提交')
await env.startRename(doc.rootId)
env.editText.value = '不应保存'
env.renameKeyDown(key('Escape'))
env.finishRename()
assert.equal(env.props.document.title, '我的2027考研计划')
await env.startRename(doc.rootId)
env.editText.value = '尚未提交的标题'
await env.startRename(doc.rootId)
assert.equal(env.editText.value, '尚未提交的标题', '重复进入编辑不能抹掉当前文字')
env.cancelRename()
const child = core.addStudyNode(env.props.document, doc.rootId)
env.props.document = child.document
env.startNode(pointer(100, 100), child.id)
assert.equal(captures, 0)
env.movePointer(pointer(130, 120))
assert.equal(captures, 1, '超过移动阈值后才开始捕获，拖动功能仍正常')
env.movePointer(pointer(140, 120))
assert.equal(captures, 1, '同一次拖动只需捕获一次')
env.endPointer(pointer(140, 120))
assert.equal(events.filter((e) => e[0] === 'patch').at(-1)?.[2].offsetX, 40)
assert.match(descriptor.template!.content, /@dblclick\.stop="startRename/)
assert.match(descriptor.template!.content, /@keydown\.stop="editorKeyDown/)
assert.deepEqual(
  compileTemplate({ source: descriptor.template!.content, filename: 'StudyMindmap.vue', id: 'map' })
    .errors,
  []
)
console.log(
  'mindmap native double-click, focus, rename, Chinese IME, cancel and drag coexistence tests passed'
)
