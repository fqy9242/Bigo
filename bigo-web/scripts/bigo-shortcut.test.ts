import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import {
  eventMatchesShortcut,
  formatShortcutForPlatform,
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
assert.equal(formatShortcutForPlatform('Alt+T', true), '⌥ T')
assert.equal(formatShortcutForPlatform('Meta+Shift+Y', true), '⌘ ⇧ Y')
assert.equal(formatShortcutForPlatform('Ctrl+Shift+Y', false), 'Ctrl + Shift + Y')

const settingsSource = readFileSync(
  new URL('../src/views/bigo/admin/shortcut-settings.vue', import.meta.url),
  'utf8'
)
assert.match(settingsSource, /@click="beginCapture\(binding\.action\)"/)
assert.match(
  settingsSource,
  /window\.addEventListener\('keydown', handleRecorderKeydown, true\)/,
  '快捷键录制必须在窗口捕获阶段监听，不能只依赖按钮焦点'
)

console.log('Bigo shortcut tests passed')
