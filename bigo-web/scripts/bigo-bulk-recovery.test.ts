import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { parse, compileTemplate } from '@vue/compiler-sfc'
import ts from 'typescript'
import { ref } from 'vue'
import { newPasswordError, validRecoveryCode } from '../src/utils/bigo/account-recovery'

function actual(file: string, name: string, env: Record<string, any>) {
  const { descriptor } = parse(readFileSync(new URL(file, import.meta.url), 'utf8'))
  const compiled = compileTemplate({
    source: descriptor.template!.content,
    filename: file,
    id: 'bulk-recovery'
  })
  assert.deepEqual(compiled.errors, [], `${file}: template must compile`)
  const source = ts.createSourceFile(
    file,
    descriptor.scriptSetup!.content,
    ts.ScriptTarget.Latest,
    true,
    ts.ScriptKind.TS
  )
  const declaration = source.statements.find(
    (node) => ts.isFunctionDeclaration(node) && node.name?.text === name
  )
  assert.ok(declaration, `Missing actual function ${name}`)
  const code = ts.transpileModule(`let loadRevision=0;${declaration.getText(source)}`, {
    compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS }
  }).outputText
  return new Function(...Object.keys(env), `${code};return ${name}`)(...Object.values(env))
}
for (const outcome of ['cancel', 'success', 'failure']) {
  let calls = 0,
    reloads = 0
  const env: Record<string, any> = {
    deletingAll: ref(false),
    allCount: ref(125),
    page: ref(5),
    status: ref('graded'),
    sourceType: ref('bank'),
    keyword: ref('搜索条件'),
    keywordInput: ref('搜索条件'),
    papers: ref([{ id: 1 }]),
    historyVisible: ref(true),
    ElMessageBox: {
      confirm: async (message: string) => {
        assert.match(message, /125/)
        if (outcome === 'cancel') throw 'cancel'
      }
    },
    fetchDeleteAllPapers: async () => {
      calls++
      if (outcome === 'failure') throw new Error('fixture failure')
      return { deletedCount: 125 }
    },
    loadPapers: async () => {
      reloads++
    },
    ElMessage: { success: () => undefined }
  }
  const run = actual('../src/views/bigo/user/papers.vue', 'deleteAllPapers', env)
  if (outcome === 'failure') await assert.rejects(run(), /fixture failure/)
  else await run()
  assert.equal(calls, outcome === 'cancel' ? 0 : 1)
  assert.equal(env.deletingAll.value, false)
  if (outcome === 'success') {
    assert.equal(env.page.value, 1)
    assert.equal(env.sourceType.value, 'all')
    assert.equal(env.keyword.value, '')
    assert.equal(reloads, 1)
  } else {
    assert.equal(env.page.value, 5)
    assert.equal(env.papers.value.length, 1)
    assert.equal(reloads, 0)
  }
}
for (const scope of ['current', 'all']) {
  let called: number | undefined | null = null
  let emitted = ''
  const first = { id: 4, name: '当前', itemCount: 2, masteredCount: 3 }
  const env: Record<string, any> = {
    clearingItems: ref(false),
    booksLoading: ref(false),
    selectedBook: ref(first),
    selectedBookId: ref(4),
    books: ref([first, { id: 7, itemCount: 3, masteredCount: 1 }]),
    items: ref([{ id: 1 }]),
    itemsRequestGuard: { begin: () => undefined },
    ElMessageBox: {
      confirm: async (message: string) => {
        assert.match(message, scope === 'current' ? /5/ : /9/)
      }
    },
    fetchClearWrongBookItems: async (id?: number) => {
      called = id
      return { deletedCount: 5 }
    },
    loadBooks: async () => undefined,
    loadItems: async () => undefined,
    emit: (event: string) => {
      emitted = event
    },
    ElMessage: { success: () => undefined }
  }
  await actual('../src/views/bigo/user/components/wrong-book-manager.vue', 'clearItems', env)(scope)
  assert.equal(called, scope === 'current' ? 4 : undefined)
  assert.equal(emitted, 'cleared')
  assert.equal(env.clearingItems.value, false)
}
assert.equal(newPasswordError('long-password', 'long-password'), '')
for (const password of ['short', ' password123', 'x'.repeat(73), '中'.repeat(25)])
  assert.ok(newPasswordError(password, password))
assert.ok(newPasswordError('long-password', 'other-password'))
assert.equal(validRecoveryCode('00123456'), true)
for (const code of ['1234567', '123456789', '１２３４５６７８', 'abcd1234'])
  assert.equal(validRecoveryCode(code), false)
for (const file of [
  '../src/views/auth/forget-password/index.vue',
  '../src/views/bigo/user/security.vue'
]) {
  const { descriptor } = parse(readFileSync(new URL(file, import.meta.url), 'utf8'))
  assert.deepEqual(
    compileTemplate({
      source: descriptor.template!.content,
      filename: file,
      id: 'account-recovery'
    }).errors,
    []
  )
}
const login = readFileSync(new URL('../src/views/auth/login/index.vue', import.meta.url), 'utf8')
assert.match(login, /ForgetPassword/)
const practice = readFileSync(
  new URL('../src/views/bigo/user/practice.vue', import.meta.url),
  'utf8'
)
assert.match(practice, /typeof question.inWrongBook === 'boolean'/)
console.log(
  'PASS bulk deletion: confirmation, all pages, cancellation, failure, current/all notebooks, refresh signal'
)
console.log(
  'PASS account recovery: login entry, real templates, eight-digit code, password byte-length validation'
)
