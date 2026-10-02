import assert from 'node:assert/strict'
import {
  normalizeTranslationResult,
  parseDictionaryExplains,
  selectPrimaryTranslations
} from '../src/utils/bigo/translation'

const normalized = normalizeTranslationResult({
  sourceText: 'This is a sentence.',
  sourceLanguage: 'en',
  targetLanguage: 'zh-CHS',
  translations: ['这是一个句子'],
  explains: null,
  provider: 'youdao',
  providerAttribution: '翻译结果由有道智云提供'
})

assert.deepEqual(normalized.translations, ['这是一个句子'])
assert.deepEqual(normalized.explains, [])
assert.equal(normalized.phonetic, '')
assert.equal(normalized.usPhonetic, '')
assert.equal(normalized.ukPhonetic, '')
assert.deepEqual(normalizeTranslationResult(null).translations, [])
assert.deepEqual(normalizeTranslationResult(undefined).explains, [])

assert.deepEqual(parseDictionaryExplains(['v. 限制，约束；强迫，迫使', '常见限制']), [
  {
    raw: 'v. 限制，约束；强迫，迫使',
    partOfSpeech: 'v.',
    meaning: '限制，约束；强迫，迫使'
  },
  { raw: '常见限制', partOfSpeech: '', meaning: '常见限制' }
])
assert.deepEqual(selectPrimaryTranslations(['限制'], ['v. 限制，约束；强迫，迫使']), [])
assert.deepEqual(selectPrimaryTranslations(['约束条件'], []), ['约束条件'])

console.log('Bigo translation result normalization tests passed')
