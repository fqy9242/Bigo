import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import ts from 'typescript'
import { parse } from '@vue/compiler-sfc'
import { normalizePracticeQuestionType } from '../src/utils/bigo/practice-answer'

const projectRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const { descriptor } = parse(
  fs.readFileSync(path.join(projectRoot, 'src/views/bigo/user/practice.vue'), 'utf8')
)
assert.ok(descriptor.scriptSetup)
const source = ts.createSourceFile(
  'practice.ts',
  descriptor.scriptSetup.content,
  ts.ScriptTarget.Latest,
  true,
  ts.ScriptKind.TS
)

// Execute the page's actual state handlers with in-memory refs, without a browser or production writes.
function loadHandler(name: string, environment: Record<string, any>): (...args: any[]) => any {
  let expression: ts.Expression | undefined
  for (const statement of source.statements) {
    if (!ts.isVariableStatement(statement)) continue
    for (const declaration of statement.declarationList.declarations) {
      if (ts.isIdentifier(declaration.name) && declaration.name.text === name) {
        expression = declaration.initializer
      }
    }
  }
  assert.ok(expression, `刷题页必须提供 ${name}`)
  return compileHandler(expression, environment)
}

function compileHandler(expression: ts.Expression, environment: Record<string, any>) {
  const compiled = ts.transpileModule(`const handler = ${expression.getText(source)}`, {
    compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS }
  }).outputText
  return new Function(...Object.keys(environment), `${compiled}; return handler`)(
    ...Object.values(environment)
  )
}

function createEnvironment(type = 'single') {
  const ref = <T>(value: T) => ({ value })
  const question = {
    id: 11,
    type,
    completed: true,
    correct: false,
    answer: 'A',
    selectedOption: 'B'
  }
  const environment: Record<string, any> = {
    bankId: ref(6),
    currentQuestion: ref(question),
    currentQuestionType: ref(type),
    practiceMode: ref('wrong'),
    allowCompletedPractice: ref(true),
    answerStateCache: ref({}),
    selectedOptions: ref<string[]>([]),
    correctOptions: ref<string[]>([]),
    blankAnswer: ref(''),
    openSubAnswers: ref({}),
    questionAnswered: ref(false),
    submitError: ref(''),
    answerCorrect: ref(false),
    answerText: ref(''),
    answerAnalysis: ref(''),
    aiScore: ref(undefined),
    aiFeedback: ref(''),
    aiContent: ref(''),
    aiError: ref(''),
    answering: ref(false),
    memorizeMode: ref(false),
    answerHistoryExpanded: ref(['records']),
    timedQuestionId: 0,
    resettingPracticeSession: ref(false),
    allQuestions: ref([question]),
    typeFilter: ref(undefined),
    chapterFilter: ref(undefined),
    answerRecords: ref([{ id: 1, correct: false }]),
    clearAutoNextTimer: () => undefined,
    pauseQuestionTimer: () => undefined,
    resetQuestionTimer: () => undefined,
    persistCurrentPracticePosition: () => undefined,
    normalizePracticeQuestionType,
    isBlankQuestion: (value: string) => value === 'blank',
    isOpenQuestion: (value: string) => value === 'open',
    isChoiceQuestion: (value: string) => !['blank', 'open'].includes(value),
    resolveChoiceAnswerLabels: (value: string) => value.split(','),
    parseOptionLabels: (value: string) => value.split(','),
    originalLabelsToDisplayLabels: (value: string[]) => [...value],
    displayLabelsToOriginalLabels: (value: string[]) => [...value],
    joinOptionLabels: (value: string[]) => value.join(','),
    buildCorrectAnswerText: (value: string) => value,
    normalizeMode: (value: string) => value || 'sequential'
  }
  for (const name of [
    'questionStateKey',
    'resetQuestionState',
    'captureQuestionState',
    'buildCompletedQuestionState',
    'hasQuestionStateContent',
    'saveCurrentQuestionState',
    'restoreQuestionState',
    'restoreCurrentQuestionState'
  ]) {
    environment[name] = loadHandler(name, environment)
  }
  return environment
}

for (const type of ['single', 'multiple', 'blank', 'open']) {
  const environment = createEnvironment(type)
  const historicalQuestion = structuredClone(environment.currentQuestion.value)
  environment.restoreCurrentQuestionState()
  assert.equal(environment.questionAnswered.value, false, `${type} 错题重做不得继承历史已作答状态`)
  assert.deepEqual(environment.selectedOptions.value, [])
  assert.equal(environment.blankAnswer.value, '')
  assert.deepEqual(environment.openSubAnswers.value, {})
  assert.equal(environment.answerText.value, '', '重做前不得自动展示上次的参考答案')
  assert.deepEqual(
    environment.currentQuestion.value,
    historicalQuestion,
    '不得清除服务器返回的历史进度'
  )
  assert.equal(environment.answerRecords.value.length, 1, '旧作答记录必须保留')
}

