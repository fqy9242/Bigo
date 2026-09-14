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
