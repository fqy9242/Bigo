export interface LatestRequestGuard {
  begin: () => number
  isLatest: (requestId: number) => boolean
}

export function createLatestRequestGuard(): LatestRequestGuard {
  let latestRequestId = 0

  return {
    begin: () => ++latestRequestId,
    isLatest: (requestId) => requestId === latestRequestId
  }
}
