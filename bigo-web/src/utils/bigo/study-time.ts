export const STUDY_TIME_RECORDED_EVENT = 'bigo:study-time-recorded'

export function formatStudyDuration(seconds: number): string {
  const normalized = Math.max(0, Math.floor(Number(seconds) || 0))
  if (normalized < 60) return normalized > 0 ? '不足 1 分钟' : '0 分钟'

  const hours = Math.floor(normalized / 3600)
  const minutes = Math.floor((normalized % 3600) / 60)
  if (hours === 0) return `${minutes} 分钟`
  return minutes > 0 ? `${hours} 小时 ${minutes} 分钟` : `${hours} 小时`
}

export function isStudyRouteName(routeName: unknown): boolean {
  const name = String(routeName || '')
  return name.startsWith('User') || name === 'PaperScan'
}
