import assert from 'node:assert/strict'

import {
  NOTE_PAPER_WIDTH_DEFAULT,
  NOTE_PAPER_WIDTH_MAXIMUM,
  NOTE_PAPER_WIDTH_MINIMUM,
  clampNotePaperWidth,
  notePaperWidthFromPointer,
  parseStoredLayoutDimension
} from '../src/utils/bigo/note-layout'

assert.equal(parseStoredLayoutDimension(null, NOTE_PAPER_WIDTH_DEFAULT), NOTE_PAPER_WIDTH_DEFAULT)
assert.equal(parseStoredLayoutDimension('', NOTE_PAPER_WIDTH_DEFAULT), NOTE_PAPER_WIDTH_DEFAULT)
assert.equal(parseStoredLayoutDimension('not-a-number', 288), 288)
assert.equal(parseStoredLayoutDimension('960', NOTE_PAPER_WIDTH_DEFAULT), 960)

assert.equal(clampNotePaperWidth(NOTE_PAPER_WIDTH_DEFAULT, 1800), NOTE_PAPER_WIDTH_DEFAULT)
assert.equal(clampNotePaperWidth(320, 1800), NOTE_PAPER_WIDTH_MINIMUM)
assert.equal(clampNotePaperWidth(1800, 1800), NOTE_PAPER_WIDTH_MAXIMUM)
assert.equal(clampNotePaperWidth(1200, 920), 920)
assert.equal(clampNotePaperWidth(1200, 560), 560)
assert.equal(clampNotePaperWidth(Number.NaN, 1600), NOTE_PAPER_WIDTH_DEFAULT)

const canvas = { left: 100, width: 1600 }
assert.equal(notePaperWidthFromPointer(1440, canvas), 1080)
assert.equal(notePaperWidthFromPointer(1100, canvas), NOTE_PAPER_WIDTH_MINIMUM)
assert.equal(notePaperWidthFromPointer(1700, canvas), NOTE_PAPER_WIDTH_MAXIMUM)

assert.equal(notePaperWidthFromPointer(700, { left: 100, width: 600 }), 600)

console.log('bigo daily-note paper layout tests passed')
