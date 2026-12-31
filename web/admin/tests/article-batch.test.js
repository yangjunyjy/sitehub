import test from 'node:test'
import assert from 'node:assert/strict'
import { collectTrash, runArticleBatch } from '../src/utils/article-batch.js'
import { prepareArticles, importArticles } from '../src/utils/article-import.js'
import { articleFilename, articleMarkdown } from '../src/utils/articles.js'

test('import recognises a SiteHub export without stripping ordinary quotes', () => {
  const original = { id: '587', title: 'Go / Vue', summary: '发布摘要', content: '正文' }
  const rows = prepareArticles({
    documents: [
      { path: articleFilename(original), text: articleMarkdown(original) },
      { path: '教程-1.md', text: '# 第一篇\r\n\r\n> 原文引用\r\n\r\n内容' },
      { path: '未命名.md', text: '没有标题的内容' },
      { path: '只有标题.md', text: '# 标题' },
    ], assets: new Map(),
  })
  assert.equal(rows[0].title, original.title)
  assert.equal(rows[0].summary, original.summary)
  assert.equal(rows[0].content, original.content)
  assert.equal(rows[1].summary, '')
  assert.match(rows[1].content, /^> 原文引用/)
  assert.equal(rows[2].title, '未命名')
  assert.equal(rows[3].state, 'invalid')
})

test('a lost batch response keeps operation IDs, uploaded URLs and input stable for retry', async () => {
  const assets = new Map([['图.png', async () => new Uint8Array([9])]])
  const rows = prepareArticles({ documents: [{ path: '图文.md', text: '![图](图.png)' }], assets })
  const batches = []
  let uploads = 0
  const options = {
    assets, uploaded: new Map(), categoryID: '7', tagIDs: ['9'], progress() {},
    async upload() { uploads++; return '/uploads/example.png' },
    async save(items) {
      batches.push(items)
      if (batches.length === 1) throw new Error('timeout')
      return [{ requestID: items[0].requestID, id: '11' }]
    },
  }
  await importArticles(rows, options)
  assert.equal(rows[0].state, 'failed')
  await importArticles(rows, options)
  assert.equal(rows[0].state, 'done')
  assert.equal(uploads, 1)
  assert.deepEqual(batches[0], batches[1])
  assert.deepEqual(batches[1][0].input, {
    title: '图文', content: '![图](/uploads/example.png)', content_format: 'markdown',
    category_id: '7', tag_ids: ['9'], summary: '',
  })
})

test('clear takes a complete snapshot, then sends groups of 50 and reports individual errors', async () => {
  const trashed = Array.from({ length: 101 }, (_, i) => ({
    id: String(i + 1), version: '9', deleted_at: '2026-01-01', title: '条目'+i,
  }))
  const rows = await collectTrash(async ({ page, pageSize, trash }) => {
    assert.equal(trash, true)
    return { items: trashed.slice((page - 1) * pageSize, page * pageSize), total: 101 }
  })
  const sizes = []
  const { succeeded, failed } = await runArticleBatch(rows, async group => {
    sizes.push(group.length)
    return group.map(({ id }) => ({ id, message: id === '52' ? '已恢复' : '' })).reverse()
  })
  assert.deepEqual(sizes, [50, 50, 1])
  assert.equal(succeeded.length, 100)
  assert.equal(failed[0].row.id, '52')
  assert.equal(failed[0].message, '已恢复')
})

test('clear stops before confirmation when pages shift or an article is live', async () => {
  const row = { id: '9', version: '2', deleted_at: '2026-01-01' }
  await assert.rejects(collectTrash(async () => ({ items: [row, row], total: 2 })), /发生变化/)
  await assert.rejects(collectTrash(async () => ({ items: [{ ...row, deleted_at: null }], total: 1 })), /发生变化/)
})