const environment = createEnvironment()
environment.practiceMode.value = 'sequential'
environment.allowCompletedPractice.value = false
environment.restoreCurrentQuestionState()
assert.equal(environment.questionAnswered.value, true, '普通模式仍应展示已作答结果')
environment.saveCurrentQuestionState()
const normalKey = environment.questionStateKey()

environment.refreshQuestions = () => {
  environment.allowCompletedPractice.value = environment.practiceMode.value === 'wrong'
}
environment.startWrongReviewRound = loadHandler('startWrongReviewRound', environment)
environment.applyPracticeRouteQuery = loadHandler('applyPracticeRouteQuery', environment)
environment.applyPracticeRouteQuery({ mode: 'wrong' })
const reviewKey = environment.questionStateKey()
assert.notEqual(reviewKey, normalKey, '普通练习和错题重做不得共用答题状态缓存')
assert.equal(environment.answerStateCache.value[normalKey].questionAnswered, true)
assert.equal(
  environment.questionAnswered.value,
  false,
  '模式切换不得把原来的已作答状态复制到重做缓存'
)

environment.questionAnswered.value = true
environment.selectedOptions.value = ['B']
environment.saveCurrentQuestionState()
environment.restoreCurrentQuestionState()
assert.equal(environment.questionAnswered.value, true, '同一轮内返回已提交题目仍应展示本次结果')

environment.retryCurrentQuestion = loadHandler('retryCurrentQuestion', environment)
const originalHistory = structuredClone(environment.answerRecords.value)
const originalQuestions = structuredClone(environment.allQuestions.value)
environment.retryCurrentQuestion()
assert.equal(environment.questionAnswered.value, false)
assert.deepEqual(environment.selectedOptions.value, [])
assert.deepEqual(environment.answerHistoryExpanded.value, [], '重新作答时收起历史答案以免提前泄露')
environment.saveCurrentQuestionState()
environment.restoreCurrentQuestionState()
assert.equal(environment.questionAnswered.value, false, '重新作答后切换再返回也应保留新的空白作答')
assert.deepEqual(environment.answerRecords.value, originalHistory)
assert.deepEqual(environment.allQuestions.value, originalQuestions)
assert.equal(environment.answerStateCache.value[normalKey].questionAnswered, true)

environment.practiceMode.value = 'sequential'
environment.restoreCurrentQuestionState()
assert.equal(environment.questionAnswered.value, true)
environment.retryCurrentQuestion()
environment.saveCurrentQuestionState()
environment.restoreCurrentQuestionState()
assert.equal(environment.questionAnswered.value, false, '普通模式也应支持单题重做而不清空题库')

environment.practiceMode.value = 'wrong'
environment.answerStateCache.value = {
  [normalKey]: { questionAnswered: true },
  [reviewKey]: { questionAnswered: true },
  '6:12:wrong': { questionAnswered: false, blankAnswer: '未提交草稿' },
  '9:11:wrong': { questionAnswered: true }
}
environment.questionAnswered.value = true
environment.startWrongReviewRound()
assert.equal(environment.questionAnswered.value, false)
assert.equal(environment.answerStateCache.value[reviewKey], undefined)
assert.equal(environment.answerStateCache.value[normalKey].questionAnswered, true)
assert.equal(environment.answerStateCache.value['6:12:wrong'].blankAnswer, '未提交草稿')
assert.equal(environment.answerStateCache.value['9:11:wrong'].questionAnswered, true)
environment.startWrongReviewRound({ discardDrafts: true })
assert.equal(environment.answerStateCache.value['6:12:wrong'], undefined)
assert.ok(environment.answerStateCache.value[normalKey])

environment.getPracticeQuestionResult = loadHandler('getPracticeQuestionResult', environment)
environment.questionAnswered.value = false
assert.deepEqual(
  environment.getPracticeQuestionResult(environment.currentQuestion.value),
  {
    completed: false,
    correct: undefined
  },
  '错题模式的进度应反映本轮而非历史作答'
)
environment.questionAnswered.value = true
environment.answerCorrect.value = true
assert.deepEqual(environment.getPracticeQuestionResult(environment.currentQuestion.value), {
  completed: true,
  correct: true
})
environment.practiceMode.value = 'sequential'
assert.deepEqual(
  environment.getPracticeQuestionResult(environment.currentQuestion.value),
  {
    completed: true,
    correct: false
  },
  '普通模式仍使用历史统计'
)

