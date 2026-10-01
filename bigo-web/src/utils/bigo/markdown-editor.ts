export function getMarkdownEditorValue(value: unknown): string {
  if (value === undefined || value === null) {
    return ''
  }
  return String(value)
}

export interface MarkdownTextEditResult {
  value: string
  selectionStart: number
  selectionEnd: number
}

interface LineEdit {
  start: number
  remove: number
  insert: string
}

export function prefixMarkdownLines(
  value: string,
  selectionStart: number,
  selectionEnd: number,
  prefix: string
): MarkdownTextEditResult {
  const edits = selectedLineStarts(value, selectionStart, selectionEnd).map((start) => ({
    start,
    remove: 0,
    insert: prefix
  }))
  return applyLineEdits(value, selectionStart, selectionEnd, edits)
}

export function adjustMarkdownLineIndent(
  value: string,
  selectionStart: number,
  selectionEnd: number,
  outdent: boolean,
  indent = '  '
): MarkdownTextEditResult {
  const edits = selectedLineStarts(value, selectionStart, selectionEnd).map((start) => {
    if (!outdent) return { start, remove: 0, insert: indent }
    const leading = value.slice(start).match(/^[ \t]+/)?.[0] || ''
    const removable = leading.startsWith('\t') ? 1 : Math.min(indent.length, leading.length)
    return { start, remove: removable, insert: '' }
  })
  return applyLineEdits(value, selectionStart, selectionEnd, edits)
}

export function continueMarkdownList(
  value: string,
  cursor: number
): MarkdownTextEditResult | undefined {
  const lineStart = value.lastIndexOf('\n', Math.max(0, cursor - 1)) + 1
  const lineBeforeCursor = value.slice(lineStart, cursor)
  const match = lineBeforeCursor.match(/^(\s*)([-+*]|(\d+)([.)]))\s+(.*)$/)
  if (!match) return undefined

  const [, indentation, marker, order, punctuation, content] = match
  const lineEndIndex = value.indexOf('\n', cursor)
  const lineEnd = lineEndIndex < 0 ? value.length : lineEndIndex
  if (!content.trim() && cursor === lineEnd) {
    if (indentation) {
      const nextIndentation = indentation.endsWith('\t')
        ? indentation.slice(0, -1)
        : indentation.slice(0, -Math.min(2, indentation.length))
      const replacement = `${nextIndentation}${marker} `
      return {
        value: value.slice(0, lineStart) + replacement + value.slice(cursor),
        selectionStart: lineStart + replacement.length,
        selectionEnd: lineStart + replacement.length
      }
    }
    return {
      value: value.slice(0, lineStart) + value.slice(cursor),
      selectionStart: lineStart,
      selectionEnd: lineStart
    }
  }

  const nextMarker = order ? `${Number(order) + 1}${punctuation}` : marker
  const insertion = `\n${indentation}${nextMarker} `
  return {
    value: value.slice(0, cursor) + insertion + value.slice(cursor),
    selectionStart: cursor + insertion.length,
    selectionEnd: cursor + insertion.length
  }
}

function selectedLineStarts(value: string, selectionStart: number, selectionEnd: number): number[] {
  const start = Math.max(0, Math.min(selectionStart, value.length))
  const end = Math.max(start, Math.min(selectionEnd, value.length))
  const effectiveEnd = end > start && value[end - 1] === '\n' ? end - 1 : end
  const firstLineStart = value.lastIndexOf('\n', Math.max(0, start - 1)) + 1
  const starts = [firstLineStart]
  let nextBreak = value.indexOf('\n', firstLineStart)
  while (nextBreak >= 0 && nextBreak < effectiveEnd) {
    starts.push(nextBreak + 1)
    nextBreak = value.indexOf('\n', nextBreak + 1)
  }
  return starts
}

function applyLineEdits(
  value: string,
  selectionStart: number,
  selectionEnd: number,
  edits: LineEdit[]
): MarkdownTextEditResult {
  let nextValue = value
  let offset = 0
  edits.forEach((edit) => {
    const start = edit.start + offset
    nextValue = nextValue.slice(0, start) + edit.insert + nextValue.slice(start + edit.remove)
    offset += edit.insert.length - edit.remove
  })

  const mapPosition = (position: number) => {
    let delta = 0
    for (const edit of edits) {
      if (position < edit.start) break
      if (position <= edit.start + edit.remove) {
        return edit.start + delta + edit.insert.length
      }
      delta += edit.insert.length - edit.remove
    }
    return position + delta
  }

  return {
    value: nextValue,
    selectionStart: mapPosition(selectionStart),
    selectionEnd: mapPosition(selectionEnd)
  }
}
