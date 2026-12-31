import { inspectArticleLinks } from './article-import-links.js'
import { createUUID } from './uuid.js'
import { articleFilename } from './articles.js'

// Match the title and optional summary written by articleMarkdown() for site exports.
// Ordinary Markdown blockquotes and headings in the body stay untouched.
function documentFields(path, text) {
  const stem = path.split('/').at(-1).replace(/\.(md|markdown)$/i, '')
  const heading = /^(?:[ \t]*\r?\n)* {0,3}#[ \t]+([^\r\n]+)(?:\r?\n|$)/.exec(text)
  const title = heading?.[1].trim() || stem
  let content = heading ? text.slice(heading[0].length).replace(/^\r?\n/, '') : text
  let summary = ''
  const exportID = /-(\d+)$/.exec(stem)?.[1]
  if (heading && exportID && articleFilename({ title, id: exportID }) === stem + '.md') {
    const intro = /^> ([^\r\n]+)\r?\n\r?\n/.exec(content)
    if (intro && Array.from(intro[1]).length <= 500) {
      summary = intro[1]
      content = content.slice(intro[0].length)
    }
  }
  return { title, summary, content }
}

export function prepareArticles({ documents, assets }) {
  return documents.map(({ path, text, error }) => {
    const row = { path, selected: false, state: 'invalid', error }
    if (error) return row
    const fields = documentFields(path, text)
    if (!fields.content.trim()) return { ...row, error: '文章缺少正文' }
    try {
      const links = inspectArticleLinks(fields.content, path, assets)
      return {
        ...fields, path, links, requestID: createUUID(), selected: true, state: 'ready', error: '',
      }
    } catch (e) {
      return { ...row, error: e.message || '正文解析失败' }
    }
  })
}

// Leave space for the JSON envelope and the request size limit at the API.
const maxBatchBytes = 6 * 1024 * 1024

export async function importArticles(rows, { assets, uploaded, categoryID, tagIDs, upload, save, progress }) {
  const failedUploads = new Map()
  let batch = []
  let size = 0
  function fail(row, message) {
    row.state = 'failed'
    row.error = message
  }
  async function submit() {
    if (!batch.length) return
    progress(`正在保存 ${batch.length} 篇草稿…`)
    const results = await save(batch.map(({ item }) => item))
    const byKey = new Map(results.map((r) => [r.requestID, r]))
    for (const { row } of batch) {
      const saved = byKey.get(row.requestID)
      if (saved?.id && String(saved.id) !== '0') {
        row.state = 'done'
        row.id = String(saved.id)
      } else fail(row, saved?.message || '未取得保存结果，请重试')
    }
    batch = []
    size = 0
  }
  const pending = rows.filter(row => row.selected && ['ready', 'failed'].includes(row.state))
  for (const row of pending) {
    row.state = 'waiting'
    row.error = ''
  }
  try {
    for (const row of pending) {
      for (const path of row.links.paths) {
        if (uploaded.has(path)) continue
        if (!failedUploads.has(path)) {
          progress(`正在上传 ${path}`)
          try {
            const bytes = await assets.get(path)()
            const url = await upload(path, bytes)
            if (!url) throw new Error('上传未返回资源地址')
            uploaded.set(path, url)
          } catch (e) {
            if (e === 'cancel' || e === 'close' || [401, 403].includes(e.response?.status)) throw e
            failedUploads.set(path, `${path} 上传失败，${e.message || '请检查文件'}`)
          }
        }
        if (failedUploads.has(path)) {
          fail(row, failedUploads.get(path))
          break
        }
      }
      if (row.state === 'failed') continue
      const content = row.links.rewrite(uploaded)
      if (content.length > 500000 && Array.from(content).length > 500000) {
        fail(row, '替换资源链接后正文超过 50 万字，请缩短后重新导入')
        continue
      }
      const item = {
        requestID: row.requestID,
        input: {
          title: row.title.trim(), summary: row.summary, content,
          content_format: 'markdown', category_id: categoryID || '0', tag_ids: [...tagIDs],
        },
      }
      const bytes = new TextEncoder().encode(JSON.stringify(item)).byteLength + 1
      if (size + bytes > maxBatchBytes) await submit()
      batch.push({ row, item })
      size += bytes
    }
    await submit()
  } catch (e) {
    const message = e === 'cancel' || e === 'close' ? '操作已取消' : e.message || '导入中断，请重试'
    for (const row of pending) if (row.state === 'waiting') fail(row, message)
  }
}
