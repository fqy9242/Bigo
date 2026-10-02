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

const headerActionsStyles = headerSource.slice(
  headerSource.indexOf('.header-actions {'),
  headerSource.indexOf('.question-search-button {')
)
assert.match(headerActionsStyles, /width:\s*100%/)
assert.match(headerActionsStyles, /justify-content:\s*flex-end/)
assert.match(headerActionsStyles, /overflow:\s*hidden/)
assert.doesNotMatch(headerActionsStyles, /justify-self:\s*end/)

assert.match(headerSource, /@media screen and \(width <= 1600px\)/)
assert.match(
  headerSource,
  /\.header-actions\s+\.question-search-button\s*\{[^}]*display:\s*flex\s*!important/s
)
assert.match(headerSource, /\.header-question-search\s*\{[^}]*display:\s*none\s*!important/s)
assert.match(
  headerSource,
  /\.header-actions\s+:deep\(\.translator-trigger span\)\s*\{[^}]*display:\s*none/s
)
assert.match(clockSource, /@media \(max-width:\s*1600px\)\s*\{[^}]*\.clock-date/s)

assert.match(headerSource, /class="[^"]*header-question-search[^"]*"/)
assert.match(headerSource, /v-model="questionSearchKeyword"/)
assert.match(headerSource, /@submit\.prevent="submitQuestionSearch"/)
assert.match(headerSource, /query:\s*\{\s*q:/)

console.log('Bigo header utility layout tests passed')
