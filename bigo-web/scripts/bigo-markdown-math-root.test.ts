import assert from 'node:assert/strict'

import { renderQuestionMarkdown } from '../src/utils/bigo/markdown'

const samples = [
  '$\\sqrt{x}$',
  '\\(\\sqrt{x^2 + 1}\\)',
  '$$\\sqrt{\\frac{a}{b}}$$',
  '$$\n\\sqrt{\n  x^2 + y^2\n}\n$$'
]

for (const sample of samples) {
  const html = renderQuestionMarkdown(sample)
  assert.match(html, /<span class="katex(?:-display)?"/)
  assert.match(html, /<svg[\s\S]*?<path d="[^"]+"\/>/)
  assert.doesNotMatch(
    html,
    /<path d="[^"]*<br>/,
    `KaTeX SVG path data must not be changed by Markdown line-break rendering: ${sample}`
  )
}

const multiline = renderQuestionMarkdown('第一行\n第二行')
assert.match(multiline, /第一行<br>第二行/)

console.log('bigo markdown square-root rendering tests passed')
