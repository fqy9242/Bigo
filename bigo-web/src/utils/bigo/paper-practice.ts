import { blankAnswerSubmission } from './blank-answer'
import { buildOpenUserAnswer, normalizeQuestionType, type OpenAnswerSlot } from './practice-answer'

export type WrittenAnswerMode = 'paper' | 'online'

export function normalizeWrittenAnswerMode(value: unknown): WrittenAnswerMode {
  return value === 'online' ? 'online' : 'paper'
}

export function writtenAnswerModeKey(userId: unknown): string {
  return `bigo.practice.writtenAnswerMode:user=${Number(userId) || 0}`
}

export function isWrittenPracticeQuestion(type: unknown): boolean {
  return ['blank', 'open'].includes(normalizeQuestionType(type))
}

export function buildPaperPracticeAnswer(context: {
  questionType: unknown
  questionTitle: string
  blankAnswer: string
  openAnswerSlots: OpenAnswerSlot[]
  openSubAnswers: Record<string, string | undefined>
  previousAnswer?: string
}): string {
  if (!isWrittenPracticeQuestion(context.questionType)) return ''
  const typed =
    normalizeQuestionType(context.questionType) === 'blank'
      ? blankAnswerSubmission(context.blankAnswer, context.questionTitle).userAnswer
      : buildOpenUserAnswer(context.openAnswerSlots, context.openSubAnswers)
  if (typed.trim()) return typed
  const previous = String(context.previousAnswer || '').trim()
  // The server creates the new offline placeholder using the NEW verdict.
  // Carry forward real written/image answers, never an old "marked correct" label.
  return /^(?:线下|纸上)作答(?:（手动标记答(?:对|错)）)?$/.test(previous) ? '' : previous
}

export function mergePracticeAnswerRecords<T extends { id: number; questionId: number }>(
  current: T[],
  fetched: T[],
  questionId: number
): T[] {
  const records = new Map<number, T>()
  // A history GET started before a manual result may finish after it.
  // Merge immutable records without hiding the newer submission.
  for (const record of [...current, ...fetched]) {
    if (record.questionId === questionId) records.set(record.id, record)
  }
  return [...records.values()].sort((a, b) => b.id - a.id).slice(0, 20)
}
