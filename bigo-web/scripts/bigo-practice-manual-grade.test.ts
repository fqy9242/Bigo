import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { parse } from '@vue/compiler-sfc'
import ts from 'typescript'
import { computed, ref } from 'vue'
import { buildOpenUserAnswer } from '../src/utils/bigo/practice-answer'
import { renderQuestionMarkdown } from '../src/utils/bigo/markdown'

const { descriptor } = parse(
  readFileSync(new URL('../src/views/bigo/user/practice.vue', import.meta.url), 'utf8')
)
const source = ts.createSourceFile(
  'practice.ts',
  descriptor.scriptSetup!.content,
  ts.ScriptTarget.Latest,
  true,
  ts.ScriptKind.TS
)
function actual(name: string, env: Record<string, any>) {
  let expression: ts.Expression | undefined
  for (const statement of source.statements) {
    if (!ts.isVariableStatement(statement)) continue
    for (const declaration of statement.declarationList.declarations) {
      if (ts.isIdentifier(declaration.name) && declaration.name.text === name)
        expression = declaration.initializer
    }
  }
  assert.ok(expression, `missing actual handler ${name}`)
  const code = ts.transpileModule(`const handler=${expression.getText(source)}`, {
    compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS }
  }).outputText
  return new Function(...Object.keys(env), `${code}; return handler`)(...Object.values(env))
}

function harness() {
  const posts: any[] = []
  const saved: any[] = []
  const question = ref({ id: 11, type: 'open', answer: '参考答案', analysis: '解析' })
  const env: Record<string, any> = {
    bankId: ref(6),
    currentQuestion: computed(() => question.value),
    currentQuestionType: ref('open'),
    answering: ref(false),
    questionAnswered: ref(false),
    manualOpenChoice: ref<boolean>(),
    submitError: ref(''),
    answerCorrect: ref(false),
    answerText: ref(''),
    answerAnalysis: ref(''),
    aiScore: ref<number>(),
    aiFeedback: ref(''),
    correctOptions: ref([]),
    answerRecords: ref<any[]>([]),
    answerHistoryExpanded: ref([]),
    autoNextOnCorrect: ref(false),
    openAnswerSlots: ref([{ key: 'main', label: '整题作答', isSubQuestion: false }]),
    openSubAnswers: ref<Record<string, string>>({}),
    isOpenQuestion: (type: string) => type === 'open',
    isBlankQuestion: () => false,
    currentQuestionDurationSeconds: () => 30,
    buildCorrectAnswerText: (value: string) => value,
    buildOpenUserAnswerText: buildOpenUserAnswer,
    saveCurrentQuestionState: () => undefined,
    updateLocalQuestionResult: (id: number, result: any) => saved.push({ id, ...result }),
    loadQuestionAnswerRecords: async () => undefined,
    fetchSubmitQuestion: async (bankId: number, id: number, payload: any) => {
      posts.push({ bankId, id, ...payload })
      return {
        questionId: id,
        correct: payload.manualCorrect,
        correctAnswer: '参考答案',
        selectedOption: payload.userAnswer || '线下作答',
        inWrongBook: !payload.manualCorrect,
        gradingMethod: 'manual',
        record: {
          id: 1,
          userAnswer: payload.userAnswer || '线下作答',
          gradingMethod: 'manual',
          correct: payload.manualCorrect
        }
      }
    }
  }
  env.submitAnswer = actual('submitAnswer', env)
  env.submitOpenManualAnswer = actual('submitOpenManualAnswer', env)
  return { env, question, posts, saved }
}

for (const correct of [false, true]) {
  const { env, posts, saved } = harness()
  await env.submitOpenManualAnswer(correct)
  assert.equal(posts.length, 1)
  assert.equal(posts[0].gradingMethod, 'manual')
  assert.equal(posts[0].manualCorrect, correct, 'false 必须明确发到服务端，不能被当成未填写')
  assert.equal(posts[0].userAnswer, '', '纸上作答允许不填写答案')
  assert.equal(env.answerCorrect.value, correct)
  assert.equal(env.questionAnswered.value, true)
  assert.equal(env.aiScore.value, undefined, '手动结果不应伪造 AI 分数')
  assert.equal(env.answerRecords.value[0].gradingMethod, 'manual')
  assert.equal(saved[0].inWrongBook, !correct)
  assert.equal(env.manualOpenChoice.value, undefined)
  assert.equal(env.answering.value, false)
  await env.submitOpenManualAnswer(!correct)
  assert.equal(posts.length, 1, '已作答不能重复提交；应从重新作答入口再做')
}

{
  const { env, posts } = harness()
  env.openSubAnswers.value = { main: '保留手写图片 ![作答](https://example.com/answer.png)' }
  await env.submitOpenManualAnswer(true)
  assert.match(posts[0].userAnswer, /保留手写图片/)
}

for (const fails of [false, true]) {
  const { env, question, saved } = harness()
  let finish!: (result?: unknown) => void
  env.fetchSubmitQuestion = () =>
    new Promise((resolve, reject) => {
      finish = fails
        ? () => reject(new Error('旧题请求失败'))
        : () => resolve({ correct: true, correctAnswer: '旧题答案', record: { id: 7 } })
    })
  env.submitAnswer = actual('submitAnswer', env)
  const pending = env.submitAnswer({ userAnswer: '旧题作答' })
  question.value = { ...question.value, id: 12, answer: '新题答案' }
  finish()
  await pending
  assert.equal(env.questionAnswered.value, false, '切换后，旧请求不能把新题标记为已作答')
  assert.equal(env.answerText.value, '')
  assert.equal(env.submitError.value, '', '切换后，不应在新题显示旧题的失败提示')
  assert.equal(saved.length, 0)
  assert.deepEqual(env.answerRecords.value, [])
  assert.equal(env.answering.value, false)
}

for (const expression of ['$2^{128}-2^{104}$', '$\\overline{CF+ZF}=1$', '$\\sqrt{x^2+1}$']) {
  const html = renderQuestionMarkdown(expression)
  assert.match(html, /katex-html/)
  assert.doesNotMatch(html, /katex-error/)
}
assert.match(descriptor.template!.content, /v-html="renderQuestionMarkdown\(option.text\)"/)
assert.doesNotMatch(descriptor.template!.content, /\{\{\s*option\.text\s*\}\}/)
assert.match(descriptor.template!.content, /submitOpenManualAnswer\(true\)/)
assert.match(descriptor.template!.content, /submitOpenManualAnswer\(false\)/)
console.log(
  '大题手动判定、线下作答、历史标识、异步串题隔离、选项公式渲染回归通过（无浏览器 / 无外部 AI）'
)
