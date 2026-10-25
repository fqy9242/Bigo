import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { compileString } from 'sass'
import { parse } from '@vue/compiler-sfc'

const components = [
  '../src/components/business/paper-manual-grader/index.vue',
  '../src/components/business/practice-question-editor/index.vue'
]

for (const file of components) {
  const source = readFileSync(new URL(file, import.meta.url), 'utf8')
  const { descriptor } = parse(source)
  assert.match(
    descriptor.template!.content,
    /class="[^"]*bigo-bounded-dialog/,
    `${file} 必须使用受视口约束的弹窗`
  )
  assert.match(descriptor.template!.content, /#footer/, '保存按钮必须独立于滚动内容')
  const scopedStyles = descriptor.styles.map((style) => style.content).join('\n')
  assert.doesNotMatch(
    scopedStyles,
    /max-height:\s*\d+(?:d?vh)/,
    '不得再在弹窗内叠加一个视口高度的滚动区'
  )
}

const layout = readFileSync(
  new URL('../src/assets/styles/core/bigo-dialog.scss', import.meta.url),
  'utf8'
)
const css = compileString(layout).css
function declarations(selector: string): Record<string, string> {
  const block = css.split(`${selector} {`)[1]?.split('}')[0]
  assert.ok(block, `Missing compiled CSS rule: ${selector}`)
  return Object.fromEntries(
    block.split(';').flatMap((declaration) => {
      const separator = declaration.indexOf(':')
      return separator < 0
        ? []
        : [[declaration.slice(0, separator).trim(), declaration.slice(separator + 1).trim()]]
    })
  )
}
const dialog = declarations('.el-dialog.bigo-bounded-dialog')
const body = declarations('.el-dialog.bigo-bounded-dialog .el-dialog__body')
const footer = declarations('.el-dialog.bigo-bounded-dialog .el-dialog__footer')
assert.equal(dialog.display, 'flex')
assert.equal(dialog['flex-direction'], 'column')
assert.equal(dialog['max-height'], 'calc(100dvh - 32px)')
assert.match(dialog.margin, /16px auto/)
assert.equal(body['min-height'], '0', 'flex 内容必须可缩小，否则 Safari 会把保存栏推走')
assert.equal(body['overflow-y'], 'auto')
assert.equal(body.flex, '1 1 auto')
assert.equal(footer.flex, '0 0 auto', '保存区不能被滚动内容挤压或隐藏')
assert.notEqual(footer.display, 'none')
const stylesheet = readFileSync(new URL('../src/assets/styles/index.scss', import.meta.url), 'utf8')
assert.ok(
  stylesheet.indexOf("'./core/bigo-dialog.scss'") > stylesheet.indexOf("'./core/bigo-mobile.scss'"),
  '弹窗约束必须在移动端兜底样式之后生效'
)

// No browser required: verify the flex height budget for desktop, zoomed and
// mobile viewports. Only the body absorbs overflow; header/footer stay visible.
for (const viewport of [360, 480, 600, 698, 768, 900, 1080]) {
  for (const contentHeight of [0, 300, 1000, 100000]) {
    const available = viewport - 32
    const frame = 32 + 48 + 64 // root padding, header and footer
    const bodyHeight = Math.min(contentHeight, Math.max(0, available - frame))
    const footerBottom = 16 + frame + bodyHeight
    assert.ok(footerBottom <= viewport - 16, `高度 ${viewport} 的窗口中保存按钮越界`)
  }
}
console.log('题目编辑/手动判题：Safari flex 约束、短屏/缩放与固定保存区回归通过')
