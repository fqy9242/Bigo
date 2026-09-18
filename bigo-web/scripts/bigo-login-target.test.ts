import assert from 'node:assert/strict'
import { resolveLoginTarget } from '../src/utils/bigo/login-target'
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
assert.equal(resolveDirectPaperScanHash('/', '', ''), undefined)
assert.equal(
  resolveDirectPaperScanHash('/paper/scan', '?code=BG0123456789ABCDEF', '#/paper/scan'),
  undefined
)

console.log('Bigo login target tests passed')
