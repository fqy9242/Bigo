import { normalizePracticeQuestionType } from './practice-answer'

export interface PracticeQuestionDraft {
  title: string
  type: string
  chapter: string
  options: string[]
  answer: string
  analysis: string
  subQuestions: Api.Bigo.OpenSubQuestion[]
}

export function canEditPracticeBank(
  bank: Pick<Api.Bigo.BankDetail, 'id' | 'isOwner'> | undefined,
  bankId: number
): boolean {
  return bankId > 0 && bank?.id === bankId && bank.isOwner === true
}

export function createPracticeQuestionDraft(
  question: Api.Bigo.QuestionItem
): PracticeQuestionDraft {
  const type = normalizePracticeQuestionType(question)
  return {
    title: question.title,
    type,
    chapter: question.chapter || '',
    options:
      type === 'judge' && !question.options?.length
        ? ['正确', '错误']
        : [...(question.options || [])],
    answer: question.answer || '',
    analysis: question.analysis || '',
    subQuestions: (question.subQuestions || []).map((item) => ({ ...item }))
  }
}

export function buildPracticeQuestionUpdate(draft: PracticeQuestionDraft): PracticeQuestionDraft {
  const payload = {
    ...draft,
    title: draft.title.trim(),
    chapter: draft.chapter.trim(),
    answer: draft.answer.trim(),
    analysis: draft.analysis.trim(),
    options: draft.options.map((item) => item.trim()),
    subQuestions: draft.subQuestions.map((item) => ({
      ...item,
      title: item.title.trim(),
      answer: (item.answer || '').trim(),
      analysis: (item.analysis || '').trim()
    }))
  }
  if (!payload.title) throw new Error('题干不能为空')
  if (['single', 'multi', 'judge'].includes(payload.type)) {
    if (payload.options.length < 2 || payload.options.some((item) => !item)) {
      throw new Error('请填写完整选项，至少需要两个；选项顺序与题库原题一致')
    }
  } else {
    payload.options = []
  }
  if (payload.type !== 'open') payload.subQuestions = []
  if (payload.subQuestions.some((item) => !item.title)) throw new Error('小问题干不能为空')
  return payload
}

// Content edits invalidate only the active attempt, never saved answer records.
// Chapter/analysis-only changes can retain the current attempt and its drafts.
export function practiceQuestionGradingChanged(
  previous: Api.Bigo.QuestionItem,
  updated: Api.Bigo.QuestionItem
): boolean {
  const signature = (question: Api.Bigo.QuestionItem) =>
    JSON.stringify({
      title: question.title.trim(),
      type: normalizePracticeQuestionType(question),
      options: (question.options || []).map((option) => option.trim()),
      answer: (question.answer || '').trim(),
      subQuestions: (question.subQuestions || []).map((item) => ({
        id: item.id,
        title: item.title.trim(),
        answer: (item.answer || '').trim()
      }))
    })
  return signature(previous) !== signature(updated)
}

// Update only question content. The update API's legacy progress flags are not
// this user's attempt state and must not overwrite drafts or historical results.
export function mergePracticeQuestionEdit<T extends Api.Bigo.QuestionItem>(
  original: T,
  updated: Api.Bigo.QuestionItem
): T {
  return {
    ...original,
    title: updated.title,
    type: updated.type,
    chapter: updated.chapter,
    options: [...(updated.options || [])],
    answer: updated.answer || '',
    correctAnswer: updated.answer || '',
    analysis: updated.analysis || '',
    subQuestions: (updated.subQuestions || []).map((item) => ({ ...item })),
    aiExplanation: ''
  }
}

export function editedQuestionReference(question: Api.Bigo.QuestionItem): {
  answer: string
  analysis: string
} {
  const answers = [question.answer || '']
  const analyses = [question.analysis || '']
  if (normalizePracticeQuestionType(question) === 'open') {
    question.subQuestions?.forEach((item, index) => {
      if (item.answer?.trim()) answers.push(`小问 ${index + 1} 参考答案：${item.answer.trim()}`)
      if (item.analysis?.trim())
        analyses.push(`### 小问 ${index + 1} 解析\n${item.analysis.trim()}`)
    })
  }
  return {
    answer: answers.filter((item) => item.trim()).join('\n\n'),
    analysis: analyses.filter((item) => item.trim()).join('\n\n')
  }
}
