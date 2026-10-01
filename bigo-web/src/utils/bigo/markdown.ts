import katex from 'katex'

const URL_SAFE_PATTERN = /^(https?:\/\/|data:image\/)/i

export function renderQuestionMarkdown(markdown: string | undefined): string {
  const source = String(markdown || '').trim()
  if (!source) {
    return ''
  }

  const lines = source.replace(/\r\n/g, '\n').split('\n')
  const blocks: string[] = []
  let index = 0

  while (index < lines.length) {
    const line = lines[index]
    const trimmed = line.trim()

    if (!trimmed) {
      index++
      continue
    }

    const codeStart = trimmed.match(/^```([\w-]*)\s*$/)
    if (codeStart) {
      const codeLines: string[] = []
      index++
      while (index < lines.length && !lines[index].trim().startsWith('```')) {
        codeLines.push(lines[index])
        index++
      }
      if (index < lines.length) {
        index++
      }
      const lang = escapeHtml(codeStart[1] || '')
      blocks.push(
        `<pre><code class="language-${lang}">${escapeHtml(codeLines.join('\n'))}</code></pre>`
      )
      continue
    }

    const headingMatch = trimmed.match(/^(#{1,6})\s+(.+)$/)
    if (headingMatch) {
      const level = Math.min(headingMatch[1].length, 6)
      blocks.push(`<h${level}>${renderInline(headingMatch[2])}</h${level}>`)
      index++
      continue
    }

    if (/^(-{3,}|\*{3,}|_{3,})$/.test(trimmed)) {
      blocks.push('<hr>')
      index++
      continue
    }

    if (isTableStart(lines, index)) {
      const tableLines: string[] = []
      tableLines.push(lines[index], lines[index + 1])
      index += 2
      while (index < lines.length && isTableRow(lines[index])) {
        tableLines.push(lines[index])
        index++
      }
      blocks.push(renderTable(tableLines))
      continue
    }

    if (/^>\s?/.test(trimmed)) {
      const quoteLines: string[] = []
      while (index < lines.length && /^>\s?/.test(lines[index].trim())) {
        quoteLines.push(lines[index].trim().replace(/^>\s?/, ''))
        index++
      }
      blocks.push(`<blockquote>${renderQuestionMarkdown(quoteLines.join('\n'))}</blockquote>`)
      continue
    }

    if (parseListItem(line)) {
      const items: MarkdownListItem[] = []
      while (index < lines.length) {
        const item = parseListItem(lines[index])
        if (!item) break
        items.push(item)
        index++
      }
      blocks.push(renderListItems(items))
      continue
    }

    const paragraphLines: string[] = []
    while (index < lines.length && lines[index].trim() && !isBlockStart(lines, index)) {
      paragraphLines.push(lines[index].trim())
      index++
    }
    if (paragraphLines.length === 0) {
      blocks.push(`<p>${renderInline(trimmed)}</p>`)
      index++
      continue
    }
    blocks.push(`<p>${renderInline(paragraphLines.join('\n'))}</p>`)
  }

  return blocks.join('\n')
}

function renderInline(value: string): string {
  const protectedMath = protectMath(value)
  // Only turn line breaks from the Markdown source into <br>. KaTeX may emit
  // line breaks inside SVG path data (notably for \\sqrt); changing those after
  // math has been restored corrupts the SVG and makes the radical disappear.
  let html = escapeHtml(protectedMath.source).replace(/\n/g, '<br>')

  html = html.replace(
    /!\[([^\]]*)\]\(([^)\s]+)(?:\s+&quot;[^&]*&quot;)?\)/g,
    (_match, alt, url) => {
      const safeUrl = normalizeSafeUrl(url)
      if (!safeUrl) {
        return escapeHtml(alt)
      }
      return `<img src="${safeUrl}" alt="${escapeAttr(alt)}" loading="lazy">`
    }
  )

  html = html.replace(/\[([^\]]+)\]\(([^)\s]+)\)/g, (_match, label, url) => {
    const safeUrl = normalizeSafeUrl(url)
    if (!safeUrl) {
      return label
    }
    return `<a href="${safeUrl}" target="_blank" rel="noopener noreferrer">${label}</a>`
  })

  html = html.replace(/`([^`]+)`/g, '<code>$1</code>')
  html = html.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>')
  html = html.replace(/\*([^*]+)\*/g, '<em>$1</em>')
  protectedMath.rendered.forEach((math, index) => {
    html = html.split(mathPlaceholder(index)).join(math)
  })
  return html
}

function protectMath(value: string): { source: string; rendered: string[] } {
  const rendered: string[] = []
  const store = (formula: string, displayMode: boolean, original: string): string => {
    const normalized = formula.trim()
    if (!normalized) return original
    const index = rendered.length
    rendered.push(
      katex.renderToString(normalized, {
        displayMode,
        throwOnError: false,
        strict: false,
        output: 'html'
      })
    )
    return mathPlaceholder(index)
  }

  let source = value
  source = source.replace(/\$\$([\s\S]+?)\$\$/g, (original, formula) =>
    store(formula, true, original)
  )
  source = source.replace(/\\\[([\s\S]+?)\\\]/g, (original, formula) =>
    store(formula, true, original)
  )
  source = source.replace(/\\\$([\s\S]+?)\\\$/g, (original, formula) =>
    store(formula, false, original)
  )
  source = source.replace(/\\\(([\s\S]+?)\\\)/g, (original, formula) =>
    store(formula, false, original)
  )
  source = source.replace(
    /(^|[^\\])\$([^$\n]+?)\$/g,
    (original, prefix, formula) => prefix + store(formula, false, original.slice(prefix.length))
  )
  source = source.replace(
    /\\begin\{(cases|aligned|alignedat|array|matrix|pmatrix|bmatrix|Bmatrix|vmatrix|Vmatrix|gathered)\}[\s\S]+?\\end\{\1\}/g,
    (original) => store(original, true, original)
  )
  return { source, rendered }
}

function mathPlaceholder(index: number): string {
  return `@@BIGOMATH${index}@@`
}

function isBlockStart(lines: string[], index: number): boolean {
  const trimmed = lines[index].trim()
  return (
    /^```/.test(trimmed) ||
    /^(#{1,6})\s+/.test(trimmed) ||
    /^(-{3,}|\*{3,}|_{3,})$/.test(trimmed) ||
    /^>\s?/.test(trimmed) ||
    Boolean(parseListItem(lines[index])) ||
    isTableStart(lines, index)
  )
}

