import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'

const headerSource = readFileSync(
  new URL('../src/components/core/layouts/art-header-bar/index.vue', import.meta.url),
  'utf8'
)
const clockSource = readFileSync(
  new URL('../src/components/business/bigo-calm-clock/index.vue', import.meta.url),
  'utf8'
)

assert.match(headerSource, /class="[^"]*header-main[^"]*"/)
assert.match(headerSource, /grid-template-columns:\s*minmax\(0, 1fr\) auto minmax\(0, 1fr\)/)

const leadingIndex = headerSource.indexOf('class="header-leading')
const clockIndex = headerSource.indexOf('<BigoCalmClock')
const actionsIndex = headerSource.indexOf('class="header-actions')
assert.ok(leadingIndex >= 0 && leadingIndex < clockIndex && clockIndex < actionsIndex)

const desktopClockStyles = clockSource.slice(
  clockSource.indexOf('.calm-clock {'),
  clockSource.indexOf('@media (max-width: 640px)')
)
assert.doesNotMatch(desktopClockStyles, /position:\s*absolute/)
assert.doesNotMatch(desktopClockStyles, /transform:\s*translate\(-50%,\s*-50%\)/)

assert.match(headerSource, /class="[^"]*header-question-search[^"]*"/)
assert.match(headerSource, /v-model="questionSearchKeyword"/)
assert.match(headerSource, /@submit\.prevent="submitQuestionSearch"/)
assert.match(headerSource, /query:\s*\{\s*q:/)

console.log('Bigo header utility layout tests passed')
