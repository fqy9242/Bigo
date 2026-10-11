import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { bigoUserRoutes } from '../src/router/modules/bigo-user'
import { bigoAdminRoutes } from '../src/router/modules/bigo-admin'

const paperCenter = bigoUserRoutes.find((route) => route.name === 'UserPapers')

assert.ok(paperCenter, '考试中心路由必须存在')
assert.equal(paperCenter.meta?.title, '考试中心', '菜单名称必须明确显示为考试中心')
assert.notEqual(paperCenter.meta?.isHide, true, '考试中心不能在菜单中隐藏')

for (const role of ['R_USER', 'R_ADMIN', 'R_SUPER']) {
  assert.ok(paperCenter.meta?.roles?.includes(role), `考试中心必须对 ${role} 可见`)
}

const paperDetailSource = readFileSync(
  new URL('../src/views/bigo/user/paper-scan.vue', import.meta.url),
  'utf8'
)
assert.doesNotMatch(
  paperDetailSource,
  /v-loading="regradingSaved"/,
  '后台阅卷不能用阻塞详情的遮罩表示进度'
)
assert.match(
  paperDetailSource,
  /<PaperGradeTasks[\s\S]*:paper-id="locator.paper.id"/,
  '详情应显示可恢复的后台任务进度'
)
assert.match(
  paperDetailSource,
  /await fetchSubmitPaperGradeTask\(/,
  '上传完成即返回任务，不再等待长连接阅卷'
)
assert.doesNotMatch(paperDetailSource, /v-loading="detailLoading \|\| regradingSaved"/)
assert.equal(bigoAdminRoutes.meta?.title, '配置中心', '管理端一级标签应显示为配置中心')

console.log('Bigo paper center menu tests passed')
