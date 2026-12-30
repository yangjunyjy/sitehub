import assert from 'node:assert/strict'
import test from 'node:test'
import { stringifyJSON } from '../src/utils/native-api.mjs'
import {
  coverAddress,
  createStage,
  moveItem,
  projectForm,
  projectPayload,
} from '../src/views/blog/projects/editor.js'

test('project editing preserves author, uint64 IDs, version and required flags after reordering', () => {
  const source = {
    id: '18446744073709551615',
    version: '9007199254740993',
    title: '  检索入门 ',
    slug: ' search ',
    author: { name: '作者' },
    status: '维护中',
    publicationStatus: 'published',
    featured: true,
    tags: [' Go ', 'Go', '搜索'],
    progress: '42',
    sortOrder: '15',
    demoUrl: 'https://example.com/demo',
    repoUrl: 'https://example.com/repo',
    stages: [
      {
        id: '9',
        title: '基础',
        articles: [
          { id: '9007199254740997', required: true, title: '设计', published: true },
          { id: '2', required: false, title: '未发表', published: false },
        ],
      },
      { id: '11', title: '总结', articles: [] },
    ],
  }
  const form = projectForm(source)
  moveItem(form.stages[0].articles, 1, 0)
  moveItem(form.stages, 0, 1)
  const body = projectPayload(form)

  assert.equal(body.id, 18446744073709551615n)
  assert.equal(body.version, 9007199254740993n)
  assert.equal(body.authorName, '作者')
  assert.equal(body.title, '检索入门')
  assert.equal(body.slug, 'search')
  assert.equal(body.progress, 42)
  assert.equal(body.sortOrder, 15)
  assert.equal(body.status, '维护中')
  assert.equal(body.publicationStatus, 'published')
  assert.equal(body.demoUrl, source.demoUrl)
  assert.equal(body.repoUrl, source.repoUrl)
  assert.deepEqual(body.tags, ['Go', '搜索'])
  assert.deepEqual(body.stages, [
    { id: 11n, title: '总结', description: '', sortOrder: 0, articles: [] },
    {
      id: 9n,
      title: '基础',
      description: '',
      sortOrder: 1,
      articles: [
        { articleId: 2n, required: false, sortOrder: 0 },
        { articleId: 9007199254740997n, required: true, sortOrder: 1 },
      ],
    },
  ])
  assert.match(stringifyJSON(body), /"articleId":9007199254740997/)
  assert.equal(source.stages[0].articles[0].id, '9007199254740997')
})

test('new drafts and stages omit persistent IDs and never send client keys', () => {
  const draft = projectForm()
  draft.tags = undefined
  draft.stages.push(createStage({ title: '起步' }))
  const body = projectPayload(draft)
  assert.equal(body.publicationStatus, 'draft')
  assert.equal(body.authorName, '')
  assert.ok(!('version' in body) && !('id' in body))
  assert.deepEqual(body.tags, [])
  assert.deepEqual(body.stages, [{ title: '起步', description: '', sortOrder: 0, articles: [] }])
})

test('unavailable links stay visible to the editor so the user can remove them', () => {
  const item = createStage({ articles: [{ id: '27', unavailable: true }] }).articles[0]
  assert.equal(item.unavailable, true)
  assert.equal(item.published, false)
})

test('cover previews accept local and HTTP(S) URLs without credentials', () => {
  assert.equal(coverAddress(' /uploads/cover.png '), '/uploads/cover.png')
  assert.equal(coverAddress('https://example.com/cover.png'), 'https://example.com/cover.png')
  for (const bad of ['//example.com', '/\\example.com', 'javascript:alert(1)', 'https://a:b@example.com']) {
    assert.equal(coverAddress(bad), '')
  }
})
