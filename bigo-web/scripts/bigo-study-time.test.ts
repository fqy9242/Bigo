import assert from 'node:assert/strict'
import { formatStudyDuration, isStudyRouteName } from '../src/utils/bigo/study-time'

assert.equal(formatStudyDuration(0), '0 分钟')
assert.equal(formatStudyDuration(45), '不足 1 分钟')
assert.equal(formatStudyDuration(60), '1 分钟')
assert.equal(formatStudyDuration(3720), '1 小时 2 分钟')
assert.equal(formatStudyDuration(7200), '2 小时')
assert.equal(isStudyRouteName('UserPractice'), true)
assert.equal(isStudyRouteName('PaperScan'), true)
assert.equal(isStudyRouteName('AdminDashboard'), false)

console.log('Bigo study time tests passed')
