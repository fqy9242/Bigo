import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { computed } from 'vue'
import { compileTemplate, parse } from '@vue/compiler-sfc'
import ts from 'typescript'

const read = (path: string) => readFileSync(new URL('../src/' + path, import.meta.url), 'utf8')
const header = parse(read('components/core/layouts/art-header-bar/index.vue')).descriptor
assert.doesNotMatch(
  header.template!.content,
  /<ArtNotification|ri:notification-2-line|visibleNotice/,
  '顶栏应移除未接真实数据的通知按钮与演示面板'
)
assert.doesNotMatch(
  header.template!.content,
  /breathing-dot|!bg-danger|!bg-success/,
  '不显示固定的红点或虚假未读提示'
)
assert.match(header.template!.content, /@click="openChat"/, '真正的AI助教入口应保留')
assert.match(header.template!.content, /BigoCalmClock/)
assert.match(header.template!.content, /BigoWordTranslator/)
const panel = read('components/core/layouts/art-notification/index.vue')
assert.doesNotMatch(
  panel,
  /新增国际化|冷月呆呆|小肥猪|池不胖|唐不苦|新增使用文档|菜单mock|console\.log|avatar[1-6]\.webp/,
  '演示种子和假操作不能残留在通知组件'
)
assert.match(panel, /暂无通知/)
function actual(source: string, name: string, env: Record<string, any> = {}) {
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
  assert.ok(expr)
  const code = ts.transpileModule(`const handler=${expr.getText(tree)};return handler`, {
    compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.None }
  }).outputText
  return new Function(...Object.keys(env), code)(...Object.values(env))
}
const config = actual(read('config/modules/headerBar.ts'), 'headerBarConfig')
assert.equal(config.notification.enabled, false)
assert.equal(config.chat.enabled, true)
const notificationVisible = actual(read('hooks/core/useHeaderBar.ts'), 'shouldShowNotification', {
  computed,
  isFeatureEnabled: (key: string) => config[key].enabled
})
assert.equal(notificationVisible.value, false, '重新载入后也不能恢复演示通知')
const events: string[] = []
actual(header.scriptSetup!.content, 'openChat', {
  mittBus: { emit: (name: string) => events.push(name) }
})()
assert.deepEqual(events, ['openChat'])
assert.match(
  read('components/core/layouts/art-chat-window/index.vue'),
  /fetchAiCurrentSession|streamAiChat/,
  '保留真实AI服务与历史会话实现'
)
assert.deepEqual(
  compileTemplate({ source: header.template!.content, filename: 'header.vue', id: 'header' })
    .errors,
  []
)
const empty = parse(panel).descriptor
assert.deepEqual(
  compileTemplate({ source: empty.template!.content, filename: 'notice.vue', id: 'notice' }).errors,
  []
)
console.log(
  'demo notification removal, no fake badges, disabled feature and real AI assistant retention tests passed'
)
