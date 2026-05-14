const URL_SAFE_PATTERN = /^(https?:\/\/|data:image\/)/i

export function renderQuestionMarkdown(markdown: string | undefined): string {
  const source = String(markdown || '').trim()
  if (!source) {
    return ''
  }

  const blocks = source.split(/\n{2,}/)
  return blocks.map(renderBlock).join('\n')
}

function renderBlock(block: string): string {
  const value = block.trim()

  const codeMatch = value.match(/^```([\w-]*)\n([\s\S]*?)```$/)
  if (codeMatch) {
    const lang = escapeHtml(codeMatch[1] || '')
    return `<pre><code class="language-${lang}">${escapeHtml(codeMatch[2] || '')}</code></pre>`
  }

  const headingMatch = value.match(/^(#{1,4})\s+(.+)$/)
  if (headingMatch) {
    const level = headingMatch[1].length
    return `<h${level}>${renderInline(headingMatch[2])}</h${level}>`
  }

  const lines = value.split('\n').filter((line) => line.trim() !== '')
  if (lines.length > 0 && lines.every((line) => /^[-*]\s+/.test(line.trim()))) {
    return `<ul>${lines.map((line) => `<li>${renderInline(line.trim().replace(/^[-*]\s+/, ''))}</li>`).join('')}</ul>`
  }

  if (lines.length > 0 && lines.every((line) => /^\d+\.\s+/.test(line.trim()))) {
    return `<ol>${lines.map((line) => `<li>${renderInline(line.trim().replace(/^\d+\.\s+/, ''))}</li>`).join('')}</ol>`
  }

  return `<p>${renderInline(value).replace(/\n/g, '<br>')}</p>`
}

function renderInline(value: string): string {
  let html = escapeHtml(value)

  html = html.replace(/!\[([^\]]*)\]\(([^)\s]+)(?:\s+&quot;[^&]*&quot;)?\)/g, (_match, alt, url) => {
    const safeUrl = normalizeSafeUrl(url)
    if (!safeUrl) {
      return escapeHtml(alt)
    }
    return `<img src="${safeUrl}" alt="${escapeAttr(alt)}" loading="lazy">`
  })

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
  return html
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
