import assert from 'node:assert/strict'
import { bigoUserRoutes } from '../src/router/modules/bigo-user'

const paperCenter = bigoUserRoutes.find((route) => route.name === 'UserPapers')

assert.ok(paperCenter, '考试中心路由必须存在')
assert.equal(paperCenter.meta?.title, '考试中心', '菜单名称必须明确显示为考试中心')
assert.notEqual(paperCenter.meta?.isHide, true, '考试中心不能在菜单中隐藏')

for (const role of ['R_USER', 'R_ADMIN', 'R_SUPER']) {
  assert.ok(paperCenter.meta?.roles?.includes(role), `考试中心必须对 ${role} 可见`)
}

console.log('Bigo paper center menu tests passed')
