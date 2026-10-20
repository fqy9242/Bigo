import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { parse } from '@vue/compiler-sfc'
import ts from 'typescript'
import { usePaperGradeImages } from '../src/hooks/business/usePaperGradeImages'

const pagePath = '../src/views/bigo/user/paper-scan.vue'
const historyPath = '../src/components/business/paper-grade-history/index.vue'
const pageText = readFileSync(new URL(pagePath, import.meta.url), 'utf8')
const ref = <T>(value: T) => ({ value })
const flush = async () => {
  for (let i = 0; i < 15; i++) await Promise.resolve()
}
const deferred = <T>() => {
  let resolve!: (value: T) => void
  const promise = new Promise<T>((done) => {
    resolve = done
  })
  return { promise, resolve }
}

function handlers(file: string, environment: Record<string, unknown>) {
  const { descriptor } = parse(readFileSync(new URL(file, import.meta.url), 'utf8'))
  assert.ok(descriptor.scriptSetup)
  const source = ts.createSourceFile(
    'component.ts',
    descriptor.scriptSetup.content,
    ts.ScriptTarget.Latest,
    true,
    ts.ScriptKind.TS
  )
  const functions = source.statements.filter(ts.isFunctionDeclaration)
  const state = source.statements.filter(
    (statement) =>
      ts.isVariableStatement(statement) && !(statement.declarationList.flags & ts.NodeFlags.Const)
  )
  const code = ts.transpileModule(
    [...state, ...functions].map((statement) => statement.getText(source)).join('\n'),
    { compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS } }
  ).outputText
  const names = functions.flatMap((fn) => (fn.name ? [fn.name.text] : []))
  return new Function(...Object.keys(environment), `${code}; return {${names.join(',')}}`)(
    ...Object.values(environment)
  )
}

function createEnvironment(imagesPending = false) {
  const image = deferred<Blob>()
  const grade = {
    gradeId: 9,
    paperId: 50,
    earnedScore: 80,
    totalScore: 100,
    percentage: 80,
    gradedAt: '2026-10-19 22:37:00',
    items: [],
    images: [{ id: 23, pageIndex: 1 }]
  }
  const paper = { id: 50, title: '复习卷', latestGrade: { gradeId: 9 } }
  let detailGets = 0
  let gradePosts = 0
  const environment = {
    route: { query: {} as Record<string, string>, params: { paperId: '50' } },
    router: { replace: async () => undefined },
    paperId: ref<number | undefined>(50),
    paperCode: ref<string | undefined>(undefined),
    locator: ref<any>({ paper, sourceType: 'wrong_book' }),
    detail: ref<any>(undefined),
    loading: ref(false),
    detailLoading: ref(false),
    detailError: ref(''),
    loadError: ref(''),
    showUpload: ref(false),
    manualVisible: ref(false),
    activeTask: ref(false),
    taskRefresh: ref(0),
    uploadRequestKey: ref(''),
    fileList: ref<any[]>([]),
    consent: ref(false),
    gradingError: ref(''),
    grading: ref(false),
    regradingSaved: ref(false),
    imageUrls: ref<Record<number, string>>({}),
    uploadDialogRef: ref(undefined),
    nextTick: async () => undefined,
    ElMessage: { success: () => undefined, warning: () => undefined, error: () => undefined },
    fetchPaperById: async () => ({ paper: { ...paper }, sourceType: 'wrong_book' }),
    fetchPaperByCode: async () => ({ paper: { ...paper }, sourceType: 'wrong_book' }),
    fetchPaperGradeDetail: async () => {
      detailGets++
      return { ...grade }
    },
    fetchPaperGradeImage: async () => (imagesPending ? image.promise : new Blob(['image'])),
    loadGradeImages: async () => (imagesPending ? image.promise : undefined),
    clearGradeImages: () => undefined,
    fetchSubmitPaperGradeTask: async () => {
      gradePosts++
      return { status: 'queued' }
    },
    fetchSubmitPaperRegradeTask: async () => {
      gradePosts++
      return { status: 'queued' }
    },
    createPaperGradeRequestKey: () => 'test-request-key',
    props: { paperId: 50, modelValue: true },
    selectedGradeId: ref<number | undefined>(undefined),
    records: ref<any[]>([]),
    total: ref(0),
    page: ref(1),
    pageSize: 12,
    listLoading: ref(false)
  }
  return { environment, grade, image, detailGets: () => detailGets, gradePosts: () => gradePosts }
}

const failures: Error[] = []
async function check(label: string, fn: () => unknown | Promise<unknown>) {
  try {
    await fn()
    console.log('PASS', label)
  } catch (error) {
    failures.push(error as Error)
    console.error('FAIL', label, String(error))
  }
}

