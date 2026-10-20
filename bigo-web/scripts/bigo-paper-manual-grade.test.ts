import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { parse } from '@vue/compiler-sfc'
import ts from 'typescript'
import { manualPaperProgress, buildManualPaperPayload } from '../src/utils/bigo/paper-manual-grade'

const form = {
  paperId: 42,
  baseGradeId: 0,
  totalScore: 100,
  hasConfiguredScores: false,
  questions: [
    { id: 11, index: 1, maxScore: 50, correct: null },
    { id: 12, index: 2, maxScore: 50, correct: null }
  ]
} as Api.Bigo.ManualPaperGradeForm
assert.deepEqual(manualPaperProgress(form.questions, {}), {
  correct: 0,
  wrong: 0,
  remaining: 2,
  score: 0
})
assert.throws(() => buildManualPaperPayload(form, { 11: true }, 'key'), /逐题标记/)
assert.deepEqual(buildManualPaperPayload(form, { 11: true, 12: false }, 'key'), {
  baseGradeId: 0,
  requestKey: 'key',
  items: [
    { questionId: 11, correct: true },
    { questionId: 12, correct: false }
  ]
})
assert.deepEqual(manualPaperProgress(form.questions, { 11: false, 12: true }), {
  correct: 1,
  wrong: 1,
  remaining: 0,
  score: 50
})
const component = readFileSync(
  new URL('../src/components/business/paper-manual-grader/index.vue', import.meta.url),
  'utf8'
)
const { descriptor } = parse(component)
const source = ts.createSourceFile(
  'manual.ts',
  descriptor.scriptSetup!.content,
  ts.ScriptTarget.Latest,
  true,
  ts.ScriptKind.TS
)
const functions = source.statements.filter(ts.isFunctionDeclaration)
const names = functions.flatMap((fn) => (fn.name ? [fn.name.text] : []))
const code = ts.transpileModule(functions.map((fn) => fn.getText(source)).join('\n'), {
  compilerOptions: { target: ts.ScriptTarget.ES2022 }
}).outputText
const ref = <T>(value: T) => ({ value })
const events: [string, unknown?][] = []
let fail = true
let posts = 0
const keys: string[] = []
const env = {
  props: { paperId: 42 },
  form: ref(form),
  verdicts: ref<Record<number, boolean | undefined>>({ 11: true, 12: false }),
  saving: ref(false),
  loading: ref(false),
  dirty: ref(true),
  error: ref(''),
  requestKey: ref(''),
  emit: (event: string, value?: unknown) => events.push([event, value]),
  createPaperGradeRequestKey: () => 'stable-key',
  buildManualPaperPayload,
  fetchSaveManualPaperGrade: async (_id: number, payload: Api.Bigo.ManualPaperGradePayload) => {
    posts++
    keys.push(payload.requestKey)
    if (fail) throw new Error('网络暂时不可用')
    return { gradeId: 10, gradingMethod: 'manual' }
  },
  ElMessageBox: { confirm: async () => undefined }
}
const methods = new Function(...Object.keys(env), `${code}; return {${names.join(',')}}`)(
  ...Object.values(env)
)
assert.equal(posts, 0, '打开和标记均不得触发 HTTP 保存或 AI')
await methods.save()
assert.equal(env.error.value, '网络暂时不可用')
assert.equal(env.verdicts.value[12], false, '网络失败必须保留做错的标记')
assert.equal(env.saving.value, false)
fail = false
await methods.save()
assert.deepEqual(keys, ['stable-key', 'stable-key'], '重试须使用相同提交标识，避免重复记录和轮次')
assert.equal(events[0][0], 'saved')
env.verdicts.value = { 11: true }
methods.markRemaining(false)
assert.deepEqual(
  env.verdicts.value,
  { 11: true, 12: false },
  '批量操作只标未标记的题，不覆盖已标记结果'
)
env.saving.value = true
methods.markQuestion(11, false)
assert.equal(env.verdicts.value[11], true, '保存中不能改动判题结果')
await methods.requestClose()
assert.equal(events.filter(([event]) => event === 'close').length, 0, '保存中不能误关闭')
const page = readFileSync(new URL('../src/views/bigo/user/paper-scan.vue', import.meta.url), 'utf8')
assert.match(page, /@click="openManualGrade"/)
assert.match(
  page,
  /task.gradeId < Number\(locator.value\?\.paper.latestGrade\?\.gradeId/,
  '旧 AI 任务不能覆盖较新的手动判题结果'
)
assert.doesNotMatch(
  page,
  /else\s*\{\s*showUpload.value = true/,
  '未阅卷试卷也应允许选择手动判题，不自动弹出 AI 上传框'
)
console.log('手动判题：逐题/批量标记、保存失败保留、幂等重试、旧任务隔离测试通过')
