import type { LocationQueryRaw } from 'vue-router'

export interface PracticePositionQuestion {
  id?: number
  completed?: boolean
}

export interface ResolvePracticePositionOptions {
  questions: PracticePositionQuestion[]
  explicitQuestionId?: number
  savedQuestionId?: number
  allowCompletedPractice: boolean
}

export interface ResolvedPracticePosition {
  index: number
  questionId?: number
  source: 'query' | 'saved' | 'default'
  shouldSyncQuery: boolean
}

export interface PracticeSessionScope {
  userId: number | string
  bankId: number
  mode: string
  type?: string
  chapter?: string
  dailyAssignmentId?: number | string
}

const PRACTICE_SESSION_PREFIX = 'bigo.practice.position.v1'
const PRACTICE_BANK_POSITION_PREFIX = 'bigo.practice.last-position.v1'

function normalizeScopePart(value: unknown): string {
  return encodeURIComponent(String(value ?? '').trim())
}

export function buildPracticeSessionKey(scope: PracticeSessionScope): string {
  const userId = Number(scope.userId)
  const bankId = Number(scope.bankId)
  if (!Number.isInteger(userId) || userId <= 0 || !Number.isInteger(bankId) || bankId <= 0) {
    return ''
  }

  return [
    PRACTICE_SESSION_PREFIX,
    `user=${userId}`,
    `bank=${bankId}`,
    `mode=${normalizeScopePart(scope.mode || 'sequential')}`,
    `type=${normalizeScopePart(scope.type)}`,
    `chapter=${normalizeScopePart(scope.chapter)}`,
    `daily=${normalizeScopePart(scope.dailyAssignmentId)}`
  ].join(':')
}

export function buildPracticeBankSessionKey(userId: number | string, bankId: number): string {
  const normalizedUserId = Number(userId)
  const normalizedBankId = Number(bankId)
  if (
    !Number.isInteger(normalizedUserId) ||
    normalizedUserId <= 0 ||
    !Number.isInteger(normalizedBankId) ||
    normalizedBankId <= 0
  ) {
    return ''
  }
  return `${PRACTICE_BANK_POSITION_PREFIX}:user=${normalizedUserId}:bank=${normalizedBankId}`
}

export function readPracticeBankQuestionId(
  storage: Pick<Storage, 'getItem'>,
  userId: number | string,
  bankId: number
): number | undefined {
  const key = buildPracticeBankSessionKey(userId, bankId)
  if (!key) return undefined
  try {
    const questionId = Number(storage.getItem(key) || 0)
    return Number.isInteger(questionId) && questionId > 0 ? questionId : undefined
  } catch {
    return undefined
  }
}

export function buildPracticeResumeQuery(
  storage: Pick<Storage, 'getItem'> | undefined,
  userId: number | string,
  bankId: number
): LocationQueryRaw {
  const questionId = storage ? readPracticeBankQuestionId(storage, userId, bankId) : undefined
  return {
    mode: 'sequential',
    ...(questionId ? { questionId: String(questionId) } : {})
  }
}

export function writePracticeBankQuestionId(
  storage: Pick<Storage, 'setItem' | 'removeItem'>,
  userId: number | string,
  bankId: number,
  questionId?: number
): void {
  const key = buildPracticeBankSessionKey(userId, bankId)
  if (!key) return
  try {
    if (!Number.isInteger(questionId) || Number(questionId) <= 0) {
      storage.removeItem(key)
      return
    }
    storage.setItem(key, String(questionId))
  } catch {
    // URL state remains available when browser storage is restricted.
  }
}

export function pickSavedPracticeQuestionId(
  questions: PracticePositionQuestion[],
  ...candidates: Array<number | undefined>
): number | undefined {
  return candidates.find(
    (candidate) =>
      Number.isInteger(candidate) &&
      Number(candidate) > 0 &&
      questions.some((question) => Number(question.id) === candidate)
  )
}

export function readPracticeSessionQuestionId(
  storage: Pick<Storage, 'getItem'>,
  scope: PracticeSessionScope
): number | undefined {
  const key = buildPracticeSessionKey(scope)
  if (!key) return undefined

  try {
    const questionId = Number(storage.getItem(key) || 0)
    return Number.isInteger(questionId) && questionId > 0 ? questionId : undefined
  } catch {
    return undefined
  }
}

