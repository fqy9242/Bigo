import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { compileTemplate, parse } from '@vue/compiler-sfc'
import { renderQuestionMarkdown } from '../src/utils/bigo/markdown'
import ts from 'typescript'
import { computed, reactive, ref } from 'vue'
import * as memory from '../src/utils/bigo/memory-cards'

const read = (path: string) => readFileSync(new URL('../src/' + path, import.meta.url), 'utf8')
assert.ok(read('views/bigo/user/home.vue').includes('UserMemoryCards'), '首页缺少记忆卡片入口')
assert.match(read('router/modules/bigo-user.ts'), /name: 'UserMemoryCards'[\s\S]*?isHide: true/)
const page = read('views/bigo/user/memory-cards.vue')
const editor = read('views/bigo/user/components/MemoryCardEditor.vue')
for (const [filename, source] of [
  ['MemoryCards.vue', page],
  ['MemoryCardEditor.vue', editor]
]) {
  const template = parse(source).descriptor.template!.content
  assert.deepEqual(compileTemplate({ source: template, filename, id: filename }).errors, [])
}
assert.match(page, /v-if="revealed"[^>]*>[\s\S]*?current\.answer/)
assert.match(page, /@click="grade\(false\)"/)
assert.match(page, /@click="grade\(true\)"/)
assert.doesNotMatch(page, /Digit\d|Numpad\d|key\s*===\s*['"]\d/)
assert.match(page, /prefers-reduced-motion/)
assert.match(editor, /AI 生成并保存/)
assert.match(editor, /生成中/)
assert.match(renderQuestionMarkdown(String.raw`$\int \cot x\,dx = \ln|\sin x|+C$`), /class="katex"/)

const today = '2028-02-29'
const summary = { total: 2, due: 2, today, reviewedToday: 0, nextDate: today }
assert.match(memory.memoryHomeText(summary), /2 张待复习/)
assert.match(memory.memoryHomeText({ ...summary, due: 0 }), /下次复习/)
assert.deepEqual(memory.parseMemoryIntervals('3，7、14, 30', 1), [3, 7, 14, 30])
assert.deepEqual(memory.parseMemoryIntervals('6', 2), [6])
for (const bad of [
  '',
  '0,3',
  '1,7',
  '3,3',
  '2.5',
  '3 2',
  '3,366',
  '4 days',
  Array.from({ length: 13 }, (_, i) => i + 2).join(',')
]) {
  assert.equal(memory.parseMemoryIntervals(bad, 1), null)
}
assert.equal(memory.reviewDateLabel(today, 1), '明天 · 03/01')
assert.equal(memory.reviewDateLabel(today, 3), '3 天后 · 03/03')
assert.equal(memory.reviewDateLabel('2028-12-31', 1), '明天 · 2029/01/01')
assert.equal(
  memory.memoryDraftError({ ...memory.memoryDraft(today), question: 'cot 的原函数' }, '3,7,14,30'),
  ''
)
assert.match(memory.memoryMarkup(memory.sampleCard.answer), /katex-display/)
assert.doesNotMatch(memory.memoryMarkup(memory.sampleCard.answer), /katex-error/)
assert.doesNotMatch(
  memory.memoryMarkup('<script>alert(1)</script> ![x](https://example.org/a.jpg)'),
  /<script|<img/
)

// Exercise the actual setup handlers with reactive state, without a browser.
function setup(source: string, variables: string[], overrides: Record<string, unknown>) {
  const env = {
    ...memory,
    ref,
    reactive,
    computed,
    watch: () => {},
    defineOptions: () => {},
    useUserStore: () => ({ info: { userId: 7 } }),
    useRouter: () => ({}),
    useMemoryDay: () => ref(today),
    onMounted: () => {},
    onBeforeUnmount: () => {},
    onBeforeRouteLeave: () => {},
    ...overrides
  }
  const script = parse(source).descriptor.scriptSetup!.content
  const tree = ts.createSourceFile('memory.ts', script, ts.ScriptTarget.Latest, true)
  const code = tree.statements
    .filter((s) => !ts.isImportDeclaration(s))
    .map((s) => s.getText(tree))
    .join('\n')
  const js = ts.transpileModule(code, {
    compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.None }
  }).outputText
  return new Function(...Object.keys(env), js + '\nreturn {' + variables.join(',') + '}')(
    ...Object.values(env)
  )
}
const base = {
  ...memory.memoryDraft(today),
  ...memory.sampleCard,
  id: 1,
  revision: 1,
  masteredAfter: 3,
  streak: 0,
  lastReviewDate: '',
  reviewCount: 0,
  aiAnswer: false
}
const second = { ...base, id: 2, question: '下一张' }
const ratings: boolean[] = []
let fail = false
const workspace = setup(
  page,
  ['load', 'grade', 'current', 'revealed', 'reveal', 'summary', 'problem', 'onSpace'],
  {
    fetchMemoryCards: async () => ({
      items: [{ ...base }, { ...second }],
      summary: { ...summary },
      matched: 2
    }),
    reviewMemoryCard: async (card: typeof base, mastered: boolean) => {
      ratings.push(mastered)
      if (fail) throw new Error('offline')
      return { ...card, lastReviewDate: today, nextReviewDate: '2028-03-01' }
    }
  }
)
await workspace.load()
assert.equal(workspace.revealed.value, false)
workspace.onSpace({ code: 'Digit1' })
await workspace.grade(true)
assert.deepEqual(ratings, [])
workspace.reveal()
await Promise.all([workspace.grade(false), workspace.grade(true)])
assert.deepEqual(ratings, [false])
assert.equal(workspace.current.value.id, 2)
assert.equal(workspace.revealed.value, false)
assert.equal(workspace.summary.value.due, 1)
assert.equal(workspace.summary.value.reviewedToday, 1)
workspace.reveal()
fail = true
await workspace.grade(true)
assert.equal(workspace.problem.value, 'offline')
assert.equal(workspace.current.value.id, 2)
assert.equal(workspace.revealed.value, true)
assert.equal(workspace.summary.value.due, 1)
assert.deepEqual(ratings, [false, true])

const saves: any[] = []
const events: any[] = []
let offline = true
const form = setup(
  editor,
  ['draft', 'autoAnswer', 'save', 'receipt', 'problem', 'cardId', 'visible'],
  {
    defineProps: () => ({ today }),
    defineEmits:
      () =>
      (...args: any[]) =>
        events.push(args),
    saveMemoryCard: async (draft: typeof base, id?: number) => {
      saves.push({ draft, id })
      if (offline) throw new Error('AI 服务超时')
      return {
        ...base,
        ...draft,
        answer: draft.answer || base.answer,
        id: 99,
        revision: id ? 2 : 1,
        aiAnswer: !draft.answer
      }
    }
  }
)
form.draft.question = 'cot 的原函数'
form.draft.answer = '   '
assert.equal(form.autoAnswer.value, true)
await form.save()
assert.equal(form.draft.question, 'cot 的原函数')
assert.equal(form.visible.value, true)
assert.match(form.problem.value, /超时/)
assert.equal(events.length, 0)
offline = false
await Promise.all([form.save(), form.save()])
assert.equal(saves.length, 2)
assert.equal(saves[1].draft.answer, '')
assert.equal(form.receipt.value, true)
assert.equal(form.cardId.value, 99)
assert.equal(form.draft.answer, base.answer)
assert.equal(events.length, 1)
form.receipt.value = false
form.draft.answer = '手工修订'
assert.equal(form.autoAnswer.value, false)
await form.save()
assert.equal(saves[2].id, 99)
assert.equal(saves[2].draft.revision, 1)
assert.equal(saves[2].draft.answer, '手工修订')
assert.equal(form.visible.value, false)
console.log(
  'memory cards: reveal, binary review, scheduling, math, AI autofill and retry tests passed'
)
