import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { parse } from '@vue/compiler-sfc'
import ts from 'typescript'
import { computed, ref } from 'vue'

const page = parse(
  readFileSync(new URL('../src/views/bigo/user/practice.vue', import.meta.url), 'utf8')
).descriptor
assert.match(
  page.template!.content,
  /<PracticeSelfAssessment/,
  '填空和大题应有独立、明显的纸上自评入口'
)
const {
  isWrittenPracticeQuestion,
  normalizeWrittenAnswerMode,
  writtenAnswerModeKey,
  buildPaperPracticeAnswer,
  mergePracticeAnswerRecords
} = await import('../src/utils/bigo/paper-practice')
for (const type of ['blank', 'fill_blank', 'open', 'short_answer', '填空题', '简答题'])
  assert.equal(isWrittenPracticeQuestion(type), true)
for (const type of ['single', 'multi', 'judge'])
  assert.equal(isWrittenPracticeQuestion(type), false)
assert.equal(normalizeWrittenAnswerMode(null), 'paper')
assert.equal(normalizeWrittenAnswerMode('online'), 'online')
assert.equal(normalizeWrittenAnswerMode('invalid'), 'paper')
assert.notEqual(writtenAnswerModeKey(3), writtenAnswerModeKey(4))
const context = {
  questionType: 'blank',
  questionTitle: '求____',
  blankAnswer: '',
  openAnswerSlots: [],
  openSubAnswers: {},
  previousAnswer: ''
}
assert.equal(buildPaperPracticeAnswer(context), '', '纸上已做不应被要求输入或上传')
assert.equal(
  buildPaperPracticeAnswer({ ...context, previousAnswer: '线下作答（手动标记答对）' }),
  '',
  '改成答错时不能复用旧的答对占位文字'
)
assert.equal(
  buildPaperPracticeAnswer({
    ...context,
    questionTitle: String.raw`$y^{\prime}=(\quad)$，$y^{\prime\prime}=$____`,
    blankAnswer: '线下作答（手动标记答对）'
  }),
  '',
  '从已作答状态恢复的填空占位文字也不能当成公式再次提交'
)
assert.equal(
  buildPaperPracticeAnswer({
    ...context,
    questionType: 'open',
    openAnswerSlots: [{ key: 'sub1', label: '小问1', isSubQuestion: true }],
    openSubAnswers: { sub1: '线下作答（手动标记答错）' }
  }),
  '',
  '线下占位文字不能包装成小问答案后残留相反判定'
)
assert.equal(
  buildPaperPracticeAnswer({ ...context, previousAnswer: '![手写](https://example.com/a.png)' }),
  '![手写](https://example.com/a.png)'
)
assert.equal(
  buildPaperPracticeAnswer({ ...context, blankAnswer: '42', previousAnswer: 'old' }),
  '42'
)
assert.equal(
  buildPaperPracticeAnswer({
    ...context,
    questionType: 'open',
    openAnswerSlots: [{ key: 'main', label: '整题', isSubQuestion: false }],
    openSubAnswers: { main: '纸上另有补充' }
  }),
  '纸上另有补充'
)

const source = ts.createSourceFile(
  'practice.ts',
  page.scriptSetup!.content,
  ts.ScriptTarget.Latest,
  true,
  ts.ScriptKind.TS
)
function actual(name: string, env: Record<string, any>) {
  let expression: ts.Expression | undefined
  for (const statement of source.statements)
    if (ts.isVariableStatement(statement))
      for (const d of statement.declarationList.declarations) {
        if (ts.isIdentifier(d.name) && d.name.text === name) expression = d.initializer
      }
  assert.ok(expression, name)
  const code = ts.transpileModule(`const handler=${expression.getText(source)}`, {
    compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS }
  }).outputText
  return new Function(...Object.keys(env), `${code};return handler`)(...Object.values(env))
}

function harness(type: string) {
  const posts: any[] = []
  const records = ref<any[]>([])
  const question = ref({ id: 11, type, title: '纸上试题', answer: '参考', analysis: '' })
  const env: Record<string, any> = {
    bankId: ref(6),
    currentQuestion: computed(() => question.value),
    currentQuestionType: ref(type),
    isWrittenPracticeQuestion,
    buildPaperPracticeAnswer,
    answering: ref(false),
    questionAnswered: ref(false),
    answerCorrect: ref(false),
    manualOpenChoice: ref<boolean>(),
    paperReassessmentEditing: ref(false),
    blankAnswer: ref(''),
    openAnswerSlots: ref([]),
    openSubAnswers: ref({}),
    answerRecords: records,
    submitError: ref(''),
    answerText: ref(''),
    answerAnalysis: ref(''),
    aiScore: ref<number>(),
    aiFeedback: ref(''),
    correctOptions: ref([]),
    answerHistoryExpanded: ref([]),
    autoNextOnCorrect: ref(false),
    isBlankQuestion: (v: string) => v === 'blank',
    isOpenQuestion: (v: string) => v === 'open',
    currentQuestionDurationSeconds: () => 12,
    buildCorrectAnswerText: (v: string) => v,
    updateLocalQuestionResult: () => undefined,
    saveCurrentQuestionState: () => undefined,
    loadQuestionAnswerRecords: async () => undefined,
    fetchSubmitQuestion: async (bank: number, id: number, payload: any) => {
      posts.push({ bank, id, ...payload })
      const record = {
        id: posts.length,
        userAnswer:
          payload.userAnswer || `线下作答（手动标记答${payload.manualCorrect ? '对' : '错'}）`,
        correct: payload.manualCorrect,
        gradingMethod: 'manual'
      }
      return {
        correct: payload.manualCorrect,
        selectedOption: record.userAnswer,
        correctAnswer: '参考',
        inWrongBook: !payload.manualCorrect,
        record
      }
    }
  }
  env.submitAnswer = actual('submitAnswer', env)
  env.submitPaperSelfAssessment = actual('submitPaperSelfAssessment', env)
  return { env, posts, records, question }
}

