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

export interface DictionaryEntry {
  raw: string
  partOfSpeech: string
  meaning: string
}

const partOfSpeechPattern =
  /^((?:vt|vi|adj|adv|prep|pron|conj|num|art|aux|modal|abbr|phr|int|det|n|v)\.)\s*(.+)$/i

export function parseDictionaryExplains(explains: string[]): DictionaryEntry[] {
  return explains.map((raw) => {
    const matched = raw.match(partOfSpeechPattern)
    return {
      raw,
      partOfSpeech: matched?.[1] || '',
      meaning: matched?.[2] || raw
    }
  })
}

export function selectPrimaryTranslations(translations: string[], explains: string[]): string[] {
  if (!explains.length) return translations
  return translations.filter(
    (translation) => !explains.some((explain) => explain.includes(translation))
  )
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
