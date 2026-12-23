import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { parse } from '@vue/compiler-sfc'
import { computed, ref } from 'vue'
import ts from 'typescript'

const read = (path: string) => readFileSync(new URL('../src/' + path, import.meta.url), 'utf8')
function expression(source: string, name: string) {
  const tree = ts.createSourceFile(
    'fixture.ts',
    source,
    ts.ScriptTarget.Latest,
    true,
    ts.ScriptKind.TS
  )
  let value: ts.Expression | undefined
  function visit(node: ts.Node) {
    if (ts.isVariableDeclaration(node) && ts.isIdentifier(node.name) && node.name.text === name)
      value = node.initializer
    ts.forEachChild(node, visit)
  }
  visit(tree)
  assert.ok(value, name)
  return value.getText(tree)
}
function actual(source: string, name: string, env: Record<string, unknown> = {}) {
  const js = ts.transpileModule(`const value=${expression(source, name)}`, {
    compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS }
  }).outputText
  return new Function(...Object.keys(env), `${js};return value`)(...Object.values(env))
}
const links = actual(read('utils/constants/links.ts'), 'WEB_LINKS')
assert.equal(
  links.GITHUB,
  'https://github.com/fqy9242/Bigo',
  '头像菜单必须进入本项目，而非模板仓库'
)
assert.equal(links.GITHUB_HOME, links.GITHUB)
const menu = parse(read('components/core/layouts/art-header-bar/widget/ArtUserMenu.vue')).descriptor
assert.doesNotMatch(
  menu.template!.content,
  /toDocs|topBar\.user\.docs/,
  '移除头像菜单中的模板使用文档'
)
assert.match(menu.template!.content, /user-security/)
assert.match(menu.template!.content, /loginOut/)
assert.match(menu.template!.content, /lockScreen/)
const opened: unknown[][] = []
actual(menu.scriptSetup!.content, 'toGithub', {
  WEB_LINKS: links,
  window: { open: (...args: unknown[]) => opened.push(args) },
  closeUserMenu: () => undefined
})()
assert.deepEqual(opened, [[links.GITHUB, '_blank', 'noopener,noreferrer']])
const feature = actual(read('config/modules/headerBar.ts'), 'headerBarConfig')
assert.equal(feature.fastEnter.enabled, false)
const fast = actual(read('config/modules/fastEnter.ts'), 'fastEnterConfig', { WEB_LINKS: links })
assert.deepEqual(fast.applications, [])
assert.deepEqual(fast.quickLinks, [])
const header = parse(read('components/core/layouts/art-header-bar/index.vue')).descriptor
assert.doesNotMatch(
  header.template!.content,
  /<ArtFastEnter|ri:function-line/,
  '九宫格按钮和演示弹层应直接移除'
)
assert.match(header.template!.content, /BigoCalmClock/)
assert.match(header.template!.content, /BigoWordTranslator/)
assert.match(header.template!.content, /submitQuestionSearch/)
assert.match(read('config/setting.ts'), /showFastEnter:\s*false/)
for (const cached of [true, false]) {
  const visible = actual(read('hooks/core/useHeaderBar.ts'), 'shouldShowFastEnter', {
    computed,
    showFastEnter: ref(cached),
    isFeatureEnabled: (name: string) => feature[name]?.enabled ?? false
  })
  assert.equal(visible.value, false, '旧的本地开关也不能重新显示模板菜单')
}
const routes = read('router/routes/staticRoutes.ts')
for (const name of ['Login', 'Register', 'ForgetPassword'])
  assert.match(routes, new RegExp(`name: '${name}'`), '正常认证入口必须保留')
const zh = JSON.parse(read('locales/langs/zh.json'))
assert.equal(zh.topBar.user.github, '项目仓库')
console.log('bigo product navigation tests passed')
