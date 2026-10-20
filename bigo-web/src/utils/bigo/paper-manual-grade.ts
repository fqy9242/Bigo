export type PaperManualVerdicts = Record<number, boolean | undefined>

export function manualPaperProgress(
  questions: Pick<Api.Bigo.ManualPaperQuestion, 'id' | 'maxScore'>[],
  verdicts: PaperManualVerdicts
) {
  let correct = 0
  let wrong = 0
  let score = 0
  for (const question of questions) {
    if (verdicts[question.id] === true) {
      correct++
      score += question.maxScore
    } else if (verdicts[question.id] === false) wrong++
  }
  return {
    correct,
    wrong,
    remaining: questions.length - correct - wrong,
    score: Math.round(score * 100) / 100
  }
}

export function buildManualPaperPayload(
  form: Api.Bigo.ManualPaperGradeForm,
  verdicts: PaperManualVerdicts,
  requestKey: string
): Api.Bigo.ManualPaperGradePayload {
  if (!form.questions.length || manualPaperProgress(form.questions, verdicts).remaining) {
    throw new Error('请逐题标记做对或做错，未标记的题不会自动按答错处理')
  }
  return {
    baseGradeId: form.baseGradeId,
    requestKey,
    items: form.questions.map((question) => ({
      questionId: question.id,
      correct: verdicts[question.id] === true
    }))
  }
}
