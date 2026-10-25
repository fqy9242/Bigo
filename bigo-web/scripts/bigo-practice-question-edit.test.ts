import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { parse } from '@vue/compiler-sfc'
import ts from 'typescript'
import {
  buildPracticeQuestionUpdate,
  canEditPracticeBank,
  createPracticeQuestionDraft,
  editedQuestionReference,
  mergePracticeQuestionEdit,
  practiceQuestionGradingChanged
} from '../src/utils/bigo/practice-question-edit'
import { createEmptyPracticeAnswerState } from '../src/utils/bigo/practice-answer'

const original = {
  id: 11,
  title: '原题',
  type: 'single',
  chapter: '第一章',
  options: ['原始 A', '原始 B', '原始 C', '原始 D'],
  answer: 'A',
  analysis: '原解析',
  aiExplanation: '旧 AI 解析',
  completed: true,
  correct: false,
  selectedOption: 'D',
  inWrongBook: true,
  note: { bankId: 6, questionId: 11, content: '笔记' }
}

assert.equal(canEditPracticeBank({ id: 6, isOwner: true }, 6), true)
for (const bank of [undefined, { id: 6 }, { id: 6, isOwner: false }, { id: 7, isOwner: true }]) {
  assert.equal(canEditPracticeBank(bank, 6), false, '未确认归属或另一个题库不得开放编辑')
}
assert.equal(canEditPracticeBank({ id: 0, isOwner: true }, 0), false)

const draft = createPracticeQuestionDraft(original)
draft.answer = ' D '
draft.analysis = ' 新解析 $\\sqrt{x}$ '
draft.options[0] = '修改 A'
assert.equal(original.options[0], '原始 A', '取消编辑不得修改页面原题')
const payload = buildPracticeQuestionUpdate(draft)
assert.equal(payload.answer, 'D')
assert.equal(payload.analysis, '新解析 $\\sqrt{x}$')
assert.equal(payload.chapter, '第一章', '不能丢失章节')
assert.deepEqual(payload.options, ['修改 A', '原始 B', '原始 C', '原始 D'], '保存原始选项顺序')
assert.throws(() => buildPracticeQuestionUpdate({ ...draft, title: ' ' }), /题干/)
assert.throws(() => buildPracticeQuestionUpdate({ ...draft, options: ['A', '', 'C'] }), /完整选项/)

const openQuestion = {
  ...original,
  type: 'open',
  subQuestions: [{ id: 'stable-id', title: '小问题干', answer: '小问答案', analysis: '小问解析' }]
}
const openDraft = createPracticeQuestionDraft(openQuestion)
openDraft.subQuestions[0].answer = '修正答案'
assert.equal(openQuestion.subQuestions[0].answer, '小问答案')
const openPayload = buildPracticeQuestionUpdate(openDraft)
assert.deepEqual(openPayload.options, [])
assert.equal(openPayload.subQuestions[0].id, 'stable-id', '小问标识不得变化')
assert.match(editedQuestionReference({ ...openQuestion, ...openPayload }).answer, /修正答案/)
assert.match(editedQuestionReference(openQuestion).analysis, /小问解析/)

const updated = { ...original, answer: 'D', analysis: '新解析', completed: false, correct: true }
const merged = mergePracticeQuestionEdit(original, updated)
assert.equal(merged.answer, 'D')
assert.equal(merged.correctAnswer, 'D')
assert.equal(merged.completed, true, '接口的旧进度字段不得覆盖当前作答状态')
assert.equal(merged.correct, false, '修改参考答案不改写旧评分')
assert.equal(merged.inWrongBook, true)
assert.equal(merged.note, original.note)
assert.equal(merged.aiExplanation, '', '旧 AI 讲解应失效')
assert.equal(practiceQuestionGradingChanged(original, updated), true)
assert.equal(
  practiceQuestionGradingChanged(original, {
    ...original,
    analysis: '只改解析',
    chapter: '第二章'
  }),
  false
)
assert.equal(
  practiceQuestionGradingChanged(original, {
    ...original,
    options: ['变更选项', ...original.options.slice(1)]
  }),
  true
)
assert.equal(
  practiceQuestionGradingChanged(openQuestion, {
    ...openQuestion,
    subQuestions: [{ ...openQuestion.subQuestions[0], answer: '更新小问答案' }]
  }),
  true
)
assert.equal(
  practiceQuestionGradingChanged(openQuestion, {
    ...openQuestion,
    subQuestions: [{ ...openQuestion.subQuestions[0], analysis: '更新小问解析' }]
  }),
  false
)