await check('重新上传必须在可见弹窗中打开，而不是藏在全部逐题结果之后', () => {
  const { descriptor } = parse(pageText)
  const ast = descriptor.template?.ast
  assert.ok(ast)
  function dialogContainsUpload(node: any, inDialog = false): boolean {
    const dialog = inDialog || node.tag === 'ElDialog'
    if (dialog && node.tag === 'ElUpload') return true
    return (node.children || []).some((child: any) => dialogContainsUpload(child, dialog))
  }
  assert.equal(dialogContainsUpload(ast), true)
  assert.doesNotMatch(
    pageText,
    /v-if="detail && !showUpload"[^>]*@click="openUpload"/,
    '打开后入口不能消失'
  )
})

await check('图片未返回时，读取旧评分也必须结束加载，且不提交 AI', async () => {
  const test = createEnvironment(true)
  const page = handlers(pagePath, test.environment)
  let settled = false
  const loading = page.loadPaper().then(() => {
    settled = true
  })
  await flush()
  const state = {
    settled,
    loading: test.environment.loading.value,
    detailLoading: test.environment.detailLoading.value
  }
  test.image.resolve(new Blob(['image']))
  await loading
  assert.deepEqual(state, { settled: true, loading: false, detailLoading: false })
  assert.equal(test.gradePosts(), 0, '读取保存记录不得触发阅卷')
})

await check('历史已完成任务回调不能关闭刚打开的上传框或清空新答卷', async () => {
  const test = createEnvironment()
  const page = handlers(pagePath, test.environment)
  test.environment.detail.value = test.grade
  page.openUpload()
  test.environment.fileList.value = [{ uid: 1, name: 'new.jpg', raw: new Blob(['new']) }]
  test.environment.consent.value = true
  await page.handleTaskCompleted({ paperId: 50, gradeId: 9 })
  assert.equal(test.environment.showUpload.value, true)
  assert.equal(test.environment.fileList.value.length, 1)
  assert.equal(test.environment.consent.value, true)
  assert.equal(test.detailGets(), 0, '已经显示的历史结果不得被任务回调重复读取')
  assert.equal(test.gradePosts(), 0)
})

await check('初次页面读取与任务面板并发命中同一结果时，只读一次', async () => {
  const test = createEnvironment(true)
  const page = handlers(pagePath, test.environment)
  const initial = page.loadPaper()
  await flush()
  const completion = page.handleTaskCompleted({ paperId: 50, gradeId: 9 })
  await flush()
  test.image.resolve(new Blob(['image']))
  await Promise.all([initial, completion])
  assert.equal(test.detailGets(), 1)
  assert.equal(test.gradePosts(), 0)
})

await check('旧评分读取较慢时，期间打开的上传表单不能被迟到结果关闭', async () => {
  const test = createEnvironment()
  const score = deferred<typeof test.grade>()
  test.environment.fetchPaperGradeDetail = async () => score.promise
  const page = handlers(pagePath, test.environment)
  const loading = page.loadPaper()
  await flush()
  page.openUpload()
  test.environment.fileList.value = [{ uid: 1, name: 'draft.jpg' }]
  score.resolve(test.grade)
  await loading
  assert.equal(test.environment.showUpload.value, true)
  assert.equal(test.environment.fileList.value.length, 1)
  assert.equal(test.gradePosts(), 0)
})

await check('阅卷历史弹窗加载评分不等待全部原图', async () => {
  const test = createEnvironment(true)
  const history = handlers(historyPath, test.environment)
  let settled = false
  const loading = history.selectRecord(9).then(() => {
    settled = true
  })
  await flush()
  const state = { settled, loading: test.environment.detailLoading.value }
  test.image.resolve(new Blob(['image']))
  await loading
  assert.deepEqual(state, { settled: true, loading: false })
  assert.equal(test.gradePosts(), 0)
})

await check('新任务完成也不能抢走正在编辑的重新上传表单', async () => {
  const test = createEnvironment()
  const page = handlers(pagePath, test.environment)
  test.environment.detail.value = { ...test.grade, gradeId: 8 }
  page.openUpload()
  test.environment.fileList.value = [{ uid: 1, name: 'new.jpg' }]
  await page.handleTaskCompleted({ paperId: 50, gradeId: 9 })
  assert.equal(test.environment.detail.value.gradeId, 9)
  assert.equal(test.environment.showUpload.value, true)
  assert.equal(test.environment.fileList.value.length, 1)
  assert.equal(test.gradePosts(), 0)
})