for (const type of ['blank', 'open'])
  for (const correct of [true, false]) {
    const { env, posts, records } = harness(type)
    await env.submitPaperSelfAssessment(correct)
    assert.equal(posts.length, 1)
    assert.equal(posts[0].gradingMethod, 'manual')
    assert.equal(posts[0].manualCorrect, correct)
    assert.equal(posts[0].userAnswer, '')
    assert.equal(env.questionAnswered.value, true)
    assert.equal(env.answerCorrect.value, correct)
    assert.equal(records.value[0].gradingMethod, 'manual')
    assert.equal(env.aiScore.value, undefined)
    await env.submitPaperSelfAssessment(!correct)
    assert.equal(posts.length, 1, '已经作答须明确点击修改判定，不能误触重复记录')
    env.paperReassessmentEditing.value = true
    await env.submitPaperSelfAssessment(!correct)
    assert.equal(posts.length, 2)
    assert.equal(records.value.length, 2, '重新自评应保留旧记录')
    assert.equal(records.value[0].correct, !correct)
    assert.equal(records.value[1].correct, correct)
    assert.equal(posts[1].userAnswer, '', '旧线下占位文字交给服务端按新对错重建')
    assert.equal(env.paperReassessmentEditing.value, false)
  }
{
  const { env, posts } = harness('single')
  await env.submitPaperSelfAssessment(true)
  assert.equal(posts.length, 0, '选择题不能走纸上自评覆盖判分')
}
{
  const { env, records } = harness('open')
  env.questionAnswered.value = true
  env.answerCorrect.value = false
  env.paperReassessmentEditing.value = true
  records.value = [
    { id: 90, gradingMethod: 'ai', aiScore: 30, correct: false, userAnswer: '已有手写稿' }
  ]
  env.fetchSubmitQuestion = async () => {
    throw new Error('test failed save')
  }
  env.submitAnswer = actual('submitAnswer', env)
  env.submitPaperSelfAssessment = actual('submitPaperSelfAssessment', env)
  await env.submitPaperSelfAssessment(true)
  assert.equal(env.answerCorrect.value, false, '保存失败不得提前改变旧结果')
  assert.equal(records.value.length, 1)
  assert.equal(env.paperReassessmentEditing.value, true)
  assert.equal(env.submitError.value, 'test failed save')
}
assert.match(page.template!.content, /v-show="writtenAnswerMode === 'online'"/)
for (const answered of [false, true]) {
  const { env, posts, records } = harness('open')
  env.questionAnswered.value = answered
  env.paperReassessmentEditing.value = answered
  records.value = [{ id: 91, questionId: 12, userAnswer: '另一题的答案' }]
  await env.submitPaperSelfAssessment(true)
  assert.equal(posts[0].userAnswer, '', '上一题的历史请求尚未返回时，不能把旧题答案带到新题')
}
{
  const { env, posts, records } = harness('open')
  env.questionAnswered.value = true
  env.paperReassessmentEditing.value = true
  records.value = [
    {
      id: 90,
      questionId: 11,
      gradingMethod: 'ai',
      userAnswer: '![手写稿](https://example.com/a.png)'
    }
  ]
  await env.submitPaperSelfAssessment(true)
  assert.equal(posts[0].userAnswer, '![手写稿](https://example.com/a.png)')
  assert.equal(records.value.length, 2)
}
{
  const { env, records } = harness('open')
  let finish!: (value: any[]) => void
  env.answerRecordsLoading = ref(false)
  env.mergePracticeAnswerRecords = mergePracticeAnswerRecords
  env.fetchQuestionAnswerRecords = () =>
    new Promise((resolve) => {
      finish = resolve
    })
  const pending = actual('loadQuestionAnswerRecords', env)()
  records.value = [{ id: 100, questionId: 11, gradingMethod: 'manual', correct: true }]
  finish([{ id: 90, questionId: 11, gradingMethod: 'ai', correct: false }])
  await pending
  assert.deepEqual(
    records.value.map((record) => record.id),
    [100, 90],
    '较早发起的历史请求不能盖掉刚保存的自评记录'
  )
}
console.log('bigo paper self-assessment tests passed')
