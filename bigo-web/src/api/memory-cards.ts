import request from '@/utils/http'

export interface MemoryDraft {
  question: string
  answer: string
  topic: string
  nextReviewDate: string
  intervals: number[]
  retryDays: number
  revision: number
}

export interface MemoryCard extends MemoryDraft {
  id: number
  aiAnswer: boolean
  streak: number
  reviewCount: number
  lastReviewDate: string
  masteredAfter: number
}

export interface MemorySummary {
  today: string
  total: number
  due: number
  reviewedToday: number
  nextDate: string
}

export interface MemoryPage {
  items: MemoryCard[]
  matched: number
  summary: MemorySummary
}

const base = '/memory-cards'

export function fetchMemorySummary() {
  return request.get<MemorySummary>({ url: base + '/summary', showErrorMessage: false })
}

export function fetchMemoryCards(scope: 'due' | 'all', page = 1, search = '') {
  return request.get<MemoryPage>({
    url: base,
    params: { scope, page, search },
    showErrorMessage: false
  })
}

export function saveMemoryCard(draft: MemoryDraft, id?: number) {
  const config = {
    url: id ? `${base}/${id}` : base,
    params: draft,
    timeout: draft.answer.trim() ? 15000 : 105000,
    showErrorMessage: false
  }
  return id ? request.put<MemoryCard>(config) : request.post<MemoryCard>(config)
}

export function reviewMemoryCard(card: MemoryCard, mastered: boolean) {
  return request.post<MemoryCard>({
    url: `${base}/${card.id}/review`,
    params: { revision: card.revision, mastered },
    showErrorMessage: false
  })
}

export function deleteMemoryCard(card: MemoryCard) {
  return request.del<boolean>({
    url: `${base}/${card.id}`,
    params: { revision: card.revision },
    showErrorMessage: false
  })
}
