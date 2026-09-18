import assert from 'node:assert/strict'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import * as sass from 'sass'

const projectRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const stylesheetPath = path.join(projectRoot, 'src/assets/styles/core/md.scss')
const css = sass.compile(stylesheetPath, { style: 'expanded' }).css

function declarationBlock(selector: string): string {
  const escapedSelector = selector.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  const matches = Array.from(css.matchAll(new RegExp(`${escapedSelector}\\s*\\{([^}]*)\\}`, 'g')))
  assert.ok(matches.length > 0, `缺少代码块样式：${selector}`)
  return matches.map((match) => match[1]).join('\n')
}

const highlightedCode = declarationBlock('.markdown-body pre code.hljs')
assert.match(highlightedCode, /color:\s*#abb2bf/i, '高亮代码必须使用高对比度基础文字颜色')

const lineNumber = declarationBlock('.markdown-body .line-number')
assert.match(lineNumber, /color:\s*#9aa4b2/i, '行号必须在深色背景上清晰可见')

const codeWrapper = declarationBlock('.markdown-body pre .code-wrapper')
assert.match(codeWrapper, /overflow-x:\s*auto/i, '长代码应在代码区内横向滚动')

const copyButton = declarationBlock('.markdown-body pre .copy-button')
assert.match(copyButton, /position:\s*absolute/i, '复制按钮应固定在代码块右上角')

assert.match(css, /\.hljs-comment[\s\S]*?color:\s*#9aa4b2/i, '注释颜色必须保持可读')

console.log('Markdown code block style tests passed')