function loadHandler(file: string, name: string, environment: Record<string, unknown>) {
  const { descriptor } = parse(readFileSync(new URL(file, import.meta.url), 'utf8'))
  assert.ok(descriptor.scriptSetup)
  const source = ts.createSourceFile(
    'component.ts',
    descriptor.scriptSetup.content,
    ts.ScriptTarget.Latest,
    true,
    ts.ScriptKind.TS
  )
  let expression: ts.Expression | undefined
  for (const statement of source.statements) {
    if (!ts.isVariableStatement(statement)) continue
    for (const declaration of statement.declarationList.declarations) {
      if (ts.isIdentifier(declaration.name) && declaration.name.text === name)
        expression = declaration.initializer
    }
  }
  assert.ok(expression, `缺少实际处理函数 ${name}`)
  const code = ts.transpileModule(`const handler = ${expression.getText(source)}`, {
    compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS }
  }).outputText
  return new Function(...Object.keys(environment), `${code}; return handler`)(
    ...Object.values(environment)
  )
}

const pageFile = '../src/views/bigo/user/practice.vue'
const editorFile = '../src/components/business/practice-question-editor/index.vue'
const displayLabelFor = loadHandler(editorFile, 'displayLabelFor', {
  props: {
    displayOptions: [
      { label: 'A', originalLabel: 'D' },
      { label: 'B', originalLabel: 'A' }
    ]
  },
  optionLabel: (index: number) => String.fromCharCode(65 + index)
})
assert.equal(displayLabelFor(3), 'A', '编辑窗应明确提示原始 D 在刷题页显示为 A')
const ref = <T>(value: T) => ({ value })
const pageSource = readFileSync(new URL(pageFile, import.meta.url), 'utf8')
assert.match(pageSource, /v-if="canEditCurrentQuestion"[\s\S]*@click="openCurrentQuestionEditor"/)
let timerCleared = false
const editEnvironment = {
  canEditCurrentQuestion: ref(false),
  answering: ref(false),
  aiLoading: ref(false),
  currentQuestion: ref({ ...original, options: ['原始 D', '原始 B', '原始 A', '原始 C'] }),
  allQuestions: ref([original]),
  editingPracticeQuestion: ref<typeof original | undefined>(undefined),
  editingPracticeBankId: ref(0),
  questionEditorVisible: ref(false),
  bankId: ref(6),
  clearAutoNextTimer: () => {
    timerCleared = true
  },
  ElMessage: { warning: () => undefined }
}
const openEditor = loadHandler(pageFile, 'openCurrentQuestionEditor', editEnvironment)
openEditor()
assert.equal(editEnvironment.questionEditorVisible.value, false)
editEnvironment.canEditCurrentQuestion.value = true
openEditor()
assert.equal(timerCleared, true, '编辑时不能被自动下一题打断')
assert.equal(editEnvironment.questionEditorVisible.value, true)
assert.deepEqual(
  editEnvironment.editingPracticeQuestion.value?.options,
  original.options,
  '必须编辑原题，不是打乱后的选项'
)

