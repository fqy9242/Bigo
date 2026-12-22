import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { parse } from '@vue/compiler-sfc'
import ts from 'typescript'
import { ref } from 'vue'

const { descriptor } = parse(
  readFileSync(new URL('../src/views/bigo/user/practice.vue', import.meta.url), 'utf8')
)
assert.match(
  descriptor.template!.content,
  /<PracticeBlankAnswerEditor/,
  '填空作答应使用多空、公式与手写编辑器，不再仅提供一个普通输入框'
)
const {
  inferBlankCount,
  readBlankAnswer,
  writeBlankDraft,
  blankAnswerSubmission,
  blankFormulaPreview,
  safeBlankImage
} = await import('../src/utils/bigo/blank-answer')
const { renderQuestionMarkdown } = await import('../src/utils/bigo/markdown')
const title = String.raw`设 $y=\ln(1+ax)$，则 $y'=(\quad)$，$y''=$ _____`
assert.equal(inferBlankCount(title), 2)
assert.equal(inferBlankCount(String.raw`设 $x_{0}$，函数 $f(x)$ 的值为 ____`), 1)
assert.equal(inferBlankCount('代码 `f()` 的返回值为____'), 1)
assert.equal(inferBlankCount('```c\nf();\n```\n求____'), 1)
assert.equal(inferBlankCount(String.raw`$\underline{\quad}$ 与 $\underline{___}$`), 2)
assert.equal(inferBlankCount('____ '.repeat(100)), 20)
const draft = readBlankAnswer('', title)
assert.equal(draft.answers.length, 2)
assert.equal(draft.math, true)
draft.answers = [String.raw`\frac{a}{1+ax}`, String.raw`-\frac{a^2}{(1+ax)^2}`]
const stored = writeBlankDraft(draft)
assert.deepEqual(readBlankAnswer(stored, title), draft)
const ready = blankAnswerSubmission(stored, title)
assert.equal(ready.needsAI, true)
assert.deepEqual(ready.missing, [])
assert.match(ready.userAnswer, /^### 第 1 空\n\$/)
assert.match(ready.userAnswer, /### 第 2 空/)
assert.doesNotMatch(ready.userAnswer, /bigo-blank-v1/, '内部草稿格式不能写进作答记录')
assert.deepEqual(
  readBlankAnswer(ready.userAnswer, title).answers,
  draft.answers,
  '刷新后可从历史 Markdown 恢复每空答案'
)
assert.deepEqual(readBlankAnswer('a/(1+ax)；-a^2/(1+ax)^2', title).answers, [
  'a/(1+ax)',
  '-a^2/(1+ax)^2'
])
assert.deepEqual(
  readBlankAnswer('(0,1)', '区间为____').answers,
  ['(0,1)'],
  '坐标和区间里的逗号不能当分空符号'
)
assert.equal(blankAnswerSubmission('', title).userAnswer, '')
assert.deepEqual(blankAnswerSubmission('', title).missing, [1, 2])
const imageDraft = readBlankAnswer('', title)
imageDraft.images = ['https://example.com/answer.png']
const image = blankAnswerSubmission(writeBlankDraft(imageDraft), title)
assert.deepEqual(image.missing, [], '只上传手写图片也可以判分')
assert.match(image.userAnswer, /!\[手写作答\]/)
assert.deepEqual(readBlankAnswer(image.userAnswer, title).images, imageDraft.images)
assert.equal(safeBlankImage('javascript:alert(1)'), '')
assert.equal(safeBlankImage('data:image/svg+xml,<svg onload=alert(1)>'), '')
assert.equal(safeBlankImage('https://example.com/a.png'), 'https://example.com/a.png')
const plain = blankAnswerSubmission('FIFO', '队列策略为____')
assert.equal(plain.needsAI, false)
assert.equal(plain.userAnswer, 'FIFO')
const textMathDraft = readBlankAnswer(stored, title)
textMathDraft.math = false
assert.equal(
  blankAnswerSubmission(writeBlankDraft(textMathDraft), title).needsAI,
  true,
  '切到文本输入也不能把数学题降成字符串判错'
)
assert.equal(blankFormulaPreview(String.raw`\(\frac{a}{b}\)`), String.raw`$\frac{a}{b}$`)
const formula = renderQuestionMarkdown(blankFormulaPreview(String.raw`\frac{x^2}{\sqrt{1+x}}`))
assert.match(formula, /class="katex/)
assert.doesNotMatch(formula, /<path d="[^"]*<br>/)

const source = ts.createSourceFile(
  'practice.ts',
  descriptor.scriptSetup!.content,
  ts.ScriptTarget.Latest,
  true,
  ts.ScriptKind.TS
)
function actual(name: string, env: Record<string, any>, tree = source) {
  let expression: ts.Expression | undefined
  for (const statement of tree.statements)
    if (ts.isVariableStatement(statement))
      for (const d of statement.declarationList.declarations) {
        if (ts.isIdentifier(d.name) && d.name.text === name) expression = d.initializer
      }
  assert.ok(expression)
  const code = ts.transpileModule(`const handler=${expression.getText(tree)}`, {
    compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS }
  }).outputText
  return new Function(...Object.keys(env), `${code};return handler`)(...Object.values(env))
}
const posts: any[] = []
const warnings: string[] = []
const env = {
  currentQuestionType: ref('blank'),
  currentQuestion: ref({ id: 1, title }),
  isBlankQuestion: (type: string) => type === 'blank',
  questionAnswered: ref(false),
  answering: ref(false),
  memorizeMode: ref(false),
  blankAnswer: ref(stored),
  manualOpenChoice: ref<boolean>(),
  blankAnswerSubmission,
  submitAnswer: async (payload: any) => {
    posts.push(payload)
  },
  ElMessage: { warning: (s: string) => warnings.push(s) }
}
await actual('submitBlankAnswer', env)()
assert.equal(posts[0].gradingMethod, 'ai')
assert.equal(posts[0].userAnswer, ready.userAnswer)
env.blankAnswer.value = ''
await actual('submitBlankAnswer', env)()
assert.equal(posts.length, 1)
assert.ok(warnings.length)
await actual('submitBlankManualAnswer', env)(false)
assert.equal(posts[1].gradingMethod, 'manual')
assert.equal(posts[1].manualCorrect, false)
assert.equal(posts[1].userAnswer, '')
assert.equal(env.manualOpenChoice.value, undefined)
const editor = readFileSync(
  new URL('../src/components/business/practice-blank-answer-editor/index.vue', import.meta.url),
  'utf8'
)
assert.match(editor, /v-for="\(answer, index\) in draft.answers"/)
assert.match(editor, /preview-teleported/)
assert.match(editor, /fractionVisible = ref\(false\)/, '分式弹窗不能进入页面就自动打开')
assert.match(editor, /:disabled="disabled \|\| uploading"/)
const editorDescriptor = parse(editor).descriptor
const editorSource = ts.createSourceFile(
  'blank-editor.ts',
  editorDescriptor.scriptSetup!.content,
  ts.ScriptTarget.Latest,
  true,
  ts.ScriptKind.TS
)
const editorDraft = ref(readBlankAnswer('', title))
const emitted: any[] = []
const errors: string[] = []
const editorEnv: Record<string, any> = {
  draft: editorDraft,
  props: {
    disabled: false,
    readonly: false,
    uploadImage: async () => 'https://example.com/handwritten.png'
  },
  inputs: [{ selectionStart: 0, selectionEnd: 0, focus() {}, setSelectionRange() {} }],
  publish: () => undefined,
  nextTick: async () => undefined,
  uploading: ref(false),
  fractionIndex: ref(0),
  numerator: ref('a'),
  denominator: ref('1+ax'),
  fractionVisible: ref(true),
  disposed: false,
  safeBlankImage,
  emit: (...args: any[]) => emitted.push(args),
  ElMessage: {
    warning: (text: string) => errors.push(text),
    error: (text: string) => errors.push(text)
  }
}
editorEnv.insertText = actual('insertText', editorEnv, editorSource)
actual('insertFraction', editorEnv, editorSource)()
await Promise.resolve()
assert.equal(
  editorDraft.value.answers[0],
  String.raw`\frac{a}{1+ax}`,
  '分式按钮必须实际写入分子和分母'
)
assert.equal(editorEnv.fractionVisible.value, false)
actual('insertFraction', editorEnv, editorSource)()
assert.equal(
  editorDraft.value.answers[0],
  String.raw`\frac{a}{1+ax}`,
  '重复回车或点击不能重复插入已经关闭的分式弹窗'
)
editorEnv.inputs[0].selectionEnd = editorDraft.value.answers[0].length
actual('insertSymbol', editorEnv, editorSource)(0, 'sqrt')
await Promise.resolve()
assert.equal(editorDraft.value.answers[0], String.raw`\sqrt{\frac{a}{1+ax}}`)
editorEnv.uploading.value = true
actual('requestSubmit', editorEnv, editorSource)()
assert.equal(emitted.length, 0, '图片上传完成前不能先提交空图')
editorEnv.uploading.value = false
actual('requestSubmit', editorEnv, editorSource)()
assert.deepEqual(emitted[0], ['submit'])
const rawBefore = [...editorDraft.value.answers]
await actual(
  'uploadFiles',
  editorEnv,
  editorSource
)({ target: { files: [{ size: 100 }], value: 'selected' } })
assert.deepEqual(editorDraft.value.answers, rawBefore)
assert.deepEqual(editorDraft.value.images, ['https://example.com/handwritten.png'])
assert.equal(editorEnv.uploading.value, false)
editorEnv.props.uploadImage = async () => {
  throw new Error('test upload failure')
}
await actual(
  'uploadFiles',
  editorEnv,
  editorSource
)({ target: { files: [{ size: 100 }], value: 'selected' } })
assert.deepEqual(editorDraft.value.answers, rawBefore, '上传失败必须保留已填公式')
assert.equal(editorDraft.value.images.length, 1, '上传失败必须保留之前成功的图片')
assert.equal(editorEnv.uploading.value, false)
assert.ok(errors.includes('test upload failure'))
console.log('bigo blank answer tests passed')
