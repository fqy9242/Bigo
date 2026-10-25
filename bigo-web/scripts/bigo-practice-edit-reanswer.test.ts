import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { parse } from '@vue/compiler-sfc'
import ts from 'typescript'
import { ref, computed } from 'vue'
import {
  normalizePracticeQuestionType,
  createEmptyPracticeAnswerState
} from '../src/utils/bigo/practice-answer'
import {
  canEditPracticeBank,
  mergePracticeQuestionEdit,
  editedQuestionReference,
  practiceQuestionGradingChanged
} from '../src/utils/bigo/practice-question-edit'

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
  assert.ok(expression, `missing page handler: ${name}`)
  const code = ts.transpileModule(
    `let timedQuestionId=0; const handler=${expression.getText(source)}`,
    {
      compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS }
    }
  ).outputText
  return new Function(...Object.keys(env), `${code}; return handler`)(...Object.values(env))
}

for (const mode of ['sequential', 'wrong']) {
  for (const shuffled of [true, false]) {
    const original = {
      id: 1305,
      title: '芯片首地址',
      type: 'single',
      options: ['0000H', '0600H', '0700H', '0800H'],
      answer: 'A',
      analysis: '旧解析',
      completed: true,
      correct: false,
      selectedOption: 'C',
      inWrongBook: true
    }
    const questions = ref<any[]>([{ ...original }])
    const currentQuestion = computed(() => questions.value[0])
    const posts: any[] = []
    const history = [{ id: 1, correct: false, correctAnswer: 'A', userAnswer: 'C' }]
    const env: Record<string, any> = {
      ref,
      computed,
      currentQuestion,
      questions,
      currentQuestionType: computed(() => normalizePracticeQuestionType(currentQuestion.value)),
      bankId: ref(7),
      practiceMode: ref(mode),
      shuffleOptions: ref(shuffled),
      randomSeed: 1,
      optionOrderCache: ref({ '7:1305:4': [3, 0, 1, 2], '7:1305:wrong:4': [3, 0, 1, 2] }),
      allQuestions: ref([{ ...original }]),
      dailyAssignmentQuestions: ref([]),
      bankDetail: ref({ id: 7, isOwner: true, questions: [{ ...original }] }),
      ...Object.fromEntries(
        Object.entries(createEmptyPracticeAnswerState()).map(([key, value]) => [key, ref(value)])
      ),
      answerStateCache: ref({
        '7:1305': {
          ...createEmptyPracticeAnswerState(),
          questionAnswered: true,
          answerCorrect: false,
          selectedOptions: ['C'],
          correctOptions: ['A']
        },
        '7:1305:wrong': {
          ...createEmptyPracticeAnswerState(),
          questionAnswered: true,
          answerCorrect: false,
          selectedOptions: ['C'],
          correctOptions: ['A']
        }
      }),
      questionAnswered: ref(true),
      answerCorrect: ref(false),
      selectedOptions: ref([shuffled ? 'D' : 'C']),
      correctOptions: ref([shuffled ? 'B' : 'A']),
      answering: ref(false),
      memorizeMode: ref(false),
      submitError: ref(''),
      resettingPracticeSession: ref(false),
      answerRecords: ref([...history]),
      answerHistoryExpanded: ref(['records']),
      autoNextOnCorrect: ref(false),
      normalizePracticeQuestionType,
      canEditPracticeBank,
      mergePracticeQuestionEdit,
      editedQuestionReference,
      practiceQuestionGradingChanged,
      createEmptyPracticeAnswerState,
      isBlankQuestion: (type: string) => type === 'blank',
      isOpenQuestion: (type: string) => type === 'open',
      isJudgeQuestion: (type: string) => type === 'judge',
      isMultiChoice: (type: string) => type === 'multi',
      isChoiceQuestion: (type: string) => ['single', 'multi', 'judge'].includes(type),
      clearAutoNextTimer: () => undefined,
      pauseQuestionTimer: () => undefined,
      resetQuestionTimer: () => undefined,
      persistCurrentPracticePosition: () => undefined,
      currentQuestionDurationSeconds: () => 1,
      ElMessage: { success: () => undefined, warning: () => undefined },
      fetchSubmitQuestion: async (
        bank: number,
        question: number,
        payload: { selectedOption: string }
      ) => {
        posts.push({ bank, question, ...payload })
        // Simulate the server's authoritative, freshly saved original answer.
        const correct = payload.selectedOption === 'D'
        return {
          correct,
          correctAnswer: 'D',
          selectedOption: payload.selectedOption,
          inWrongBook: !correct,
          record: { id: 2, correct, correctAnswer: 'D', userAnswer: payload.selectedOption }
        }
      },
      updateLocalQuestionResult: (_id: number, result: any) => {
        questions.value = questions.value.map((q) => ({ ...q, ...result, completed: true }))
      },
      loadQuestionAnswerRecords: () => undefined
    }
    for (const name of [
      'optionLabel',
      'labelIndex',
      'normalizeOptionText',
      'extractEffectiveOptions',
      'stableStringHash',
      'shuffleOrder',
      'questionStateKey',
      'optionOrderFor',
      'normalizedOptions',
      'displayLabelToOriginalLabel',
      'originalLabelToDisplayLabel',
      'displayLabelsToOriginalLabels',
      'originalLabelsToDisplayLabels',
      'parseOptionLabels',
      'resolveChoiceAnswerLabels',
      'joinOptionLabels',
      'buildCorrectAnswerText',
      'resetQuestionState',
      'captureQuestionState',
      'hasQuestionStateContent',
      'saveCurrentQuestionState',
      'buildCompletedQuestionState',
      'restoreQuestionState',
      'restoreCurrentQuestionState',
      'retryCurrentQuestion',
      'applyEditedPracticeQuestion',
      'submitAnswer',
      'onChoiceOptionClick'
    ])
      env[name] = actual(name, env)

    const updated = { ...original, answer: 'D', analysis: '修正后解析', completed: false }
    env.applyEditedPracticeQuestion(updated, 7)
    assert.equal(
      env.questionAnswered.value,
      false,
      `${mode}/${shuffled}: 编辑答案后不应锁定在旧的错误结果`
    )
    assert.deepEqual(env.selectedOptions.value, [])
    assert.equal(env.answerStateCache.value['7:1305'].questionAnswered, false)
    assert.equal(env.answerStateCache.value['7:1305:wrong'].questionAnswered, false)
    env.restoreCurrentQuestionState()
    assert.equal(env.questionAnswered.value, false, '返回题目也不能恢复旧判分')
    assert.equal(currentQuestion.value.completed, true, '不得清除服务器中的历史作答进度')
    assert.deepEqual(env.answerRecords.value, history, '编辑不得改写历史作答或伪造新记录')
    assert.equal(posts.length, 0, '保存修改不应自动提交一份答案')
    const correctDisplay = shuffled ? 'A' : 'D'
    assert.equal(
      env.normalizedOptions.value.find((option: any) => option.label === correctDisplay).text,
      '0800H'
    )
    await env.onChoiceOptionClick(correctDisplay)
    assert.equal(posts.length, 1)
    assert.equal(posts[0].selectedOption, 'D', '应提交原始字母，而非打乱后的显示字母')
    assert.equal(env.answerCorrect.value, true)
    assert.deepEqual(env.correctOptions.value, [correctDisplay])
    assert.match(env.answerText.value, /0800H/)
    assert.equal(
      env.answerRecords.value.find((record: any) => record.id === 1).correct,
      false,
      '新判分不能覆盖旧记录'
    )
    assert.equal(env.answerRecords.value[0].correct, true)
    env.applyEditedPracticeQuestion({ ...updated, analysis: '只改解析' }, 7)
    assert.equal(env.questionAnswered.value, true, '只改解析不应清空本次答案')
    assert.equal(posts.length, 1)
    console.log(`PASS 修改答案→重新作答→最新判分 (${mode}, shuffle=${shuffled})`)
  }
}
console.log('编辑后重答真实处理链、打乱映射、历史隔离回归通过')