environment.practiceMode.value = 'wrong'
environment.currentIndex = { value: 3 }
environment.answerSheetVisible = { value: true }
let resetBankRequests = 0
environment.fetchResetPractice = () => {
  resetBankRequests += 1
  throw new Error('错题重练不能清空整个题库')
}
environment.loadBankDetail = async () => undefined
environment.resetPractice = loadHandler('resetPractice', environment)
await environment.resetPractice()
assert.equal(resetBankRequests, 0)
assert.equal(environment.currentIndex.value, 0)
assert.equal(environment.questionAnswered.value, false)
assert.deepEqual(environment.answerRecords.value, originalHistory)
assert.deepEqual(environment.allQuestions.value, originalQuestions)
assert.ok(environment.answerStateCache.value[normalKey])

environment.questionAnswered.value = true
environment.answering.value = true
environment.retryCurrentQuestion()
assert.equal(environment.questionAnswered.value, true, '正在提交时不能开启重复作答')

const returning = createEnvironment('open')
returning.questionAnswered.value = true
returning.saveCurrentQuestionState()
returning.practiceViewActive = { value: false }
returning.wasPracticeViewDeactivated = true
returning.route = { name: 'UserPractice', query: { mode: 'wrong' } }
returning.bankDetail = { value: { id: 6 } }
returning.refreshQuestions = () => undefined
returning.syncAiPracticeContext = () => undefined
returning.resumeQuestionTimer = () => undefined
returning.startWrongReviewRound = loadHandler('startWrongReviewRound', returning)
returning.applyPracticeRouteQuery = loadHandler('applyPracticeRouteQuery', returning)
let bankReloads = 0
returning.loadBankDetail = async () => {
  bankReloads += 1
}
returning.loadQuestionAnswerRecords = async () => undefined
const activated = source.statements.find(
  (statement): statement is ts.ExpressionStatement =>
    ts.isExpressionStatement(statement) &&
    ts.isCallExpression(statement.expression) &&
    ts.isIdentifier(statement.expression.expression) &&
    statement.expression.expression.text === 'onActivated'
)
assert.ok(activated && ts.isCallExpression(activated.expression))
compileHandler(activated.expression.arguments[0], returning)()
assert.equal(returning.questionAnswered.value, false, '离开错题页再进入也应能够再次作答')
assert.equal(bankReloads, 1, '重新进入错题页应读取最新错题列表')
assert.equal(returning.answerRecords.value.length, 1)

const syncing = createEnvironment()
syncing.practiceMode.value = 'sequential'
syncing.restoreCurrentQuestionState()
syncing.aiContent.value = '已经生成的讲解'
syncing.saveCurrentQuestionState()
const historicalKey = syncing.questionStateKey()
syncing.practiceMode.value = 'wrong'
syncing.restoreCurrentQuestionState()
syncing.questions = { value: [...syncing.allQuestions.value] }
syncing.dailyAssignmentQuestions = { value: [] }
syncing.updateLocalQuestionResult = loadHandler('updateLocalQuestionResult', syncing)
syncing.updateLocalQuestionResult(11, {
  correct: true,
  selectedOption: 'A',
  correctAnswer: 'A',
  inWrongBook: false
})
syncing.currentQuestion.value = syncing.allQuestions.value[0]
syncing.practiceMode.value = 'sequential'
syncing.restoreCurrentQuestionState()
assert.equal(syncing.answerCorrect.value, true, '错题重做后普通练习不得继续展示旧的错误结果')
assert.equal(syncing.aiContent.value, '已经生成的讲解', '同步判分结果不得丢失已有讲解')
syncing.retryCurrentQuestion = loadHandler('retryCurrentQuestion', syncing)
syncing.retryCurrentQuestion()
syncing.selectedOptions.value = ['B']
syncing.saveCurrentQuestionState()
syncing.practiceMode.value = 'wrong'
syncing.updateLocalQuestionResult(11, {
  correct: true,
  selectedOption: 'A',
  correctAnswer: 'A',
  inWrongBook: false
})
assert.equal(syncing.answerStateCache.value[historicalKey].questionAnswered, false)
assert.deepEqual(
  syncing.answerStateCache.value[historicalKey].selectedOptions,
  ['B'],
  '不得覆盖尚未提交的普通练习草稿'
)

console.log('Bigo wrong-question retry state regression tests passed')
