const directPaperScanPath = '/paper/scan'

export function resolveDirectPaperScanHash(
  pathname: string,
  search: string,
  hash: string
): string | undefined {
  if (pathname !== directPaperScanPath || hash.startsWith('#/paper/scan')) {
    return undefined
  }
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