interface MarkdownListItem {
  indent: number
  ordered: boolean
  start: number
  content: string
}

function parseListItem(line: string | undefined): MarkdownListItem | undefined {
  const match = String(line || '').match(/^(\s*)([-+*]|\d+[.)])\s+(.+)$/)
  if (!match) return undefined

  const marker = match[2]
  const ordered = /^\d/.test(marker)
  return {
    indent: match[1].replace(/\t/g, '    ').length,
    ordered,
    start: ordered ? Number.parseInt(marker, 10) || 1 : 1,
    content: match[3]
  }
}

function renderListItems(items: MarkdownListItem[]): string {
  let index = 0
  let html = ''
  while (index < items.length) {
    const rendered = renderListLevel(items, index, items[index].indent)
    html += rendered.html
    index = rendered.nextIndex
  }
  return html
}

function renderListLevel(
  items: MarkdownListItem[],
  startIndex: number,
  indent: number
): { html: string; nextIndex: number } {
  const ordered = items[startIndex].ordered
  const tag = ordered ? 'ol' : 'ul'
  const startAttribute =
    ordered && items[startIndex].start !== 1 ? ` start="${items[startIndex].start}"` : ''
  const renderedItems: string[] = []
  let index = startIndex

  while (index < items.length) {
    const item = items[index]
    if (item.indent < indent || (item.indent === indent && item.ordered !== ordered)) break
    if (item.indent > indent) break

    let content = renderInline(item.content)
    index++
    while (index < items.length && items[index].indent > indent) {
      const nested = renderListLevel(items, index, items[index].indent)
      content += nested.html
      index = nested.nextIndex
    }
    renderedItems.push(`<li>${content}</li>`)
  }

  return {
    html: `<${tag}${startAttribute}>${renderedItems.join('')}</${tag}>`,
    nextIndex: index
  }
}

function isTableStart(lines: string[], index: number): boolean {
  return isTableRow(lines[index]) && index + 1 < lines.length && isTableSeparator(lines[index + 1])
}

function isTableRow(line: string | undefined): boolean {
  const value = String(line || '').trim()
  return value.includes('|') && value.replace(/\|/g, '').trim() !== ''
}

function isTableSeparator(line: string | undefined): boolean {
  const cells = splitTableRow(line)
  return cells.length > 0 && cells.every((cell) => /^:?-{3,}:?$/.test(cell.trim()))
}

function renderTable(lines: string[]): string {
  const header = splitTableRow(lines[0])
  const body = lines.slice(2).map(splitTableRow)
  const headerHtml = `<thead><tr>${header.map((cell) => `<th>${renderInline(cell.trim())}</th>`).join('')}</tr></thead>`
  const bodyHtml = `<tbody>${body
    .map((row) => `<tr>${row.map((cell) => `<td>${renderInline(cell.trim())}</td>`).join('')}</tr>`)
    .join('')}</tbody>`
  return `<table>${headerHtml}${bodyHtml}</table>`
}

function splitTableRow(line: string | undefined): string[] {
  const value = String(line || '').trim()
  const normalized = value.startsWith('|') ? value.slice(1) : value
  const withoutEndingPipe = normalized.endsWith('|') ? normalized.slice(0, -1) : normalized
  return withoutEndingPipe.split('|')
}

function normalizeSafeUrl(url: string): string {
  const value = String(url || '').trim()
  if (!URL_SAFE_PATTERN.test(value)) {
    return ''
  }
  return escapeAttr(value)
}

function escapeHtml(value: string): string {
  return String(value || '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

function escapeAttr(value: string): string {
  return escapeHtml(value).replace(/`/g, '&#96;')
}
