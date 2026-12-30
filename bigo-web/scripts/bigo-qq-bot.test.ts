import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { parse, compileTemplate } from '@vue/compiler-sfc'

const read = (file: string) => readFileSync(new URL('../src/' + file, import.meta.url), 'utf8')
assert.ok(read('router/modules/bigo-admin.ts').includes('AdminQQBot'), '配置中心缺少 QQ 机器人')
assert.match(read('views/bigo/user/security.vue'), /<QQBotBinding/)
assert.match(read('views/bigo/user/wrong-book.vue'), /UserSecurity/)
assert.match(read('views/bigo/user/security.vue'), /<WeixinBinding/)
for (const file of [
  'views/bigo/admin/qq-bot.vue',
  'views/bigo/user/components/QQBotBinding.vue',
  'views/bigo/user/components/WeixinBinding.vue'
]) {
  const component = parse(read(file)).descriptor
  const errors = compileTemplate({
    source: component.template!.content,
    filename: file,
    id: 'qq'
  }).errors
  assert.deepEqual(errors, [])
  assert.doesNotMatch(read(file), /localStorage|sessionStorage|v-html/)
}
const ui = read('views/bigo/user/components/QQBotBinding.vue')
for (const text of ['绑定', '切换', '06:30', '今日', '复习卷', '解除绑定', '测试推送'])
  assert.ok(ui.includes(text), text)
assert.match(read('views/bigo/admin/qq-bot.vue'), /type="password"/)
assert.match(read('api/qq-bot.ts'), /\/qq-bot\/webhook/)
const wx = read('views/bigo/user/components/WeixinBinding.vue')
for (const text of [
  '直接发题图',
  '切换 高数',
  '扫码绑定',
  '解除绑定',
  'wxPoll',
  'onBeforeUnmount(stop)'
])
  assert.ok(wx.includes(text), text)
assert.doesNotMatch(wx, /bot_token|AppSecret|ENABLE_QQ/)
assert.match(read('api/qq-bot.ts'), /weixin-bot/)
console.log(
  'Study bots: Weixin image-only intake, QQ settings, bindings and delivery controls passed'
)
