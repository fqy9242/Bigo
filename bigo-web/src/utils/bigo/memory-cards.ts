import type { MemoryCard, MemoryDraft, MemorySummary } from '../../api/memory-cards'
import { addStudyDays, studyDay } from './study-plan'
import { renderQuestionMarkdown } from './markdown'

export const sampleCard = {
  topic: '高等数学',
  question: String.raw`$\cot x$ 的原函数是什么？`,
  answer: String.raw`$$\int \cot x\,dx=\ln|\sin x|+C$$
在 $\sin x \ne 0$ 的每个区间上成立。令 $u=\sin x$，就能化成 $\int \frac{1}{u}\,du$。`
}

export function memoryDraft(today: string, card?: MemoryCard): MemoryDraft {
  return {
    question: card?.question ?? '',
    answer: card?.answer ?? '',
    topic: card?.topic ?? '',
    nextReviewDate: card?.nextReviewDate ?? today,
    intervals: card ? [...card.intervals] : [3, 7, 14, 30],
    retryDays: card?.retryDays ?? 1,
    revision: card?.revision ?? 0
  }
}

export function parseMemoryIntervals(text: string, retryDays: number): number[] | null {
  if (!Number.isInteger(retryDays) || retryDays < 1) return null
  const values = text.trim().split(/[\s,，、]+/)
  if (values.length > 12 || values.some((value) => !/^\d+$/.test(value))) return null
  const gaps = values.map(Number)
  if (gaps.some((days, i) => days > 365 || days <= (i ? gaps[i - 1] : retryDays))) return null
  return gaps
}

export function memoryDraftError(draft: MemoryDraft, text: string) {
  if (!draft.question.trim()) return '先写下想记住的问题'
  if (studyDay(draft.nextReviewDate) === undefined) return '请选择复习日期'
  if (!parseMemoryIntervals(text, draft.retryDays))
    return '掌握间隔要长于未掌握间隔，填写 1 至 12 个递增的整数，最多 365 天。'
  return ''
}

export function reviewDateLabel(today: string, gap: number) {
  const day = addStudyDays(today, gap)
  const date =
    day.slice(0, 4) === today.slice(0, 4)
      ? day.slice(5).replace('-', '/')
      : day.replaceAll('-', '/')
  return `${gap === 1 ? '明天' : gap + ' 天后'} · ${date}`
}

export function memoryHomeText(summary?: MemorySummary) {
  if (!summary) return '先回想，再翻面核对'
  if (!summary.total) return '记下公式、单词或知识点'
  if (summary.due) return `今天还有 ${summary.due} 张待复习`
  return `下次复习 · ${summary.nextDate}`
}

export function memoryMarkup(text: string) {
  // A generated answer is text/math, not an instruction to fetch external media.
  return renderQuestionMarkdown(text.replace(/!\[([^\]]*)\]\([^)]+\)/g, '$1'))
}
