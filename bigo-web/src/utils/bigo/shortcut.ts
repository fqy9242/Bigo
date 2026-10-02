export const TRANSLATOR_TOGGLE_ACTION = 'translator.toggle'
export const DEFAULT_TRANSLATOR_SHORTCUT = 'Alt+T'
export const SHORTCUTS_UPDATED_EVENT = 'bigo:shortcuts-updated'
export const TRANSLATOR_TOGGLE_EVENT = 'bigo:translator-toggle'

const modifierOrder = ['Ctrl', 'Alt', 'Meta', 'Shift'] as const
const unsafeShortcuts = new Set([
  'Ctrl+A',
  'Ctrl+C',
  'Ctrl+F',
  'Ctrl+K',
  'Ctrl+L',
  'Ctrl+N',
  'Ctrl+O',
  'Ctrl+P',
  'Ctrl+R',
  'Ctrl+S',
  'Ctrl+T',
  'Ctrl+V',
  'Ctrl+W',
  'Ctrl+X',
  'Ctrl+Y',
  'Ctrl+Z',
  'Ctrl+Shift+T',
  'Ctrl+Shift+W',
  'Ctrl+Shift+Z',
  'Alt+F4',
  'Meta+A',
  'Meta+C',
  'Meta+F',
  'Meta+K',
  'Meta+L',
  'Meta+N',
  'Meta+O',
  'Meta+P',
  'Meta+Q',
  'Meta+R',
  'Meta+S',
  'Meta+T',
  'Meta+V',
  'Meta+W',
  'Meta+X',
  'Meta+Z',
  'Meta+Shift+T',
  'Meta+Shift+W',
  'Meta+Shift+Z'
])

function normalizePrimaryKey(value: string): string | undefined {
  const key = value.trim().toUpperCase()
  if (/^[A-Z0-9]$/.test(key) || /^F(?:[1-9]|1[0-2])$/.test(key)) return key
  return undefined
}

export function normalizeShortcut(value: unknown): string | undefined {
  const parts = String(value || '')
    .split('+')
    .map((part) => part.trim())
  if (!parts.length || parts.some((part) => !part)) return undefined

  const modifiers = new Set<string>()
  let primary = ''
  for (const part of parts) {
    const normalizedPart = part.toLowerCase()
    if (normalizedPart === 'ctrl' || normalizedPart === 'control') modifiers.add('Ctrl')
    else if (normalizedPart === 'alt' || normalizedPart === 'option') modifiers.add('Alt')
    else if (normalizedPart === 'shift') modifiers.add('Shift')
    else if (['meta', 'cmd', 'command'].includes(normalizedPart)) modifiers.add('Meta')
    else {
      if (primary) return undefined
      primary = normalizePrimaryKey(part) || ''
    }
  }
  if (!primary || !['Ctrl', 'Alt', 'Meta'].some((modifier) => modifiers.has(modifier))) {
    return undefined
  }

  const shortcut = [...modifierOrder.filter((modifier) => modifiers.has(modifier)), primary].join(
    '+'
  )
  return unsafeShortcuts.has(shortcut) ? undefined : shortcut
}

type ShortcutKeyboardEvent = Pick<
  KeyboardEvent,
  'key' | 'ctrlKey' | 'altKey' | 'shiftKey' | 'metaKey'
> & { code?: string }

function primaryKeyFromKeyboardEvent(event: ShortcutKeyboardEvent): string | undefined {
  const code = String(event.code || '')
  const codeMatch = /^(?:Key([A-Z])|Digit([0-9])|(F(?:[1-9]|1[0-2])))$/.exec(code)
  return normalizePrimaryKey(codeMatch?.[1] || codeMatch?.[2] || codeMatch?.[3] || event.key)
}

export function shortcutFromKeyboardEvent(event: ShortcutKeyboardEvent): string | undefined {
  if (['Control', 'Alt', 'Shift', 'Meta'].includes(event.key)) return undefined
  const primary = primaryKeyFromKeyboardEvent(event)
  if (!primary) return undefined
  const parts = [
    event.ctrlKey ? 'Ctrl' : '',
    event.altKey ? 'Alt' : '',
    event.shiftKey ? 'Shift' : '',
    event.metaKey ? 'Meta' : '',
    primary
  ].filter(Boolean)
  return normalizeShortcut(parts.join('+'))
}

export function eventMatchesShortcut(event: ShortcutKeyboardEvent, shortcut: unknown): boolean {
  const expected = normalizeShortcut(shortcut)
  return Boolean(expected && shortcutFromKeyboardEvent(event) === expected)
}

export function formatShortcutForPlatform(shortcut: unknown, isMac: boolean): string {
  const normalized = normalizeShortcut(shortcut) || String(shortcut || '').trim()
  if (!normalized) return ''

  const labels: Record<string, string> = isMac
    ? { Ctrl: '⌃', Alt: '⌥', Meta: '⌘', Shift: '⇧' }
    : { Ctrl: 'Ctrl', Alt: 'Alt', Meta: 'Meta', Shift: 'Shift' }
  return normalized
    .split('+')
    .map((part) => labels[part] || part)
    .join(isMac ? ' ' : ' + ')
}

export function isApplePlatform(): boolean {
  if (typeof navigator === 'undefined') return false
  return /Mac|iPhone|iPad|iPod/i.test(navigator.platform || navigator.userAgent)
}
