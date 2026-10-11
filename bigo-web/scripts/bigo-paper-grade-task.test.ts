import assert from 'node:assert/strict'
import {
  createPaperGradeRequestKey,
  isActivePaperGradeTask,
  waitForPaperGradeTask
} from '../src/utils/bigo/paper-grade-task'

const task = (
  status: Api.Bigo.PaperGradeTask['status'],
  gradeId = 0,
  errorMessage = ''
): Api.Bigo.PaperGradeTask => ({
  id: 1,
  paperId: 42,
  paperCode: 'BGTEST',
  paperTitle: 'test',
  status,
  gradeId,
  errorMessage,
  imageCount: 3,
  createdAt: '2026-10-11 18:00:00'
})

assert.equal(isActivePaperGradeTask(task('queued')), true)
assert.equal(isActivePaperGradeTask(task('running')), true)
assert.equal(isActivePaperGradeTask(task('failed')), false)
assert.notEqual(createPaperGradeRequestKey(), createPaperGradeRequestKey())

let loads = 0
let pauses = 0
let results = 0
const result = await waitForPaperGradeTask(
  task('queued'),
  async () => {
    loads++
    return loads === 1 ? task('running') : task('succeeded', 9)
  },
  async (id) => {
    results++
    return { gradeId: id, score: 100 }
  },
  async () => {
    pauses++
  }
)
assert.deepEqual(result, { gradeId: 9, score: 100 })
assert.equal(loads, 2)
assert.equal(pauses, 2)
assert.equal(results, 1)

await assert.rejects(
  waitForPaperGradeTask(
    task('failed', 0, 'AI 阅卷超时'),
    async () => {
      assert.fail('failure must not resubmit or continue polling')
    },
    async () => {
      assert.fail('failure must not invent a score')
    }
  ),
  /AI 阅卷超时/
)

await assert.rejects(
  waitForPaperGradeTask(
    task('queued'),
    async () => {
      throw new Error('网络断开')
    },
    async () => {
      assert.fail('disconnect must not create a new result')
    },
    async () => {}
  ),
  /网络断开/
)

// Reopening a completed task loads the persisted result without another AI request.
assert.equal(
  await waitForPaperGradeTask(
    task('succeeded', 9),
    async () => {
      assert.fail('completed task needs no status polling')
    },
    async (id) => id
  ),
  9
)
console.log('后台阅卷轮询、失败与恢复测试通过')
