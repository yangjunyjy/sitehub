import assert from 'node:assert/strict'
import { once } from 'node:events'
import { fileURLToPath } from 'node:url'
import JSZip from 'jszip'
import { chromium } from 'playwright'
import { createFrontendServer } from '../server/server.mjs'

async function archive() {
  const zip = new JSZip()
  zip.file('系列/第一篇-3.md', '# 第一篇\n\n> 导出时的摘要\n\n开篇 ![截图](../图.png)')
  zip.file('第二篇.markdown', '后续 ![同一张图](图.png)')
  zip.file('略过.md', '不选这篇。[附件](无需上传.txt)')
  zip.file('空白.md', '')
  zip.file('无需上传.txt', '忽略的附件')
  zip.file('图.png', Buffer.from(
    'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=',
    'base64',
  ))
  const buffer = await zip.generateAsync({ type: 'nodebuffer', compression: 'DEFLATE' })
  return { name: '笔记.zip', mimeType: 'application/zip', buffer }
}

const server = createFrontendServer({ dist: fileURLToPath(new URL('../dist/', import.meta.url)) })
server.listen(0, '127.0.0.1')
await once(server, 'listening')
let browser
try {
  browser = await chromium.launch({ channel: process.env.PLAYWRIGHT_CHANNEL || undefined })
  const page = await browser.newPage({ viewport: { width: 1440, height: 960 } })
  page.setDefaultTimeout(8000)
  const errors = [], imports = [], actions = []
  const articles = new Map()
  const assetURL = '/v1/blog/assets?id=2c9174b3-baf5-4784-a18d-4b00eecc81c3'
  let uploads = 0
  page.on('pageerror', error => errors.push(error.message))
  await page.addInitScript(() => sessionStorage.setItem('token', 'batch-test-session'))
  await page.route('**/v1/**', async route => {
    const request = route.request()
    const { pathname, searchParams } = new URL(request.url())
    let data = { items: [], total: 0 }
    if (pathname.endsWith('/auth/me')) data = { id: '1', roleIds: ['1'] }
    if (pathname.endsWith('/auth/permissions')) data = { items: ['*'] }
    if (pathname.endsWith('/auth/totp')) data = { enabled: false }
    if (pathname.endsWith('/auth/menus')) {
      data = { items: [{
        id: '1', menu_name: '文章管理', path: '/articles', component: 'blog/articles/index',
        menu_type: 2, status: 1, is_visible: true,
      }] }
    }
    if (pathname.endsWith('/articles/options')) data = { categories: [], tags: [] }
    if (pathname.endsWith('/assets/upload')) {
      uploads++
      data = { url: assetURL }
    }
    if (pathname.endsWith('/articles/import')) {
      const { items } = request.postDataJSON()
      imports.push(items)
      data = { items: items.map(({ input, requestID }) => {
        if (imports.length === 1 && input.title === '续篇')
          return { requestID, id: '0', message: '保存失败，请重试' }
        const id = String(articles.size + 1)
        articles.set(id, { id, title: input.title, status: 0, version: '1' })
        return { requestID, id, message: '' }
      }).reverse() }
    }
    if (pathname.endsWith('/articles/batch-action')) {
      const { action, items } = request.postDataJSON()
      actions.push({ action, items })
      for (const { id } of items) {
        const key = String(id)
        if (action === 'delete') Object.assign(articles.get(key), { deleted_at: '2026-12-31T12:00:00Z', version: '2' })
        if (action === 'purge') articles.delete(key)
      }
      data = { items: items.map(({ id }) => ({ id: String(id), message: '' })) }
    }
    if (pathname.endsWith('/admin/articles')) {
      const trash = searchParams.get('trash') === 'true'
      const items = [...articles.values()].filter(row => Boolean(row.deleted_at) === trash)
      data = { items, total: String(items.length) }
    }
    await route.fulfill({ json: { code: 0, data } })
  })

  const click = (name, scope = page) => scope.getByRole('button', { name, exact: true }).click()
  const dialog = name => page.getByRole('dialog', { name, exact: true })
  await page.goto('http://127.0.0.1:' + server.address().port + '/articles')
  await click('批量导入 ZIP')
  const preview = dialog('批量导入文章')
  await preview.locator('input[type=file]').setInputFiles(await archive())
  await preview.getByText('1 篇无法导入').waitFor()
  await preview.getByRole('listitem').filter({ hasText: '略过.md' }).locator('.el-checkbox').click()
  await preview.getByRole('textbox', { name: '标题 第二篇.markdown' }).fill('续篇')
  const first = preview.getByRole('listitem').filter({ hasText: '系列/第一篇-3.md' })
  await first.locator('summary').click()
  assert.equal(await first.locator('pre').innerText(), '开篇 ![截图](../图.png)')
  assert.equal(uploads, 0)
  assert.equal(imports.length, 0)
  await click('导入 2 篇草稿', preview)
  await preview.getByText('保存失败，请重试', { exact: true }).waitFor()
  assert.equal(uploads, 1)
  assert.deepEqual(imports[0].map(item => item.input.title).sort(), ['第一篇', '续篇'])
  assert.equal(imports[0].find(item => item.input.title === '第一篇').input.summary, '导出时的摘要')
  assert(imports[0].every(item => item.input.content.includes(assetURL)))
  const failed = imports[0].find(item => item.input.title === '续篇')
  assert(failed.requestID)
  assert.equal(new Set(imports[0].map(item => item.requestID)).size, 2)
  await click('重试失败项', preview)
  await preview.getByText('已存入草稿箱 2 篇').waitFor()
  assert.deepEqual(imports.slice(1), [[failed]])
  assert.equal(uploads, 1)
  await click('查看草稿箱', preview)
  await preview.waitFor({ state: 'hidden' })

  for (const title of ['第一篇', '续篇']) {
    const row = page.locator('.el-table__row').filter({ hasText: title }).first()
    await row.locator('.el-checkbox').first().click()
  }
  async function cancel(button, prompt) {
    await click(button)
    await dialog(prompt).getByText(/2 篇文章/).waitFor()
    await click('取消', dialog(prompt))
    await dialog(prompt).waitFor({ state: 'hidden' })
  }
  await cancel('批量删除', '批量移入回收站')
  assert.equal(actions.length, 0)
  await click('批量删除')
  await click('批量移入回收站', dialog('批量移入回收站'))
  const importedArticle = page.locator('.article-title').filter({ hasText: /^续篇$/ }).first()
  await importedArticle.waitFor({ state: 'detached' })
  assert.equal(actions[0].action, 'delete')
  assert.deepEqual(actions[0].items.map(item => item.id).sort(), [1, 2])
  await page.getByRole('tab', { name: '回收站' }).click()
  await importedArticle.waitFor()
  await cancel('清空回收站', '清空回收站')
  assert.equal(actions.length, 1)
  await click('清空回收站')
  const clear = dialog('清空回收站')
  await click('清空回收站', clear)
  await clear.getByText('请输入“清空”', { exact: true }).waitFor()
  assert.equal(actions.length, 1)
  await clear.getByRole('textbox').fill('清空')
  await click('清空回收站', clear)
  await importedArticle.waitFor({ state: 'detached' })
  assert.deepEqual(actions.map(entry => entry.action), ['delete', 'purge'])
  assert.deepEqual(actions[1].items.map(item => item.version), [2, 2])
  assert.equal(articles.size, 0)
  assert.deepEqual(errors, [])
  console.log('PASS ZIP preview, selection, shared upload, retry identity and confirmed trash actions')
} finally {
  await browser?.close()
  server.closeAllConnections()
  await new Promise(resolve => server.close(resolve))
}
