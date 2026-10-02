import assert from 'node:assert/strict'
import { normalizeTranslationResult } from '../src/utils/bigo/translation'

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

console.log('Bigo translation result normalization tests passed')
