export const NOTE_PAPER_WIDTH_MINIMUM = 680
export const NOTE_PAPER_WIDTH_MAXIMUM = 1440
export const NOTE_PAPER_WIDTH_DEFAULT = 1080

export interface HorizontalContentBounds {
  left: number
  width: number
}

export function parseStoredLayoutDimension(rawValue: string | null, fallback: number): number {
  if (rawValue === null || rawValue.trim() === '') return fallback
  const value = Number(rawValue)
  return Number.isFinite(value) ? value : fallback
}

export function clampNotePaperWidth(value: number, availableWidth: number): number {
  const safeAvailableWidth = Number.isFinite(availableWidth)
    ? Math.max(0, availableWidth)
    : NOTE_PAPER_WIDTH_DEFAULT
  const maximum = Math.min(NOTE_PAPER_WIDTH_MAXIMUM, safeAvailableWidth)
  const minimum = Math.min(NOTE_PAPER_WIDTH_MINIMUM, maximum)
  const preferred = Number.isFinite(value) ? value : NOTE_PAPER_WIDTH_DEFAULT

  return Math.min(maximum, Math.max(minimum, preferred))
}

export function notePaperWidthFromPointer(
  clientX: number,
  bounds: HorizontalContentBounds
): number {
  const center = bounds.left + bounds.width / 2
  const symmetricWidth = Math.max(0, (clientX - center) * 2)
  return clampNotePaperWidth(symmetricWidth, bounds.width)
}
