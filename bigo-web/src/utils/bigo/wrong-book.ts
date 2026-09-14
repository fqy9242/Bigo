type WrongBookItemCollections = {
  options?: unknown
  imageUrls?: unknown
}

function normalizeStringArray(value: unknown): string[] {
  return Array.isArray(value)
    ? value.filter((item): item is string => typeof item === 'string')
    : []
}

export function normalizeWrongBookItem<T extends WrongBookItemCollections>(
  item: T
): T & { options: string[]; imageUrls: string[] } {
  return {
    ...item,
    options: normalizeStringArray(item.options),
    imageUrls: normalizeStringArray(item.imageUrls)
  }
}

export function buildPaperDownloadFilename(
  baseName: string,
  paperCode: string,
  generatedAt: Date = new Date()
): string {
  const safeBase = String(baseName || '试卷')
    .replace(/[\\/:*?"<>|]/g, '_')
    .replace(/\s+/g, ' ')
    .trim()
    .slice(0, 80)
  const pad = (value: number) => String(value).padStart(2, '0')
  const timestamp = `${generatedAt.getFullYear()}${pad(generatedAt.getMonth() + 1)}${pad(generatedAt.getDate())}-${pad(generatedAt.getHours())}${pad(generatedAt.getMinutes())}${pad(generatedAt.getSeconds())}`
  const safeCode = String(paperCode || '').replace(/[^a-zA-Z0-9_-]/g, '')
  return `${safeBase || '试卷'}-${timestamp}${safeCode ? `-${safeCode}` : ''}.pdf`
}
