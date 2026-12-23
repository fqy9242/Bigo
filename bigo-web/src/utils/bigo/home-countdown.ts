const DAY = 86400000
export const defaultCountdownQuotes = [
  '把今天能做的事，认真做好。',
  '进步不必很快，但可以一直向前。',
  '允许休息，也记得重新出发。',
  '每一次认真投入，都在让你更靠近目标。'
]

function calendarDay(value: string): number | undefined {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value)
  if (!match) return undefined
  const year = Number(match[1]),
    month = Number(match[2]),
    date = Number(match[3])
  if (year < 1900) return undefined
  const time = Date.UTC(year, month - 1, date)
  const parsed = new Date(time)
  return parsed.getUTCFullYear() === year &&
    parsed.getUTCMonth() === month - 1 &&
    parsed.getUTCDate() === date
    ? time
    : undefined
}

export function beijingDate(now: Date): string {
  if (!Number.isFinite(now.getTime())) return ''
  const parts = new Intl.DateTimeFormat('en', {
    timeZone: 'Asia/Shanghai',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit'
  }).formatToParts(now)
  const value = (type: string) => parts.find((part) => part.type === type)?.value || ''
  return `${value('year')}-${value('month')}-${value('day')}`
}

export function countdownState(
  targetDate: string,
  now: Date
): { status: 'unset' | 'future' | 'today' | 'past'; days: number; dateLabel: string } {
  const target = calendarDay(String(targetDate || '')),
    today = calendarDay(beijingDate(now))
  if (target === undefined || today === undefined)
    return { status: 'unset', days: 0, dateLabel: '' }
  const days = Math.round((target - today) / DAY)
  const [year, month, date] = targetDate.split('-').map(Number)
  return {
    status: days > 0 ? 'future' : days < 0 ? 'past' : 'today',
    days: Math.abs(days),
    dateLabel: `${year}年${month}月${date}日`
  }
}

export function countdownQuote(quotes: string[], now: Date): string {
  const items = (quotes || []).map((quote) => quote.trim()).filter(Boolean)
  const choices = items.length ? items : defaultCountdownQuotes
  const day = calendarDay(beijingDate(now)) ?? 0
  return choices[((Math.floor(day / DAY) % choices.length) + choices.length) % choices.length]
}

export function countdownRefreshDelay(now: Date): number {
  const today = calendarDay(beijingDate(now))
  if (today === undefined) return 60000
  // Local-only refresh. The next tick also lands immediately after Beijing midnight.
  return Math.max(100, Math.min(60000, today + DAY - 8 * 3600000 - now.getTime() + 100))
}

export function validateCountdownDraft(draft: {
  enabled: boolean
  title: string
  targetDate: string
  quotes: string[]
}): string {
  if (draft.enabled && !draft.title.trim()) return '请输入目标名称'
  if (Array.from(draft.title.trim()).length > 60) return '目标名称不能超过60个字符'
  if (draft.enabled && !draft.targetDate) return '请选择目标日期'
  if (draft.targetDate && calendarDay(draft.targetDate) === undefined) return '请选择有效的目标日期'
  if (draft.quotes.length > 12) return '最多设置12条激励语'
  if (draft.quotes.some((quote) => Array.from(quote.trim()).length > 160))
    return '每条激励语不能超过160个字符'
  return ''
}
