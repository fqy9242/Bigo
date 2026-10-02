import assert from 'node:assert/strict'
import {
  buildPracticeResumeQuery,
  buildPracticeModeQuery,
  buildPracticeBankSessionKey,
  clearPracticeBankSessions,
  mergePracticeQuestionQuery,
  pickSavedPracticeQuestionId,
  readPracticeBankQuestionId,
  readPracticeSessionQuestionId,
  resolvePracticePosition,
  writePracticeBankQuestionId,
  writePracticeSessionQuestionId
} from '../src/utils/bigo/practice-session'

class MemoryStorage implements Storage {
  private readonly values = new Map<string, string>()

  get length(): number {
    return this.values.size
  }

  clear(): void {
    this.values.clear()
  }

  getItem(key: string): string | null {
    return this.values.get(key) ?? null
  }

  key(index: number): string | null {
    return Array.from(this.values.keys())[index] ?? null
  }

  removeItem(key: string): void {
    this.values.delete(key)
  }

  setItem(key: string, value: string): void {
    this.values.set(key, value)
  }
}

const questions = [
  { id: 11, completed: true },
  { id: 12, completed: false },
  { id: 13, completed: false }
]

const explicitPosition = resolvePracticePosition({
  questions,
  explicitQuestionId: 13,
  savedQuestionId: 12,
  allowCompletedPractice: false
})

assert.deepEqual(explicitPosition, {
  index: 2,
  questionId: 13,
  source: 'query',
  shouldSyncQuery: false
})

const savedPosition = resolvePracticePosition({
  questions,
  savedQuestionId: 12,
  allowCompletedPractice: false
})

assert.deepEqual(savedPosition, {
  index: 1,
  questionId: 12,
  source: 'saved',
  shouldSyncQuery: true
})

const fallbackPosition = resolvePracticePosition({
  questions,
  explicitQuestionId: 999,
  savedQuestionId: 998,
  allowCompletedPractice: false
})

assert.deepEqual(fallbackPosition, {
  index: 1,
  questionId: 12,
  source: 'default',
  shouldSyncQuery: true
})

const storage = new MemoryStorage()
const userOneScope = { userId: 1, bankId: 8, mode: 'sequential' }
const userTwoScope = { userId: 2, bankId: 8, mode: 'sequential' }
writePracticeSessionQuestionId(storage, userOneScope, 12)
writePracticeSessionQuestionId(storage, userTwoScope, 13)

assert.equal(readPracticeSessionQuestionId(storage, userOneScope), 12)
assert.equal(readPracticeSessionQuestionId(storage, userTwoScope), 13)

assert.equal(buildPracticeBankSessionKey(1, 8), 'bigo.practice.last-position.v1:user=1:bank=8')
writePracticeBankQuestionId(storage, 1, 8, 13)
assert.equal(readPracticeBankQuestionId(storage, 1, 8), 13)
assert.deepEqual(buildPracticeResumeQuery(storage, 1, 8), {
  mode: 'sequential',
  questionId: '13'
})
assert.deepEqual(buildPracticeResumeQuery(storage, 1, 99), { mode: 'sequential' })
assert.equal(pickSavedPracticeQuestionId(questions, 999, 13), 13)
assert.equal(pickSavedPracticeQuestionId(questions, 12, 13), 12)

assert.deepEqual(
  mergePracticeQuestionQuery(
    {
      mode: 'daily',
      type: 'single',
      chapter: '第一章',
      dailyAssignmentId: '25',
      dailyQuestionIds: '11,12,13'
    },
    13
  ),
  {
    mode: 'daily',
    type: 'single',
    chapter: '第一章',
    dailyAssignmentId: '25',
    dailyQuestionIds: '11,12,13',
    questionId: '13'
  }
)

assert.deepEqual(
  buildPracticeModeQuery(
    {
      mode: 'daily',
      type: 'single',
      chapter: '旧章节',
      dailyAssignmentId: '25',
      dailyQuestionIds: '11,12,13',
      questionId: '13'
    },
    { mode: 'chapter', chapter: '第二章', questionId: 12 }
  ),
  {
    mode: 'chapter',
    chapter: '第二章',
    questionId: '12'
  }
)

const chapterScope = { ...userOneScope, mode: 'chapter', chapter: '第二章' }
const dailyScope = { ...userOneScope, mode: 'daily', dailyAssignmentId: 25 }
const otherBankScope = { ...userOneScope, bankId: 9 }
writePracticeSessionQuestionId(storage, chapterScope, 21)
writePracticeSessionQuestionId(storage, dailyScope, 22)
writePracticeSessionQuestionId(storage, otherBankScope, 31)
assert.equal(readPracticeSessionQuestionId(storage, userOneScope), 12)
assert.equal(readPracticeSessionQuestionId(storage, chapterScope), 21)
assert.equal(readPracticeSessionQuestionId(storage, dailyScope), 22)
clearPracticeBankSessions(storage, 1, 8)

assert.equal(readPracticeSessionQuestionId(storage, userOneScope), undefined)
assert.equal(readPracticeSessionQuestionId(storage, chapterScope), undefined)
assert.equal(readPracticeSessionQuestionId(storage, dailyScope), undefined)
assert.equal(readPracticeBankQuestionId(storage, 1, 8), undefined)
assert.equal(readPracticeSessionQuestionId(storage, userTwoScope), 13)
assert.equal(readPracticeSessionQuestionId(storage, otherBankScope), 31)

console.log('Bigo practice session tests passed')
