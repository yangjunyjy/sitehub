import { marked } from 'marked'

// Keep article-to-article navigation intact. These are uploadable files, excluding Markdown.
const attachment = /\.(?:png|jpe?g|gif|webp|pdf|txt|zip|csv|json|ya?ml)$/i

function relativeFile(href) {
  let file = href.split(/[?#]/, 1)[0]
  try {
    file = decodeURIComponent(file)
  } catch {
    // A literal % is also legal in a ZIP entry name.
  }
  file = file.replaceAll('\\', '/').normalize('NFC')
  if (!file || /^(?:\/|[a-z][a-z\d+.-]*:)/i.test(file)) return ''
  return file
}

function archivePath(article, file) {
  const parts = article.split('/').slice(0, -1)
  for (const part of file.split('/')) {
    if (!part || part === '.') continue
    if (part === '..') {
      if (!parts.length) return null
      parts.pop()
    } else parts.push(part)
  }
  return parts.join('/')
}

// Marked unescapes punctuation in href. Measure the original span, including escapes.
function destinationEnd(content, start, href) {
  let end = start
  for (let i = 0; i < href.length; i++) {
    if (content[end] === '\\' && /[!-/:-@[-`{-~]/.test(href[i]) && content[end + 1] === href[i])
      end++
    if (content[end++] !== href[i]) return null
  }
  return end
}

export function inspectArticleLinks(content, path, assets) {
  const edits = new Map()
  const missing = new Set()
  // Marked exposes no source offsets. Tag destinations in a parsing copy so identical text
  // inside code is untouched and all uses of a reference share its definition's offset.
  const indexed = content.replace(
    /\][(:]\s*<?/g,
    (prefix, offset) => prefix + '\uE000' + (offset + prefix.length) + '\uE000',
  )
  if (indexed !== content) {
    let inRawBlock = false
    marked.walkTokens(marked.lexer(indexed), (token) => {
      if (token.type === 'html') inRawBlock = token.inRawBlock
      if (inRawBlock || (token.type !== 'image' && token.type !== 'link')) return
      const marker = /^\uE000(\d+)\uE000/.exec(token.href)
      if (!marker) return
      const start = Number(marker[1])
      if (edits.has(start)) return
      const href = token.href.slice(marker[0].length)
      const file = relativeFile(href)
      if (!file || (token.type === 'link' && !attachment.test(file))) return
      const end = destinationEnd(content, start, href)
      if (end === null) return
      const key = archivePath(path, file)
      if (!key || !assets.has(key)) {
        missing.add(href)
        return
      }
      const fragment = href.includes('#') ? href.slice(href.indexOf('#')) : ''
      edits.set(start, { start, end, key, fragment })
    })
  }
  const spans = [...edits.values()].sort((a, b) => a.start - b.start)
  return {
    paths: [...new Set(spans.map(({ key }) => key))],
    missing: [...missing],
    rewrite(urls) {
      let result = ''
      let cursor = 0
      for (const { start, end, key, fragment } of spans) {
        const url = urls.get(key)
        if (!url) continue
        result += content.slice(cursor, start) + url + fragment
        cursor = end
      }
      return result + content.slice(cursor)
    },
  }
}
