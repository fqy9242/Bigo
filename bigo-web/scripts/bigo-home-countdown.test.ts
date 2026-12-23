import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { parse } from '@vue/compiler-sfc'
import ts from 'typescript'
import { ref, reactive, computed } from 'vue'
const home = readFileSync(new URL('../src/views/bigo/user/home.vue', import.meta.url), 'utf8')
assert.match(home, /<HomeCountdown/, '首页应包含可配置的目标倒计时与激励语')
const {
  countdownState,
  beijingDate,
  countdownQuote,
  defaultCountdownQuotes,
  validateCountdownDraft,
  countdownRefreshDelay
} = await import('../src/utils/bigo/home-countdown')
assert.equal(beijingDate(new Date('2027-01-01T15:59:59Z')), '2027-01-01')
assert.equal(beijingDate(new Date('2027-01-01T16:00:00Z')), '2027-01-02')
assert.deepEqual(countdownState('2027-01-03', new Date('2027-01-01T16:00:00Z')), {
  status: 'future',
  days: 1,
  dateLabel: '2027年1月3日'
})
assert.equal(countdownState('2027-01-02', new Date('2027-01-01T16:00:00Z')).status, 'today')
assert.equal(countdownState('2027-01-01', new Date('2027-01-01T16:00:00Z')).days, 1)
assert.equal(countdownState('2027-01-01', new Date('2027-01-01T16:00:00Z')).status, 'past')
assert.equal(countdownState('2028-02-29', new Date('2028-02-27T16:00:00Z')).days, 1)
for (const date of ['', '2027-02-29', '2027-13-01', '2027-01-32', '0001-01-01'])
  assert.equal(countdownState(date, new Date()).status, 'unset')
const early = new Date('2027-01-01T17:00:00Z'),
  late = new Date('2027-01-02T15:00:00Z')
assert.equal(countdownQuote(['一句', '二句'], early), countdownQuote(['一句', '二句'], late))
assert.notEqual(
  countdownQuote(['一句', '二句'], late),
  countdownQuote(['一句', '二句'], new Date('2027-01-02T16:00:00Z'))
)
assert.equal(countdownQuote(['坚持'], early), '坚持')
assert.ok(defaultCountdownQuotes.includes(countdownQuote([], early)))
assert.ok(countdownRefreshDelay(new Date('2027-01-01T15:59:59Z')) <= 1200)
assert.ok(countdownRefreshDelay(early) <= 60000)
const draft = {
  enabled: true,
  title: '2027考研',
  targetDate: '2027-12-25',
  quotes: ['一步一步向前']
}
assert.equal(validateCountdownDraft(draft), '')
assert.ok(validateCountdownDraft({ ...draft, targetDate: '' }))
assert.ok(validateCountdownDraft({ ...draft, targetDate: '2027-02-29' }))
assert.ok(validateCountdownDraft({ ...draft, title: '字'.repeat(61) }))
assert.ok(validateCountdownDraft({ ...draft, quotes: Array(13).fill('加油') }))
assert.ok(validateCountdownDraft({ ...draft, quotes: ['字'.repeat(161)] }))
assert.equal(validateCountdownDraft({ ...draft, enabled: false, targetDate: '' }), '')
const widget = readFileSync(
  new URL('../src/components/business/home-countdown/index.vue', import.meta.url),
  'utf8'
)
assert.doesNotMatch(widget, /v-html/, '自定义标题和激励语只作为文本展示')
assert.match(widget, /append-to-body/)
assert.match(widget, /onDeactivated/)
assert.match(widget, /onBeforeUnmount/)
assert.match(widget, /visibilitychange/)
const source = ts.createSourceFile(
  'countdown.ts',
  parse(widget).descriptor.scriptSetup!.content,
  ts.ScriptTarget.Latest,
  true,
  ts.ScriptKind.TS
)
function actual(name: string, env: Record<string, any>) {
  let expression: ts.Expression | undefined
  for (const s of source.statements)
    if (ts.isVariableStatement(s))
      for (const d of s.declarationList.declarations)
        if (ts.isIdentifier(d.name) && d.name.text === name) expression = d.initializer
  assert.ok(expression, name)
  const code = ts.transpileModule(`const fn=${expression.getText(source)}`, {
    compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS }
  }).outputText
  return new Function(...Object.keys(env), `${code};return fn`)(...Object.values(env))
}
function harness() {
  const saved: any[] = [],
    messages: string[] = []
  const form = reactive({
    enabled: true,
    title: ' 2027考研 ',
    targetDate: '2027-12-25',
    quotesText: '稳步向前'
  })
  const env: Record<string, any> = {
    saving: ref(false),
    loading: ref(false),
    userId: ref(3),
    disposed: false,
    mutationVersion: 0,
    loadVersion: 0,
    pending: undefined,
    pendingUser: 0,
    config: ref<any>(),
    formError: ref(''),
    loadError: ref(''),
    settingsVisible: ref(true),
    draft: form,
    draftQuotes: computed(() =>
      form.quotesText
        .split('\n')
        .map((q) => q.trim())
        .filter(Boolean)
    ),
    validateCountdownDraft,
    fetchSaveHomeCountdown: async (payload: any) => {
      saved.push(payload)
      return { ...payload, configured: true, timeZone: 'Asia/Shanghai' }
    },
    ElMessage: { success: (value: string) => messages.push(value) }
  }
  return { env, saved, messages }
}
{
  const { env, saved, messages } = harness()
  await actual('saveConfig', env)()
  assert.equal(saved.length, 1)
  assert.equal(saved[0].title, '2027考研')
  assert.equal(env.config.value.targetDate, '2027-12-25')
  assert.equal(env.settingsVisible.value, false)
  assert.equal(env.saving.value, false)
  assert.equal(messages.length, 1)
}
{
  const { env, saved } = harness()
  env.draft.targetDate = '2027-02-29'
  await actual('saveConfig', env)()
  assert.equal(saved.length, 0)
  assert.ok(env.formError.value)
}
{
  const { env } = harness()
  env.fetchSaveHomeCountdown = async () => {
    throw new Error('test failed save')
  }
  await actual('saveConfig', env)()
  assert.equal(env.draft.title, ' 2027考研 ', '保存失败不得丢草稿')
  assert.equal(env.settingsVisible.value, true)
  assert.equal(env.formError.value, 'test failed save')
  assert.equal(env.saving.value, false)
}
{
  const { env } = harness()
  const finishes: Array<(value: any) => void> = []
  let requests = 0
  env.fetchHomeCountdown = () => {
    requests++
    return new Promise((resolve) => finishes.push(resolve))
  }
  const load = actual('loadConfig', env)
  const first = load(),
    duplicate = load()
  assert.equal(first, duplicate)
  assert.equal(requests, 1, '首页与缓存激活不能重复发出相同加载请求')
  env.userId.value = 4
  const second = load()
  finishes[0]({ title: '用户3目标' })
  await first
  assert.equal(env.config.value, undefined, '旧账号响应不能显示给新账号')
  finishes[1]({ title: '用户4目标' })
  await second
  assert.equal(env.config.value.title, '用户4目标')
  assert.equal(env.loading.value, false)
}
console.log('bigo home countdown tests passed')
