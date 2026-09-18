const directPaperScanPath = '/paper/scan'
const directPaperDetailPattern = /^\/papers\/(BG[0-9A-F]{16})\/?$/i

export function resolveDirectPaperScanHash(
  pathname: string,
  search: string,
  hash: string
): string | undefined {
  if (hash) return undefined
  const detailMatch = pathname.match(directPaperDetailPattern)
  if (detailMatch) {
    return `/#/user-papers/code/${detailMatch[1].toUpperCase()}`
  }
  if (pathname !== directPaperScanPath) return undefined
  return `/#/paper/scan${search || ''}`
}

export function normalizeDirectPaperScanEntry(): void {
  if (typeof window === 'undefined') return
  const target = resolveDirectPaperScanHash(
    window.location.pathname,
    window.location.search,
    window.location.hash
  )
  if (target) {
    window.history.replaceState(window.history.state, '', target)
  }
}
