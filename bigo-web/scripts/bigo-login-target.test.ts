import assert from 'node:assert/strict'
import { resolveLoginTarget } from '../src/utils/bigo/login-target'

assert.equal(resolveLoginTarget('user'), '/user-home')
assert.equal(resolveLoginTarget('user', '/user-banks'), '/user-banks')
assert.equal(resolveLoginTarget('admin'), '/admin/dashboard')
assert.equal(resolveLoginTarget('admin', '/user-banks'), '/admin/dashboard')

console.log('Bigo login target tests passed')
