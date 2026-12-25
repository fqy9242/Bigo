import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import vm from 'node:vm'
import ts from 'typescript'
import { computed, reactive, ref } from 'vue'
import { compileTemplate, parse } from '@vue/compiler-sfc'
import * as core from '../src/utils/bigo/study-plan'
import * as topics from '../src/utils/bigo/mindmap-interactions'

const { descriptor } = parse(
  readFileSync(
    new URL('../src/views/bigo/user/components/StudyMindmap.vue', import.meta.url),
    'utf8'
  )
)
assert.match(
  descriptor.template!.content,
  /@paste="pasteImages"/,
  '导图画布应接收截图粘贴，而不只是笔记编辑器支持'
)
const images = await import('../src/utils/bigo/mindmap-images')
const file = new File(['test'], 'clipboard.png', { type: 'image/png' })
assert.deepEqual(
  images.clipboardMindImages({
    items: [{ kind: 'file', type: 'image/png', getAsFile: () => file }],
    files: [file]
  } as any),
  [file],
  '剪贴板items/files不能重复上传'
)
assert.equal(images.mindImageFileError(file), '')
assert.ok(images.mindImageFileError(new File(['<svg/>'], 'x.svg', { type: 'image/svg+xml' })))
assert.ok(
  images.mindImageFileError(
    new File([new Uint8Array(10 * 1024 * 1024 + 1)], 'big.png', { type: 'image/png' })
  )
)
const size = images.mindImageSize(1600, 900)
assert.ok(size.width <= 240 && size.height <= 180)
assert.throws(() => images.mindImageSize(0, 0))
let doc = core.newStudyDocument('图片笔记', 'mindmap')
const image = { url: 'https://images.example.test/bigo/questions/3-image.png', ...size }
assert.equal(core.safeMindImage(image), true)
for (const url of [
  'javascript:alert(1)',
  'data:image/svg+xml,<svg/>',
  'https://u:p@example.com/x.png',
  '//example.com/x.png'
])
  assert.equal(core.safeMindImage({ ...image, url }), false)
doc = core.patchStudyNode(doc, doc.rootId, { image })
assert.equal(core.validateStudyDocument(doc), '')
const draft = topics.draftMindTopic(doc, doc.rootId, false)
doc = topics.insertMindTopic(doc, draft, '新主题', image)
assert.equal(doc.nodes[1].image?.url, image.url)
assert.equal(topics.emptyMindTopicIds(doc).size, 0, '有图片的主题不能被空白整理删掉')
const graph = core.layoutMindmap(doc)
const root = graph.positions.find((p) => p.node.id === doc.rootId)!,
  child = graph.positions.find((p) => p.node.id === draft.id)!
