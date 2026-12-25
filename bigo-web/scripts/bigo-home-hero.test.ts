import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import ts from 'typescript'
import { compileTemplate, parse } from '@vue/compiler-sfc'

const read = (path: string) => readFileSync(new URL('../src/' + path, import.meta.url), 'utf8')
function actual(name: string, source: string, env: Record<string, any> = {}) {
  const tree = ts.createSourceFile(
    'fixture.ts',
    source,
    ts.ScriptTarget.Latest,
    true,
    ts.ScriptKind.TS
  )
  let expr: ts.Expression | undefined
  const visit = (node: ts.Node) => {
    if (ts.isVariableDeclaration(node) && ts.isIdentifier(node.name) && node.name.text === name)
      expr = node.initializer
    ts.forEachChild(node, visit)
  }
  visit(tree)
  assert.ok(expr, name)
  const code = ts.transpileModule(`const handler=${expr.getText(tree)};return handler`, {
    compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.None }
  }).outputText
  return new Function(...Object.keys(env), code)(...Object.values(env))
}
const defaultHome = actual('HOME_PAGE_PATH', read('router/index.ts'))
assert.equal(
  defaultHome,
  '/user-home',
  'Logo和默认首页应指向真实的学习概览路由，不能使用旧/user/home或第一个新增菜单'
)
const first = actual('getFirstMenuPath', read('utils/navigation/route.ts'), {
  isNavigableMenuItem: (item: any) => !!item.path && !item.meta?.isHide,
  normalizePath: (path: string) => (path.startsWith('/') ? path : '/' + path),
  getFirstMenuPath: (items: any[]) => items[0]?.path || ''
})
const resolve = actual('getMenuHomePath', read('utils/navigation/route.ts'), {
  getFirstMenuPath: first
})
assert.equal(resolve([{ path: '/user-plans' }, { path: '/user-home' }]), '/user-home')
assert.equal(
  resolve([{ path: '/config', children: [{ path: '/user-home' }] }, { path: '/user-plans' }]),
  '/user-home'
)
assert.equal(resolve([]), '/user-home')
assert.equal(
  resolve([{ path: '/admin-only' }]),
  '/admin-only',
  '没有学习主页的独立菜单仍有合法落点'
)
const setMenuList = actual('setMenuList', read('store/modules/menu.ts'), {
  menuList: { value: [] },
  setHomePath: (path: string) => seen.push(path),
  getMenuHomePath: resolve
})
const seen: string[] = []
setMenuList([{ path: '/user-plans' }, { path: '/user-home' }])
assert.deepEqual(seen, ['/user-home'])
for (const path of [
  'components/core/layouts/art-menus/art-sidebar-menu/index.vue',
  'components/core/layouts/art-header-bar/index.vue'
]) {
  const { descriptor } = parse(read(path))
  assert.match(
    descriptor.template!.content,
    /<RouterLink[\s\S]*?:to="homePath"/,
    '所有布局的Logo区域应是可键盘操作的首页链接'
  )
  assert.match(descriptor.template!.content, /aria-label="返回首页"/)
  assert.deepEqual(
    compileTemplate({ source: descriptor.template!.content, filename: path, id: path }).errors,
    []
  )
}
const home = parse(read('views/bigo/user/home.vue')).descriptor
assert.match(home.template!.content, /class="home-heading-copy"/)
assert.match(home.template!.content, /class="home-refresh"/)
assert.match(home.styles[0].content, /text-align:\s*center/)
const countdown = parse(read('components/business/home-countdown/index.vue')).descriptor
assert.match(countdown.styles[0].content, /justify-items:\s*center/)
assert.match(countdown.styles[0].content, /text-align:\s*center/)
const heroRules = countdown.styles[0].content.match(/\.countdown-card\s*\{([^}]+)\}/s)![1]
assert.match(heroRules, /(?:justify-items:\s*center|place-items:\s*center(?:\s+center)?)/)
assert.match(heroRules, /text-align:\s*center/)
assert.match(heroRules, /grid-template-columns:\s*minmax\(0,\s*1fr\)/)
const headingRules = home.styles[0].content.match(/\.home-heading\s*\{([^}]+)\}/s)![1]
assert.match(headingRules, /text-align:\s*center/)
assert.match(countdown.styles[0].content, /clamp\(/, '数字字号应随屏幕缩放')
assert.match(countdown.styles[0].content, /overflow-wrap:\s*anywhere/, '长目标与激励语不能撑出卡片')
assert.deepEqual(
  compileTemplate({ source: home.template!.content, filename: 'home.vue', id: 'home' }).errors,
  []
)
assert.deepEqual(
  compileTemplate({
    source: countdown.template!.content,
    filename: 'countdown.vue',
    id: 'countdown'
  }).errors,
  []
)
console.log(
  'home logo routing, centered countdown, responsive hero and template compilation tests passed'
)
