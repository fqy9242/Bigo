(function () {
  'use strict'

  const safeURLPattern = /^(https?:\/\/|data:image\/)/i
  const fontLoadErrorMarker = 'BIGO_PDF_FONT_LOAD_FAILED'

  function escapeHTML(value) {
    return String(value || '')
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;')
  }

  function escapeAttribute(value) {
    return escapeHTML(value).replace(/`/g, '&#96;')
  }

  function normalizeSafeURL(value) {
    const url = String(value || '').trim()
    return safeURLPattern.test(url) ? escapeAttribute(url) : ''
  }

  function mathPlaceholder(index) {
    return `@@BIGOMATH${index}@@`
  }

  function protectMath(value) {
    const rendered = []
    const store = (formula, displayMode, original) => {
      const normalized = String(formula || '').trim()
      if (!normalized) return original
      const index = rendered.length
      rendered.push(
        window.katex.renderToString(normalized, {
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
    source = source.replace(/(^|[^\\])\$([^$\n]+?)\$/g, (original, prefix, formula) => {
      return prefix + store(formula, false, original.slice(prefix.length))
    })
    source = source.replace(
      /\\begin\{(cases|aligned|alignedat|array|matrix|pmatrix|bmatrix|Bmatrix|vmatrix|Vmatrix|gathered)\}[\s\S]+?\\end\{\1\}/g,
      (original) => store(original, true, original)
    )
    return { source, rendered }
  }

  function renderInline(value) {
    const protectedMath = protectMath(value)
    // Replace source line breaks before restoring KaTeX HTML. KaTeX uses
    // multi-line SVG path data for radicals, which must remain untouched.
    let html = escapeHTML(protectedMath.source).replace(/\n/g, '<br>')
    html = html.replace(
      /!\[([^\]]*)\]\(([^)\s]+)(?:\s+&quot;[^&]*&quot;)?\)/g,
      (_match, alt, url) => {
        const safeURL = normalizeSafeURL(url)
        return safeURL
          ? `<img src="${safeURL}" alt="${escapeAttribute(alt)}">`
          : escapeHTML(alt)
      }
    )
    html = html.replace(/\[([^\]]+)\]\(([^)\s]+)\)/g, (_match, label, url) => {
      return normalizeSafeURL(url) ? label : escapeHTML(label)
    })
    html = html.replace(/`([^`]+)`/g, '<code>$1</code>')
    html = html.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>')
    html = html.replace(/__([^_]+)__/g, '<strong>$1</strong>')
    html = html.replace(/\*([^*]+)\*/g, '<em>$1</em>')
    protectedMath.rendered.forEach((math, index) => {
      html = html.split(mathPlaceholder(index)).join(math)
    })
    return html
  }

  function splitTableRow(line) {
    const value = String(line || '').trim()
    const normalized = value.startsWith('|') ? value.slice(1) : value
    return (normalized.endsWith('|') ? normalized.slice(0, -1) : normalized).split('|')
  }

  function isTableRow(line) {
    const value = String(line || '').trim()
    return value.includes('|') && value.replace(/\|/g, '').trim() !== ''
  }

  function isTableSeparator(line) {
    const cells = splitTableRow(line)
    return cells.length > 0 && cells.every((cell) => /^:?-{3,}:?$/.test(cell.trim()))
  }

  function isTableStart(lines, index) {
    return isTableRow(lines[index]) && index + 1 < lines.length && isTableSeparator(lines[index + 1])
  }

  function isBlockStart(lines, index) {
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

  function parseListItem(line) {
    const match = String(line || '').match(/^(\s*)([-+*]|\d+[.)])\s+(.+)$/)
    if (!match) return null

    const marker = match[2]
    const ordered = /^\d/.test(marker)
    return {
      indent: match[1].replace(/\t/g, '    ').length,
      ordered,
      start: ordered ? Number.parseInt(marker, 10) || 1 : 1,
      content: match[3]
    }
  }

  function renderListItems(items) {
    let index = 0
    let html = ''
    while (index < items.length) {
      const rendered = renderListLevel(items, index, items[index].indent)
      html += rendered.html
      index = rendered.nextIndex
    }
    return html
  }

  function renderListLevel(items, startIndex, indent) {
    const ordered = items[startIndex].ordered
    const tag = ordered ? 'ol' : 'ul'
    const startAttribute =
      ordered && items[startIndex].start !== 1 ? ` start="${items[startIndex].start}"` : ''
    const renderedItems = []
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

  function renderTable(lines) {
    const header = splitTableRow(lines[0])
    const body = lines.slice(2).map(splitTableRow)
    return `<table><thead><tr>${header
      .map((cell) => `<th>${renderInline(cell.trim())}</th>`)
      .join('')}</tr></thead><tbody>${body
      .map(
        (row) => `<tr>${row.map((cell) => `<td>${renderInline(cell.trim())}</td>`).join('')}</tr>`
      )
      .join('')}</tbody></table>`
  }

  function renderMarkdown(markdown) {
    const source = String(markdown || '').trim()
    if (!source) return ''
    const lines = source.replace(/\r\n/g, '\n').split('\n')
    const blocks = []
    let index = 0
    while (index < lines.length) {
      const trimmed = lines[index].trim()
      if (!trimmed) {
        index++
        continue
      }
      const codeStart = trimmed.match(/^```([\w-]*)\s*$/)
      if (codeStart) {
        const codeLines = []
        index++
        while (index < lines.length && !lines[index].trim().startsWith('```')) {
          codeLines.push(lines[index++])
        }
        if (index < lines.length) index++
        blocks.push(`<pre><code>${escapeHTML(codeLines.join('\n'))}</code></pre>`)
        continue
      }
      const heading = trimmed.match(/^(#{1,6})\s+(.+)$/)
      if (heading) {
        const level = Math.min(heading[1].length, 6)
        blocks.push(`<h${level}>${renderInline(heading[2])}</h${level}>`)
        index++
        continue
      }
      if (/^(-{3,}|\*{3,}|_{3,})$/.test(trimmed)) {
        blocks.push('<hr>')
        index++
        continue
      }
      if (isTableStart(lines, index)) {
        const tableLines = [lines[index], lines[index + 1]]
        index += 2
        while (index < lines.length && isTableRow(lines[index])) tableLines.push(lines[index++])
        blocks.push(renderTable(tableLines))
        continue
      }
      if (/^>\s?/.test(trimmed)) {
        const quoteLines = []
        while (index < lines.length && /^>\s?/.test(lines[index].trim())) {
          quoteLines.push(lines[index++].trim().replace(/^>\s?/, ''))
        }
        blocks.push(`<blockquote>${renderMarkdown(quoteLines.join('\n'))}</blockquote>`)
        continue
      }
      if (parseListItem(lines[index])) {
        const items = []
        while (index < lines.length) {
          const item = parseListItem(lines[index])
          if (!item) break
          items.push(item)
          index++
        }
        blocks.push(renderListItems(items))
        continue
      }
      const paragraph = []
      while (index < lines.length && lines[index].trim() && !isBlockStart(lines, index)) {
        paragraph.push(lines[index++].trim())
      }
      if (paragraph.length === 0) {
        paragraph.push(trimmed)
        index++
      }
      blocks.push(`<p>${renderInline(paragraph.join('\n'))}</p>`)
    }
    return blocks.join('\n')
  }

  function fitWideMath() {
    document.querySelectorAll('.katex-display').forEach((display) => {
      const formula = display.querySelector('.katex')
      if (!formula) return
      const available = display.clientWidth
      const actual = formula.scrollWidth
      if (actual > available && available > 0) {
        formula.style.fontSize = `${Math.max(0.68, available / actual)}em`
      }
    })
  }

  function hydrate() {
    const payload = JSON.parse(document.getElementById('paper-markdown-data').textContent || '{}')
    const values = Array.isArray(payload.values) ? payload.values : []
    document.querySelectorAll('[data-markdown-index]').forEach((element) => {
      const index = Number(element.getAttribute('data-markdown-index'))
      element.innerHTML = renderMarkdown(values[index] || '')
    })
    const images = Array.from(document.images)
    return Promise.all(
      images.map((image) => {
        if (image.complete) return Promise.resolve()
        return new Promise((resolve) => {
          image.addEventListener('load', resolve, { once: true })
          image.addEventListener('error', resolve, { once: true })
        })
      })
    )
      .then(() => document.fonts.ready)
      .then(fitWideMath)
  }

  function loadRequiredPaperFonts() {
    if (!document.fonts) return Promise.reject(new Error('FontFaceSet is unavailable'))
    const sample = '中文字体校验：错题复习卷'
    return Promise.allSettled([
      document.fonts.load('400 16px BigoPaper', sample),
      document.fonts.load('700 16px BigoPaper', sample)
    ])
      .then(() => document.fonts.ready)
      .then(() => {
        if (!hasDistinctChineseGlyphs(400) || !hasDistinctChineseGlyphs(700)) {
          throw new Error('Chinese paper font failed to load')
        }
      })
  }

  function hasDistinctChineseGlyphs(weight) {
    const canvas = document.createElement('canvas')
    canvas.width = 64
    canvas.height = 64
    const context = canvas.getContext('2d', { willReadFrequently: true })
    if (!context) return false
    context.font = `${weight} 34px BigoPaper, "Noto Sans SC", "Alibaba PuHuiTi", "Microsoft YaHei", sans-serif`
    context.fillStyle = '#000'
    context.textBaseline = 'alphabetic'
    const signatures = new Set()
    for (const glyph of ['永', '题', '复', '习']) {
      context.clearRect(0, 0, canvas.width, canvas.height)
      context.fillText(glyph, 8, 44)
      const pixels = context.getImageData(0, 0, canvas.width, canvas.height).data
      let hash = 2166136261
      let ink = 0
      for (let index = 3; index < pixels.length; index += 4) {
        const alpha = pixels[index]
        if (alpha === 0) continue
        ink++
        hash ^= index * 31 + alpha
        hash = Math.imul(hash, 16777619)
      }
      if (ink === 0) return false
      signatures.add(`${ink}:${hash >>> 0}`)
    }
    return signatures.size >= 3
  }

  function markRenderFailure() {
    document.title = fontLoadErrorMarker
    document.body.innerHTML = `<pre>${fontLoadErrorMarker}</pre>`
    document.documentElement.dataset.paperReady = 'error'
  }

  function markRenderSuccess() {
    const title = document.querySelector('meta[name="bigo-paper-title"]')?.content || 'Bigo Paper'
    document.title = title
    if (document.querySelector('[data-bigo-export-target]')) {
      document.documentElement.dataset.bigoContentHeight = String(
        Math.ceil(Math.max(document.body.scrollHeight, document.documentElement.scrollHeight))
      )
    }
    document.documentElement.dataset.paperReady = 'true'
  }

  loadRequiredPaperFonts()
    .then(hydrate)
    .then(markRenderSuccess)
    .catch(markRenderFailure)
})()
