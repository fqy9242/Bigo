import assert from 'node:assert/strict'
import { bigoUserRoutes } from '../src/router/modules/bigo-user'
import { resolveParentBreadcrumb } from '../src/utils/bigo/breadcrumb'

const practiceRoute = bigoUserRoutes.find((route) => route.name === 'UserPractice')

assert.ok(practiceRoute, '刷题路由必须存在')
assert.equal(practiceRoute.meta.keepAlive, true, '刷题页离开后必须保留当前题状态')
assert.notEqual(practiceRoute.meta.isHideTab, true, '刷题页必须保留可返回的工作标签')
assert.equal(practiceRoute.meta.parentPath, '/user-banks', '刷题面包屑必须关联我的题库')

const parent = resolveParentBreadcrumb(practiceRoute.meta.parentPath, [
  { path: '/user-home', meta: { title: '学习概览' } },
  { path: '/user-banks', meta: { title: '我的题库' } }
])
assert.equal(parent?.path, '/user-banks')
assert.equal(parent?.meta.title, '我的题库')

console.log('Bigo practice route tests passed')
