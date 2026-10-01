import assert from 'node:assert/strict'

import {
  adjustMarkdownLineIndent,
  continueMarkdownList,
  prefixMarkdownLines
} from '../src/utils/bigo/markdown-editor'
import { renderQuestionMarkdown } from '../src/utils/bigo/markdown'

assert.equal(
  renderQuestionMarkdown('- 一级\n  - 二级\n    1. 三级\n  - 二级之二\n- 一级之二'),
  '<ul><li>一级<ul><li>二级<ol><li>三级</li></ol></li><li>二级之二</li></ul></li><li>一级之二</li></ul>'
)

assert.equal(
  renderQuestionMarkdown('1. 准备\n  1. 阅读\n  2. 标记\n2. 复习'),
  '<ol><li>准备<ol><li>阅读</li><li>标记</li></ol></li><li>复习</li></ol>'
)

assert.equal(
  renderQuestionMarkdown('3. 第三项\n4. 第四项'),
  '<ol start="3"><li>第三项</li><li>第四项</li></ol>'
)

const prefixed = prefixMarkdownLines('第一行\n第二行', 0, 7, '- ')
assert.equal(prefixed.value, '- 第一行\n- 第二行')
assert.deepEqual([prefixed.selectionStart, prefixed.selectionEnd], [2, 11])

const indented = adjustMarkdownLineIndent('- 一级\n- 一级之二', 0, 11, false)
assert.equal(indented.value, '  - 一级\n  - 一级之二')
const outdented = adjustMarkdownLineIndent(
  indented.value,
  indented.selectionStart,
  indented.selectionEnd,
  true
)
assert.equal(outdented.value, '- 一级\n- 一级之二')

const unorderedContinuation = continueMarkdownList('- 项目', 4)
assert.equal(unorderedContinuation?.value, '- 项目\n- ')

const orderedContinuation = continueMarkdownList('3. 项目', 5)
assert.equal(orderedContinuation?.value, '3. 项目\n4. ')

const nestedExit = continueMarkdownList('  - ', 4)
assert.equal(nestedExit?.value, '- ')
const listExit = continueMarkdownList('- ', 2)
assert.equal(listExit?.value, '')

console.log('bigo markdown nested-list rendering and editing tests passed')