export function writePracticeSessionQuestionId(
  storage: Pick<Storage, 'setItem' | 'removeItem'>,
  scope: PracticeSessionScope,
  questionId?: number
): void {
  const key = buildPracticeSessionKey(scope)
  if (!key) return

  try {
    if (!Number.isInteger(questionId) || Number(questionId) <= 0) {
      storage.removeItem(key)
      return
    }
    storage.setItem(key, String(questionId))
  } catch {
    // Storage may be unavailable in privacy mode; URL state still keeps the position recoverable.
  }
}

export function mergePracticeQuestionQuery<T extends Record<string, unknown>>(
  query: T,
  questionId: number
): T & { questionId: string } {
  return {
    ...query,
    questionId: String(questionId)
  }
}

export interface BuildPracticeModeQueryOptions {
  mode: string
  type?: string
  chapter?: string
  questionId?: number
}

export function buildPracticeModeQuery(
  query: LocationQueryRaw,
  options: BuildPracticeModeQueryOptions
): LocationQueryRaw {
  const next: LocationQueryRaw = { ...query, mode: options.mode }
  delete next.type
  delete next.chapter

  if (options.mode === 'type' && options.type) next.type = options.type
  if (options.mode === 'chapter' && options.chapter) next.chapter = options.chapter

  if (options.mode !== 'daily') {
    delete next.dailyAssignmentId
    delete next.dailyQuestionIds
  }

  if (Number.isInteger(options.questionId) && Number(options.questionId) > 0) {
    next.questionId = String(options.questionId)
  } else {
    delete next.questionId
  }
  return next
}

export function clearPracticeBankSessions(
  storage: Pick<Storage, 'length' | 'key' | 'removeItem'>,
  userId: number | string,
  bankId: number
): void {
  const normalizedUserId = Number(userId)
  const normalizedBankId = Number(bankId)
  if (
    !Number.isInteger(normalizedUserId) ||
    normalizedUserId <= 0 ||
    !Number.isInteger(normalizedBankId) ||
    normalizedBankId <= 0
  ) {
    return
  }

  const prefix = `${PRACTICE_SESSION_PREFIX}:user=${normalizedUserId}:bank=${normalizedBankId}:`
  const bankPositionKey = buildPracticeBankSessionKey(normalizedUserId, normalizedBankId)
  try {
    const keys: string[] = []
    for (let index = 0; index < storage.length; index += 1) {
      const key = storage.key(index)
      if (key?.startsWith(prefix)) keys.push(key)
    }
    keys.forEach((key) => storage.removeItem(key))
    if (bankPositionKey) storage.removeItem(bankPositionKey)
  } catch {
    // Ignore unavailable storage; reset still clears server-side practice progress.
  }
}

function validQuestionIndex(questions: PracticePositionQuestion[], questionId?: number): number {
  if (!Number.isInteger(questionId) || Number(questionId) <= 0) {
    return -1
  }
  return questions.findIndex((question) => Number(question.id) === questionId)
}

export function resolvePracticePosition(
  options: ResolvePracticePositionOptions
): ResolvedPracticePosition {
  const explicitIndex = validQuestionIndex(options.questions, options.explicitQuestionId)
  if (explicitIndex >= 0) {
    return {
      index: explicitIndex,
      questionId: Number(options.questions[explicitIndex].id),
      source: 'query',
      shouldSyncQuery: false
    }
  }

  const savedIndex = validQuestionIndex(options.questions, options.savedQuestionId)
  if (savedIndex >= 0) {
    return {
      index: savedIndex,
      questionId: Number(options.questions[savedIndex].id),
      source: 'saved',
      shouldSyncQuery:
        Number(options.explicitQuestionId || 0) !== Number(options.questions[savedIndex].id)
    }
  }

  const incompleteIndex = options.allowCompletedPractice
    ? -1
    : options.questions.findIndex((question) => question.completed !== true)
  const fallbackIndex = incompleteIndex >= 0 ? incompleteIndex : 0
  const fallbackQuestionId = options.questions[fallbackIndex]?.id

  return {
    index: fallbackIndex,
    questionId: fallbackQuestionId,
    source: 'default',
    shouldSyncQuery: Number(options.explicitQuestionId || 0) !== Number(fallbackQuestionId || 0)
  }
}
