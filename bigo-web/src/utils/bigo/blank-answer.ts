export interface BlankAnswerDraft {
  kind: 'bigo-blank-v1'
  answers: string[]
  images: string[]
  math: boolean
}

const MAX_BLANKS = 20
const blankMarker =
  /\\underline\{(?:\s|\\quad|\\qquad|\\[,;]|\\_)*\}|(?:\\_){2,}|_{2,}|(?:\\left\s*)?[（(](?:\s|\\quad|\\qquad|\\[,;])*(?:\\right\s*)?[）)]/g

export function inferBlankCount(title: string): number {
  const source = title.replace(/```[\s\S]*?```/g, '').replace(/!?\[[^\]]*\]\([^)]*\)/g, '')
  const markers = [...source.matchAll(blankMarker)].filter((match) => {
    // f() in code/function notation is not an answer slot.
    return !(/^[（(]\s*[）)]$/.test(match[0]) && /[\w]/.test(source[(match.index || 0) - 1] || ''))
  })
  return Math.min(MAX_BLANKS, Math.max(1, markers.length))
}

export function blankQuestionUsesMath(title: string): boolean {
  return /\$|\\(?:frac|dfrac|tfrac|sqrt|ln|int|sum|sin|cos|begin|\(|\[)|[²³√]/.test(title)
}

export function safeBlankImage(value: unknown): string {
  const url = String(value || '').trim()
  return /^(?:https?:\/\/|\/(?!\/))[^\s<>()[\]"']+$/.test(url) ? url : ''
}

export function unwrapBlankMath(value: string): string {
  return value
    .trim()
    .replace(/^\$\$([\s\S]*)\$\$$/, '$1')
    .replace(/^\$([^$]*)\$$/, '$1')
    .replace(/^\\\(([\s\S]*)\\\)$/, '$1')
    .replace(/^\\\[([\s\S]*)\\\]$/, '$1')
    .trim()
}

export function readBlankAnswer(value: string, title: string): BlankAnswerDraft {
  const count = inferBlankCount(title)
  const empty = (): BlankAnswerDraft => ({
    kind: 'bigo-blank-v1',
    answers: Array(count).fill(''),
    images: [],
    math: blankQuestionUsesMath(title)
  })
  try {
    const data = JSON.parse(value)
    if (data?.kind === 'bigo-blank-v1' && Array.isArray(data.answers)) {
      return {
        kind: 'bigo-blank-v1',
        answers: data.answers
          .slice(0, MAX_BLANKS)
          .map((answer: unknown) => String(answer || ''))
          .concat(data.answers.length ? [] : ['']),
        images: Array.isArray(data.images)
          ? data.images.map(safeBlankImage).filter(Boolean).slice(0, 8)
          : [],
        math: typeof data.math === 'boolean' ? data.math : blankQuestionUsesMath(title)
      }
    }
  } catch {
    /* Plain text and saved Markdown from older submissions remain readable. */
  }
  const draft = empty()
  if (!value.trim()) return draft
  draft.images = [...value.matchAll(/!\[[^\]]*\]\(([^\s)]+)\)/g)]
    .map((m) => safeBlankImage(m[1]))
    .filter(Boolean)
    .slice(0, 8)
  const prose = value
    .replace(/!\[[^\]]*\]\([^)]*\)/g, '')
    .replace(/^### 手写作答\s*$/gm, '')
    .trim()
  const headings = [...prose.matchAll(/^### 第 (\d+) 空\s*\n/gm)]
  if (headings.length) {
    draft.answers = Array(
      headings.reduce((size, h) => Math.min(MAX_BLANKS, Math.max(size, Number(h[1]))), count)
    ).fill('')
    headings.forEach((h, index) => {
      const slot = Number(h[1]) - 1
      if (slot >= 0 && slot < MAX_BLANKS)
        draft.answers[slot] = unwrapBlankMath(
          prose.slice(h.index! + h[0].length, headings[index + 1]?.index ?? prose.length)
        )
    })
  } else {
    // A semicolon is an explicit legacy multi-blank delimiter; never split on
    // commas, because coordinates, intervals and matrices contain them.
    const parts = count > 1 ? prose.split(/[；;]/) : [prose]
    if (parts.length === count) draft.answers = parts.map(unwrapBlankMath)
    else draft.answers[0] = unwrapBlankMath(prose)
  }
  return draft
}

export function writeBlankDraft(draft: BlankAnswerDraft): string {
  if (!draft.answers.some((answer) => answer.trim()) && !draft.images.length) return ''
  return JSON.stringify({
    ...draft,
    kind: 'bigo-blank-v1',
    answers: draft.answers.slice(0, MAX_BLANKS),
    images: draft.images.map(safeBlankImage).filter(Boolean).slice(0, 8)
  })
}

export function blankAnswerNeedsAI(draft: BlankAnswerDraft): boolean {
  return draft.math || draft.answers.length > 1 || draft.images.length > 0
}

export function blankAnswerSubmission(
  value: string,
  title: string
): {
  userAnswer: string
  needsAI: boolean
  missing: number[]
} {
  const draft = readBlankAnswer(value, title)
  const missing = draft.answers.flatMap((answer, index) => (answer.trim() ? [] : [index + 1]))
  const filled = draft.answers.some((answer) => answer.trim())
  const answers = filled
    ? draft.answers
        .map((answer, index) => {
          const raw = answer.trim()
          const content = raw && draft.math ? `$${unwrapBlankMath(raw)}$` : raw
          return draft.answers.length > 1 ? `### 第 ${index + 1} 空\n${content}` : content
        })
        .join('\n\n')
    : ''
  const images = draft.images.length
    ? `### 手写作答\n${draft.images.map((url) => `![手写作答](${url})`).join('\n\n')}`
    : ''
  return {
    userAnswer: [answers, images].filter(Boolean).join('\n\n'),
    needsAI: blankAnswerNeedsAI(draft) || blankQuestionUsesMath(title),
    missing: draft.images.length ? [] : missing
  }
}

export function blankFormulaPreview(value: string): string {
  const raw = unwrapBlankMath(value)
  return raw ? `$${raw}$` : ''
}
