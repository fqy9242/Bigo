type TranslationResultInput = Omit<
  Partial<Api.Bigo.TranslationResult>,
  'translations' | 'explains'
> & {
  translations?: unknown
  explains?: unknown
}

function normalizeStringList(value: unknown): string[] {
  if (!Array.isArray(value)) return []
  return value.map((item) => String(item || '').trim()).filter(Boolean)
}

/** Keep incomplete dictionary responses safe for all translation UI consumers. */
export function normalizeTranslationResult(
  value: TranslationResultInput | null | undefined
): Api.Bigo.TranslationResult {
  const result = value || {}
  return {
    sourceText: String(result.sourceText || ''),
    sourceLanguage: String(result.sourceLanguage || 'auto'),
    targetLanguage: String(result.targetLanguage || ''),
    translations: normalizeStringList(result.translations),
    phonetic: String(result.phonetic || ''),
    usPhonetic: String(result.usPhonetic || ''),
    ukPhonetic: String(result.ukPhonetic || ''),
    explains: normalizeStringList(result.explains),
    provider: 'youdao',
    providerAttribution: String(result.providerAttribution || '翻译结果由有道智云提供')
  }
}