assert.ok(root.width >= image.width + 24)
assert.ok(root.height >= image.height + 40)
assert.ok(child.x >= root.x + root.width + 40, '图片撑宽节点后，子节点不能重叠')
const svg = core.renderMindmapSVG(doc, { [image.url]: 'data:image/png;base64,dGVzdA==' })
assert.match(svg, /<image/)
assert.match(svg, /data:image\/png;base64/)
assert.match(core.exportStudyMarkdown(doc), /!\[.*\]\(https:/)
assert.deepEqual(
  compileTemplate({ source: descriptor.template!.content, filename: 'StudyMindmap.vue', id: 'map' })
    .errors,
  []
)
function actual(name: string, env: Record<string, any>) {
  const tree = ts.createSourceFile(
    'map.ts',
    descriptor.scriptSetup!.content,
    ts.ScriptTarget.Latest,
    true,
    ts.ScriptKind.TS
  )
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
const props = reactive({
  document: core.newStudyDocument('图片复盘', 'mindmap'),
  selectedId: '',
  documentKey: 'user3:plan1',
  uploadImage: async (_file: File) => 'https://cdn.example.test/bigo/questions/3-first.png'
})
props.selectedId = props.document.rootId
props.document.nodes[0].notes = '这段笔记要保留'
const events: any[][] = [],
  warnings: string[] = []
const env: Record<string, any> = {
  props,
  disposed: false,
  imageUploading: ref(false),
  imageUploadText: ref(''),
  pendingTopic: ref(),
  editingId: ref(''),
  editText: ref(''),
  activeId: computed(() => env.pendingTopic.value?.id || props.selectedId),
  mindImageFileError: images.mindImageFileError,
  readMindImageSize: async () => size,
  safeMindImage: core.safeMindImage,
  mindImageTitle: images.mindImageTitle,
  draftMindTopic: topics.draftMindTopic,
  cancelRename: () => {
    env.editingId.value = ''
    env.pendingTopic.value = undefined
  },
  finishRename: () => {},
  nextTick: async () => {},
  ElMessage: { warning: (message: string) => warnings.push(message) },
  Error,
  emit: (...args: any[]) => {
    events.push(args)
    if (args[0] === 'patch') props.document = core.patchStudyNode(props.document, args[1], args[2])
    if (args[0] === 'create-topic') {
      props.document = topics.insertMindTopic(props.document, args[1], args[1].title, args[1].image)
      if (args[1].select !== false) props.selectedId = args[1].id
    }
  }
}
const insert = actual('insertImages', env)
await insert([file])
const firstURL = props.document.nodes[0].image!.url
assert.equal(props.document.nodes.length, 1)
assert.equal(props.document.nodes[0].notes, '这段笔记要保留')
assert.equal(events.filter((e) => e[0] === 'save').length, 1)
props.uploadImage = async () => 'https://cdn.example.test/bigo/questions/3-second.png'
await insert([file])
assert.equal(props.document.nodes[0].image!.url, firstURL, '重复粘贴不能覆盖已有图片')
assert.equal(props.document.nodes.length, 2)
assert.equal(
  props.document.nodes[1].image!.url,
  'https://cdn.example.test/bigo/questions/3-second.png'
)
assert.equal(env.imageUploading.value, false)
let resolveUpload: (value: string) => void = () => {}
props.uploadImage = () =>
  new Promise((resolve) => {
    resolveUpload = resolve
  })
const pending = insert([file])
await Promise.resolve()
await Promise.resolve()
props.documentKey = 'user4:plan2'
props.document = core.newStudyDocument('另一个文档', 'mindmap')
props.selectedId = props.document.rootId
resolveUpload('https://cdn.example.test/bigo/questions/3-stale.png')
await pending
assert.equal(props.document.nodes.length, 1)
assert.equal(props.document.nodes[0].image, undefined, '旧文档上传结果不能写入新文档')
props.uploadImage = async () => {
  throw new Error('上传失败')
}
await insert([file])
assert.equal(props.document.nodes[0].image, undefined)
assert.ok(warnings.includes('上传失败'))
props.uploadImage = async () => 'https://cdn.example.test/bigo/questions/4-draft.png'
env.pendingTopic.value = topics.draftMindTopic(props.document, props.document.rootId, false)
env.editingId.value = env.pendingTopic.value.id
await insert([file])
assert.equal(props.document.nodes.length, 2, '未命名临时主题粘贴真实图片后可以确认成图片主题')
assert.ok(props.document.nodes[1].image)
assert.equal(topics.emptyMindTopicIds(props.document).size, 0)
let pasted = 0,
  prevented = 0
env.clipboardMindImages = images.clipboardMindImages
env.insertImages = async (files: File[]) => {
  pasted += files.length
}
const paste = actual('pasteImages', env)
paste({
  clipboardData: { items: [], files: [] },
  preventDefault: () => prevented++,
  stopPropagation: () => {}
})
assert.equal(prevented, 0, '普通文字粘贴不应被截断')
paste({
  clipboardData: { items: [], files: [file] },
  preventDefault: () => prevented++,
  stopPropagation: () => {}
})
assert.equal(prevented, 1)
assert.equal(pasted, 1)
const originalReader = globalThis.FileReader
globalThis.FileReader = class {
  result = ''
  onload: (() => void) | null = null
  onerror: (() => void) | null = null
  readAsDataURL() {
    this.result = 'data:image/png;base64,dGVzdA=='
    this.onload?.()
  }
} as any
try {
  let loads = 0
  const packed = await images.exportMindmapImageSVG(doc, async () => {
    loads++
    return new Blob(['test'], { type: 'image/png' })
  })
  assert.equal(loads, 1, '同一图片重复引用只下载一次')
  assert.match(packed, /data:image\/png;base64/)
  await assert.rejects(() =>
    images.exportMindmapImageSVG(doc, async () => new Blob(['<svg/>'], { type: 'image/svg+xml' }))
  )
} finally {
  globalThis.FileReader = originalReader
}
console.log(
  'mindmap paste upload, non-overwrite, failure retention, scope isolation and temporary-image-node tests passed'
)
console.log(
  'mindmap image clipboard, validation, persistence fields, layout, cleanup protection and export tests passed'
)
