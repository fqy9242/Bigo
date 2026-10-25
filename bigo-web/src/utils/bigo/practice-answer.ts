export interface OpenSubQuestionLike {
  id?: string
  title?: string
}

export interface PracticeQuestionLike {
  type?: unknown
  questionType?: unknown
  subQuestions?: OpenSubQuestionLike[]
}

export interface OpenAnswerSlot {
  key: string
  label: string
  isSubQuestion: boolean
}

export interface PracticeAnswerState {
  // Choice labels in stored drafts always refer to the original option order.
  selectedOptions: string[]
  correctOptions: string[]
  blankAnswer: string
  openSubAnswers: Record<string, string>
  questionAnswered: boolean
  answerCorrect: boolean
  answerText: string
  answerAnalysis: string
  aiScore?: number
  aiFeedback: string
  aiContent: string
  aiError: string
}

export function createEmptyPracticeAnswerState(): PracticeAnswerState {
  return {
    selectedOptions: [],
    correctOptions: [],
    blankAnswer: '',
    openSubAnswers: {},
    questionAnswered: false,
    answerCorrect: false,
    answerText: '',
    answerAnalysis: '',
    aiScore: undefined,
    aiFeedback: '',
    aiContent: '',
    aiError: ''
  }
}

export function normalizeQuestionType(type: unknown): string {
  const value = String(type || '')
    .trim()
    .toLowerCase()
  if (!value) {
    return 'single'
  }
  if (['single', 'single_choice', 'single-choice', 'radio', '单选', '单选题'].includes(value)) {
    return 'single'
  }
  if (
    [
      'multi',
      'multiple',
      'multiple_choice',
      'multiple-choice',
      'checkbox',
      '多选',
      '多选题'
    ].includes(value)
  ) {
    return 'multi'
  }
  if (['judge', 'boolean', 'true_false', 'judgement', '判断', '判断题'].includes(value)) {
    return 'judge'
  }
  if (['blank', 'fill', 'fill_blank', 'fill-in-the-blank', '填空', '填空题'].includes(value)) {
    return 'blank'
  }
  if (
    [
      'open',
      'qa',
      'essay',
      'short_answer',
      'short-answer',
      '问答',
      '问答题',
      '开放题',
      '简答',
      '简答题'
    ].includes(value)
  ) {
    return 'open'
  }
  return value
}

export function normalizePracticeQuestionType(question: PracticeQuestionLike | undefined): string {
  return normalizeQuestionType(question?.type ?? question?.questionType)
}

export function isOpenQuestionType(type: unknown): boolean {
  return normalizeQuestionType(type) === 'open'
}

export function isChoiceQuestionType(type: unknown): boolean {
  const normalized = normalizeQuestionType(type)
  return normalized !== 'blank' && normalized !== 'open'
}

export function getOpenSubQuestions(
  question: PracticeQuestionLike | undefined
): OpenSubQuestionLike[] {
  if (normalizePracticeQuestionType(question) !== 'open') {
    return []
  }
  return Array.isArray(question?.subQuestions) ? question.subQuestions : []
}

export function getOpenAnswerSlots(question: PracticeQuestionLike | undefined): OpenAnswerSlot[] {
  if (normalizePracticeQuestionType(question) !== 'open') {
    return []
  }

  const subQuestions = getOpenSubQuestions(question)
  if (subQuestions.length === 0) {
    return [
      {
        key: 'main',
        label: '整题作答',
        isSubQuestion: false
      }
    ]
  }

  return subQuestions.map((item, index) => ({
    key: item.id || `sub-${index + 1}`,
    label: `问题 ${index + 1} 作答`,
    isSubQuestion: true
  }))
}

export function buildOpenUserAnswer(
  slots: OpenAnswerSlot[],
  answers: Record<string, string | undefined>
): string {
  return slots
    .map((slot, index) => {
      const answer = String(answers[slot.key] || '').trim()
      if (!answer) {
        return ''
      }
      if (!slot.isSubQuestion) {
        return answer
      }
      return `### 小问 ${index + 1}\n${answer}`
    })
    .filter(Boolean)
    .join('\n\n')
}