await check('手动判题已是最新结果时，旧 AI 任务不能自动切回旧评分', async () => {
  const test = createEnvironment()
  test.environment.locator.value.paper.latestGrade = { gradeId: 10 }
  test.environment.detail.value = { ...test.grade, gradeId: 10, gradingMethod: 'manual' }
  const page = handlers(pagePath, test.environment)
  await page.handleTaskCompleted({ paperId: 50, gradeId: 9 })
  assert.equal(test.environment.detail.value.gradeId, 10)
  assert.equal(test.detailGets(), 0)
  assert.equal(test.gradePosts(), 0)
})

await check('只点击重新上传不提交 AI，重复点击也不得清空已选照片', () => {
  const test = createEnvironment()
  const page = handlers(pagePath, test.environment)
  page.openUpload()
  test.environment.fileList.value = [{ uid: 1, name: 'new.jpg' }]
  page.openUpload()
  assert.equal(test.environment.showUpload.value, true)
  assert.equal(test.environment.fileList.value.length, 1)
  test.environment.grading.value = true
  let closed = false
  page.beforeUploadClose(() => {
    closed = true
  })
  assert.equal(closed, false, '正在保存答卷时不得误关闭上传框')
  assert.equal(test.gradePosts(), 0)
})

await check('只有明确提交答卷才创建任务，保存完成后关闭弹窗并显示后台进度', async () => {
  const test = createEnvironment()
  const page = handlers(pagePath, test.environment)
  page.openUpload()
  test.environment.fileList.value = [{ uid: 1, raw: new Blob(['new-answer']) }]
  test.environment.consent.value = true
  assert.equal(test.gradePosts(), 0)
  await page.submitGrade()
  assert.equal(test.gradePosts(), 1)
  assert.equal(test.environment.showUpload.value, false)
  assert.equal(test.environment.activeTask.value, true)
  assert.equal(test.environment.taskRefresh.value, 1)
  assert.equal(test.environment.grading.value, false)
})

await check('保存失败必须保留上传框、照片和提交标识，供用户检查后重试', async () => {
  const test = createEnvironment()
  test.environment.fetchSubmitPaperGradeTask = async () => {
    throw new Error('保存失败')
  }
  const page = handlers(pagePath, test.environment)
  page.openUpload()
  test.environment.fileList.value = [{ uid: 1, raw: new Blob(['new-answer']) }]
  test.environment.consent.value = true
  await page.submitGrade()
  assert.equal(test.environment.showUpload.value, true)
  assert.equal(test.environment.fileList.value.length, 1)
  assert.equal(test.environment.uploadRequestKey.value, 'test-request-key')
  assert.match(test.environment.gradingError.value, /保存失败/)
  assert.equal(test.environment.grading.value, false)
})

await check('原图逐张显示，失败有明确状态；图片读取与 AI 提交完全分离', async () => {
  const second = deferred<Blob>()
  const loader = usePaperGradeImages(async (_gradeId, imageId) =>
    imageId === 1 ? new Blob(['first']) : second.promise
  )
  const loading = loader.loadGradeImages(9, [{ id: 1 }, { id: 2 }])
  await flush()
  assert.ok(loader.imageUrls.value[1], '第一张返回后立即可预览')
  assert.equal(loader.imageUrls.value[2], undefined)
  second.resolve(new Blob(['second']))
  await loading
  assert.ok(loader.imageUrls.value[2])
  loader.clearGradeImages()
  assert.deepEqual(loader.imageUrls.value, {})
  const failed = usePaperGradeImages(async () => {
    throw new Error('对象存储暂时不可用')
  })
  await failed.loadGradeImages(9, [{ id: 1 }])
  assert.match(failed.imageErrors.value[1], /未加载成功/)
  failed.clearGradeImages()
})

await check('切换记录会取消旧图片，迟到图片不能污染新记录', async () => {
  const first = deferred<Blob>()
  let firstSignal: AbortSignal | undefined
  const loader = usePaperGradeImages(async (gradeId, _imageId, signal) => {
    if (gradeId === 8) {
      firstSignal = signal
      return first.promise
    }
    return new Blob(['new-record'])
  })
  const previous = loader.loadGradeImages(8, [{ id: 23 }])
  await loader.loadGradeImages(9, [{ id: 24 }])
  assert.equal(firstSignal?.aborted, true)
  first.resolve(new Blob(['late-old-record']))
  await previous
  assert.equal(loader.imageUrls.value[23], undefined)
  assert.ok(loader.imageUrls.value[24])
  assert.deepEqual(loader.imageErrors.value, {})
  loader.clearGradeImages()
})

if (failures.length) throw new AggregateError(failures, `${failures.length} 个试卷交互回归失败`)
console.log('试卷上传入口、历史读取、图片慢加载和重复回调回归通过')
