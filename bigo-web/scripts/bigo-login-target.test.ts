import assert from 'node:assert/strict'
import { handleUnauthenticatedRoute, resolveLoginTarget } from '../src/utils/bigo/login-target'
import { resolveDirectPaperScanHash } from '../src/utils/bigo/paper-scan-entry'

assert.equal(resolveLoginTarget('user'), '/user-home')
assert.equal(resolveLoginTarget('user', '/user-banks'), '/user-banks')
assert.equal(resolveLoginTarget('admin'), '/admin/dashboard')
assert.equal(resolveLoginTarget('admin', '/user-banks'), '/admin/dashboard')

assert.equal(
  resolveDirectPaperScanHash('/paper/scan', '?code=BG0123456789ABCDEF', ''),
  '/#/paper/scan?code=BG0123456789ABCDEF'
)
assert.equal(
  resolveDirectPaperScanHash('/papers/BG0123456789ABCDEF', '', ''),
  '/#/user-papers/code/BG0123456789ABCDEF'
)
assert.equal(
  resolveDirectPaperScanHash('/papers/BGA3C5FD0D4CCA5218', '', ''),
  '/#/user-papers/code/BGA3C5FD0D4CCA5218'
)
assert.equal(
  resolveDirectPaperScanHash('/papers/BGA3C5FD0D4CCA5218', '', '#/user-home'),
  '/#/user-papers/code/BGA3C5FD0D4CCA5218'
)
assert.equal(resolveDirectPaperScanHash('/', '', ''), undefined)
assert.equal(
  resolveDirectPaperScanHash('/paper/scan', '?code=BG0123456789ABCDEF', '#/paper/scan'),
  undefined
)

const logoutCalls: unknown[] = []
let protectedRouteNavigation: unknown
const protectedRouteAllowed = handleUnauthenticatedRoute(
  '/user-papers/code/BGA3C5FD0D4CCA5218',
  (options) => logoutCalls.push(options),
  (target) => {
    protectedRouteNavigation = target
  }
)
assert.equal(protectedRouteAllowed, false)
assert.deepEqual(logoutCalls, [{ redirect: false }])
assert.deepEqual(protectedRouteNavigation, {
  name: 'Login',
  query: { redirect: '/user-papers/code/BGA3C5FD0D4CCA5218' }
})

console.log('Bigo login target tests passed')