const previousQuestion = { ...original, id: 10, answer: 'B' }
const questions = ref([previousQuestion, original])
const currentIndex = ref(1)
const currentQuestion = {
  get value() {
    return questions.value[currentIndex.value]
  }
}
const attempt = {
  selectedOptions: ['D'],
  correctOptions: ['A'],
  questionAnswered: true,
  answerCorrect: false,
  answerText: 'A',
  answerAnalysis: '原解析',
  aiContent: '旧 AI 解析',
  aiError: ''
}
let restored = 0
const applyEnvironment = {
  bankId: ref(6),
  bankDetail: ref({ id: 6, isOwner: true, questions: [previousQuestion, original] }),
  currentQuestion,
  allQuestions: ref([previousQuestion, original]),
  questions,
  dailyAssignmentQuestions: ref([original]),
  answerStateCache: ref({ '6:11': attempt, '6:11:wrong': { ...attempt } }),
  saveCurrentQuestionState: () => undefined,
  restoreCurrentQuestionState: () => {
    restored++
  },
  persistCurrentPracticePosition: () => undefined,
  canEditPracticeBank,
  mergePracticeQuestionEdit,
  practiceQuestionGradingChanged,
  createEmptyPracticeAnswerState,
  editedQuestionReference,
  retryCurrentQuestion: () => {
    restored++
  },
  ElMessage: { success: () => undefined },
  isChoiceQuestion: (type: string) => ['single', 'multi', 'judge'].includes(type),
  resolveChoiceAnswerLabels: (answer: string) => answer.split(','),
  aiContent: ref('旧 AI 解析'),
  aiError: ref('')
}
const applyEdit = loadHandler(pageFile, 'applyEditedPracticeQuestion', applyEnvironment)
applyEdit(updated, 99)
assert.equal(currentQuestion.value.answer, 'A', '跨题库的迟到响应必须忽略')
applyEdit(updated, 6)
assert.equal(currentIndex.value, 1, '保存不得跳回第一题或切换题目')
assert.equal(questions.value[0].answer, 'B', '不能修改其他题目')
assert.equal(currentQuestion.value.answer, 'D')
assert.equal(currentQuestion.value.correct, false)
assert.equal(currentQuestion.value.completed, true)
assert.equal(
  applyEnvironment.answerStateCache.value['6:11'].questionAnswered,
  false,
  '修改答案后必须允许新一轮作答，不能沿用上一答的错误结论'
)
assert.equal(
  applyEnvironment.answerStateCache.value['6:11:wrong'].questionAnswered,
  false,
  '普通模式与错题重练的旧结论都必须失效'
)
assert.deepEqual(applyEnvironment.answerStateCache.value['6:11'].correctOptions, [])
assert.deepEqual(applyEnvironment.answerStateCache.value['6:11'].selectedOptions, [])
assert.equal(restored, 1)
assert.equal(applyEnvironment.aiContent.value, '')

const emissions: unknown[][] = []
let requests = 0
let fail = false
const formEnvironment = {
  props: { bankId: 6, question: original },
  draft: ref(createPracticeQuestionDraft(original)),
  saving: ref(false),
  errorMessage: ref(''),
  buildPracticeQuestionUpdate,
  fetchUpdateQuestion: async (bankId: number, questionId: number, body: { answer: string }) => {
    requests++
    assert.equal(bankId, 6)
    assert.equal(questionId, 11)
    if (fail) throw new Error('保存失败的模拟响应')
    return { ...original, answer: body.answer }
  },
  emit: (...args: unknown[]) => emissions.push(args)
}
const saveQuestion = loadHandler(editorFile, 'saveQuestion', formEnvironment)
formEnvironment.draft.value.answer = 'D'
await saveQuestion()
assert.equal(requests, 1)
assert.deepEqual(
  emissions.map((item) => item[0]),
  ['saved', 'update:modelValue']
)
assert.equal(formEnvironment.saving.value, false)
emissions.length = 0
fail = true
await saveQuestion()
assert.equal(formEnvironment.errorMessage.value, '保存失败的模拟响应')
assert.equal(formEnvironment.draft.value.answer, 'D', '保存失败保留修改供重试')
assert.deepEqual(emissions, [], '失败不得关闭编辑框或伪装成功')
formEnvironment.saving.value = true
await saveQuestion()
assert.equal(requests, 2, '保存中禁止重复请求')

console.log('刷题快捷编辑：归属权限、原始选项、保存状态与缓存同步测试通过')
