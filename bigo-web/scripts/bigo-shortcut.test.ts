import assert from 'node:assert/strict'
import {
  eventMatchesShortcut,
  normalizeShortcut,
  shortcutFromKeyboardEvent
} from '../src/utils/bigo/shortcut'

assert.equal(normalizeShortcut('shift + ctrl + y'), 'Ctrl+Shift+Y')
assert.equal(normalizeShortcut('alt+t'), 'Alt+T')
assert.equal(normalizeShortcut('T'), undefined)
assert.equal(normalizeShortcut('Shift+T'), undefined)
assert.equal(normalizeShortcut('Ctrl+W'), undefined)
assert.equal(normalizeShortcut('Ctrl+V'), undefined)
assert.equal(normalizeShortcut('Meta+T'), undefined)
assert.equal(normalizeShortcut('Meta+Shift+Z'), undefined)

const altT = {
  key: 't',
  ctrlKey: false,
  altKey: true,
  shiftKey: false,
  metaKey: false
} as KeyboardEvent
assert.equal(shortcutFromKeyboardEvent(altT), 'Alt+T')
assert.equal(eventMatchesShortcut(altT, 'Alt+T'), true)
assert.equal(eventMatchesShortcut({ ...altT, shiftKey: true } as KeyboardEvent, 'Alt+T'), false)

const ctrlShiftOne = {
  key: '!',
  code: 'Digit1',
  ctrlKey: true,
  altKey: false,
  shiftKey: true,
  metaKey: false
} as KeyboardEvent
assert.equal(shortcutFromKeyboardEvent(ctrlShiftOne), 'Ctrl+Shift+1')

console.log('Bigo shortcut tests passed')
