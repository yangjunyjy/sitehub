import assert from 'node:assert/strict'
import { once } from 'node:events'
import { fileURLToPath } from 'node:url'
import { chromium } from 'playwright'
import { createFrontendServer } from '../server/server.mjs'
const server = createFrontendServer({ dist: fileURLToPath(new URL('../dist/', import.meta.url)) })
server.listen(0, '127.0.0.1')
await once(server, 'listening')
const origin = 'http://127.0.0.1:' + server.address().port
let browser
const errors = []
const project = {
  id: '99',
  version: '8',
  title: '从零搭建一台轻量搜索引擎',
  category: '技术专题',
  status: '进行中',
  tags: ['Go', '倒排索引', '搜索'],
  author: { name: '测试作者' },
  slug: 'build-search-engine',
  progress: '47',
  summary: '学习构建索引、排序和查询，让全文检索从原型走向生产。',
  description: '从中文分词到多字段相关性，记录构建过程中的设计思考和调试经验。',
  featured: true,
  demoUrl: 'https://example.com/demo',
  repoUrl: 'https://example.com/repo',
  publicationStatus: 'published',
  sortOrder: '5',
  articleCount: '3',
  stageCount: '2',
  updatedAt: '2026-12-30T12:00:00Z',
  stages: [
    {
      id: '123',
      title: '问题定义与技术选型',
      description: '理解全文检索需求，设计整体架构。',
      articles: [
        { id: '88', title: '从关键词到倒排索引', published: true, required: true },
        { id: '89', title: '如何降低建索引开销', published: false, required: false },
      ],
    },
    {
      id: '124',
      title: '初版检索引擎',
      description: '先跑通基本功能。',
      articles: [{ id: '90', title: '多字段检索', published: true, required: false }],
    },
  ],
}
try {
  browser = await chromium.launch({ channel: process.env.PLAYWRIGHT_CHANNEL || undefined })
  const page = await browser.newPage({ viewport: { width: 1440, height: 960 } })
  page.setDefaultTimeout(10000)
  page.on('pageerror', (error) => errors.push(error.message))
  await page.addInitScript(() => sessionStorage.setItem('token', 'test-session'))
  const menus = [
    {
      id: '1',
      menu_name: '项目专栏',
      path: '/projects',
      component: 'blog/projects/index',
      menu_type: 2,
      status: 1,
      is_visible: true,
    },
  ]
  menus.push(
    {
      ...menus[0],
      id: '2',
      menu_name: '新建项目专栏',
      component: 'blog/projects/create/index',
      is_visible: false,
      path: '/dashboard/blog/projects/create',
      permission: 'blog:project:create',
    },
    {
      ...menus[0],
      id: '3',
      menu_name: '编辑项目专栏',
      component: 'blog/projects/editor/index',
      is_visible: false,
      path: '/dashboard/blog/projects/editor/:id',
      permission: 'blog:project:list',
    },
  )
  const saves = []
  const deletes = []
  let conflict = false
  let roleIds = ['1']
  let permissions = ['*']
  let uploadDone
  const waitUpload = new Promise((resolve) => {
    uploadDone = resolve
  })
  const lists = []
  const articleLists = []
  await page.route('**/uploads/images/test.png', (route) => route.fulfill({ status: 404 }))
  await page.route('**/v1/**', async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const path = url.pathname
    let data = { items: [], total: 0 }
    if (path.endsWith('/auth/me')) data = { id: '1', roleIds }
    if (path.endsWith('/auth/menus')) data = { items: menus }
    if (path.endsWith('/auth/permissions')) data = { items: permissions }
    if (path.endsWith('/auth/totp')) data = { enabled: false }
    if (path.endsWith('/file/upload')) {
      const payload = request.postDataBuffer().toString()
      assert.match(payload, /name="file"; filename="test.png"/)
      assert.match(payload, /name="kind"\r\n\r\nimage/)
      await waitUpload
      data = { url: '/uploads/images/test.png' }
    }
    if (path.endsWith('/projects/detail')) data = project
    if (path.endsWith('/projects')) {
      data = { items: [project], total: '1' }
      lists.push(Object.fromEntries(url.searchParams))
    }
    if (path.endsWith('/projects/save')) {
      if (conflict) return route.fulfill({ status: 409, json: { code: 409, message: '专栏已变更' } })
      const body = request.postDataJSON()
      saves.push(body)
      data = { ...project, id: String(body.id || '210'), publicationStatus: body.publicationStatus, version: '9' }
    }
    if (path.endsWith('/projects/delete')) deletes.push(request.postDataJSON())
    if (path.endsWith('/articles')) {
      const p = Object.fromEntries(url.searchParams)
      articleLists.push(p)
      const articles = Array.from({ length: 18 }, (_, i) => ({
        id: String(i === 0 ? 88 : i),
        title: '文章库第 ' + i + ' 篇',
        status: i % 2 ? '0' : '1',
        has_unpublished_changes: i === 8,
        published_title: i === 8 ? '已发布快照' : '',
      }))
      data = { items: articles.slice((p.page - 1) * 8, p.page * 8), total: '18' }
    }
    await route.fulfill({ json: { code: 0, data } })
  })
  await page.goto(origin + '/projects')
  const clickText = (text) => page.getByText(text, { exact: true }).first().click()
  const button = (name) => page.getByRole('button', { name, exact: true })
  const click = (name) => button(name).click()
  await page.getByText(project.title).waitFor()
  await clickText('草稿')
  await clickText(project.title)
  await page.waitForURL('**/dashboard/blog/projects/editor/99')
  await page.reload()
  await page.locator('.directory .stage').first().waitFor()
  await page.locator('.result').first().waitFor()
  await click('专栏设置')
  await click('阶段目录')
  assert.equal(await page.locator('.result input').first().isDisabled(), true)
  await clickText('文章库第 1 篇')
  await page.locator('.pages .btn-next').click()
  await clickText('文章库第 8 篇')
  await page.locator('.result').getByText('公开标题 · 已发布快照').waitFor()
  await page.getByRole('button', { name: /添加 2 篇/ }).click()
  await page.locator('.stage').last().getByRole('button', { name: '上移阶段' }).click()
  await click('读者预览')
  await page.locator('article').getByText('已发布快照').waitFor()
  assert.equal(await page.locator('article').getByText('文章库第 1 篇').count(), 0)
  await page.setViewportSize({ width: 360, height: 800 })
  await click('阶段目录')
  await page.locator('.add-article').first().click()
  await click('专栏设置')
  assert.equal(await page.locator('.workspace').evaluate((node) => node.scrollWidth <= node.clientWidth), true)
  await click('返回专栏列表')
  await page.locator('.el-message-box').getByRole('button', { name: '继续编辑' }).click()
  await click('更新专栏')
  await page.getByText('专栏已发布', { exact: true }).waitFor()
  await click('返回专栏列表')
  await page.waitForURL('**/projects')
  assert.equal(saves[0].version, 8)
  assert.equal(saves[0].authorName, project.author.name)
  assert.equal(saves[0].stages[0].id, 124)
  assert.equal(saves[0].stages[1].articles[0].required, true)
  assert.deepEqual(
    saves[0].stages[1].articles.map((a) => a.articleId),
    [88, 89, 1, 8],
  )
  assert.equal(lists[1].publicationStatus, 'draft')
  assert.equal(articleLists.at(-1).page, '2')
  await page.setViewportSize({ width: 768, height: 900 })
  await clickText('草稿')
  await click('新建专栏')
  await page.waitForURL('**/dashboard/blog/projects/create')
  await click('保存草稿')
  await page.getByText('请输入专栏标题', { exact: true }).waitFor()
  await page.getByPlaceholder('输入专栏名称').fill('测试专栏')
  assert.equal(await page.getByPlaceholder('留空不显示署名').inputValue(), '')
  await page.getByPlaceholder('my-project').fill('hello-go')
  const uploading = page.waitForRequest((request) => request.url().endsWith('/file/upload'))
  await page
    .locator('.cover input[type=file]')
    .setInputFiles({ name: 'test.png', mimeType: 'image/png', buffer: Buffer.from('fixture') })
  await uploading
  assert.equal(await button('保存草稿').isDisabled(), true)
  uploadDone()
  await page.getByText('封面已上传，保存专栏后生效').waitFor()
  assert.equal(await page.getByPlaceholder('站内路径或 HTTP(S) 地址').inputValue(), '/uploads/images/test.png')
  await page.getByPlaceholder('https://').first().fill('javascript:foo()')
  await click('保存草稿')
  await page.getByText('请填写有效的 HTTP 或 HTTPS 地址').waitFor()
  await page.getByPlaceholder('https://').first().fill('https://example.com/demo')
  await click('阶段目录')
  await clickText('使用五阶段模板')
  await click('新增阶段')
  await click('保存草稿')
  await page.getByText('第 6 阶段缺少标题', { exact: false }).waitFor()
  await page.getByLabel('阶段标题').last().fill('阶段测试')
  await click('发布专栏')
  await page.getByText('当前目录没有已发布文章。', { exact: false }).waitFor()
  await page.locator('.el-message-box').getByRole('button', { name: '发布专栏' }).click()
  await page.waitForURL('**/dashboard/blog/projects/editor/210')
  assert.equal(saves[1].cover, '/uploads/images/test.png')
  assert.equal(saves[1].id, undefined)
  assert.equal(saves[1].authorName, '')
  assert.equal(saves[1].version, undefined)
  assert.equal(saves[1].publicationStatus, 'published')
  assert.equal(saves[1].stages.length, 6)
  await click('返回专栏列表')
  await clickText(project.title)
  assert.equal(lists.at(-1).publicationStatus, 'draft')
  await page.locator('.chapter-actions .el-dropdown .el-button').first().click()
  await page.getByRole('menuitem', { name: '第 2 阶段 · 初版检索引擎', exact: true }).click()
  await page.locator('.stage').first().getByRole('button', { name: '删除阶段' }).click()
  await page.locator('.el-message-box').getByRole('button', { name: '删除阶段' }).click()
  await click('更多专栏操作')
  await page.getByRole('menuitem', { name: '归档专栏' }).click()
  conflict = true
  await page.locator('.el-message-box').getByRole('button', { name: '归档专栏' }).click()
  await page.getByText('专栏已变更', { exact: true }).waitFor()
  assert.equal(saves.length, 2)
  conflict = false
  await click('更多专栏操作')
  await page.getByRole('menuitem', { name: '归档专栏' }).click()
  await page.locator('.el-message-box').getByRole('button', { name: '归档专栏' }).click()
  await page.getByText('专栏已归档', { exact: true }).waitFor()
  assert.equal(saves[2].publicationStatus, 'archived')
  assert.equal(saves[2].stages.length, 1)
  assert.deepEqual(
    saves[2].stages[0].articles.map((article) => article.articleId),
    [90, 88],
  )
  await click('返回专栏列表')
  await page.getByRole('button', { name: '删除', exact: true }).first().click()
  await page.locator('.el-message-box').getByRole('button', { name: '确认删除' }).click()
  await page.getByText('专栏已删除').waitFor()
  assert.deepEqual(deletes, [{ id: 99, version: 8 }])
  roleIds = ['4']
  permissions = ['blog:project:list', 'blog:project:update']
  await page.reload()
  await clickText(project.title)
  await click('专栏设置')
  assert.equal(await button('上传封面').count(), 0)
  await click('阶段目录')
  assert.equal(await page.locator('.add-article').first().isDisabled(), true)
  permissions.push('website:storage:edit')
  await page.reload()
  await click('专栏设置')
  await button('上传封面').waitFor()
  permissions = ['blog:project:list']
  await page.reload()
  await click('专栏设置')
  assert.equal(await page.getByPlaceholder('输入专栏名称').isDisabled(), true)
  assert.equal(await button('更新专栏').count(), 0)
  menus.splice(1)
  permissions.push('blog:project:create')
  await page.goto(origin + '/projects')
  await page.getByText('缺少专栏编辑页面访问权限', { exact: false }).waitFor()
  assert.equal(await button('新建专栏').isDisabled(), true)
  assert.equal(await button(project.title).isDisabled(), true)
  assert.deepEqual(errors, [])
  console.log(
    'PASS independent routes, draft protection, upload, create, edit, publish, archive, conflict, delete and readonly',
  )
} finally {
  await browser?.close()
  server.close()
}
