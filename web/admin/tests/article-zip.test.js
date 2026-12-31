import test from 'node:test'
import assert from 'node:assert/strict'
import JSZip from 'jszip'
import { readArticleZip } from '../src/utils/article-zip.js'

async function archive(files, change, compression = 'DEFLATE') {
  const zip = new JSZip()
  for (const [name, contents] of Object.entries(files)) zip.file(name, contents, { createFolders: false })
  const bytes = await zip.generateAsync({ type: 'nodebuffer', compression, comment: '文章' })
  change?.(bytes, bytes.indexOf(Buffer.from('PK\x01\x02')))
  return new File([bytes], '文章.ZIP')
}

test('reads nested Markdown, keeps names and lazily checks attachments', async () => {
  const file = await archive({
    '文档/原理.MD': '\uFEFF# 原理\n\n正文',
    './文档/进阶.markdown': '继续阅读',
    '文档\\配图.JPG': Uint8Array.of(1, 2, 3),
    '附件.pdf': '%PDF-1',
    '空文件.txt': '',
    '.git/readme.md': 'hidden',
    '__MACOSX/doc.md': 'metadata',
    'Thumbs.db': 'metadata',
    'readme.html': 'unsupported',
  })
  const { documents, assets, ignored } = await readArticleZip(file)
  assert.deepEqual(documents, [
    { path: '文档/原理.MD', text: '# 原理\n\n正文' },
    { path: '文档/进阶.markdown', text: '继续阅读' },
  ])
  assert.equal(ignored, 4)
  assert.equal(assets.size, 3)
  assert.deepEqual(await assets.get('文档/配图.JPG')(), Uint8Array.of(1, 2, 3))
  await assert.rejects(assets.get('空文件.txt')(), /为空/)
})

test('reports invalid documents individually without losing other articles', async () => {
  const file = await archive({
    'empty.md': '\n ',
    'wrong.md': Uint8Array.of(255, 255),
    'null.md': 'abc\0',
    'huge.md': 'x'.repeat(2_000_001),
    'long.md': 'x'.repeat(500_001),
    'ok.md': '🌻'.repeat(500_000),
  })
  const { documents } = await readArticleZip(file)
  assert.match(documents[0].error, /为空/)
  assert.match(documents[1].error, /UTF-8/)
  assert.match(documents[2].error, /文本/)
  assert.match(documents[3].error, /2 MB/)
  assert.match(documents[4].error, /50 万/)
  assert.equal(documents[5].text, '🌻'.repeat(500_000))
})

test('supports legacy Windows filenames while requiring UTF-8 content', async () => {
  const file = await archive({ 'abcd.md': '正文' }, (bytes, pos) => {
    const gbk = Buffer.from('d6d0cec4', 'hex')
    gbk.copy(bytes, 30)
    gbk.copy(bytes, pos + 46)
  })
  const { documents } = await readArticleZip(file)
  assert.deepEqual(documents, [{ path: '中文.md', text: '正文' }])
})

test('rejects invalid, unsupported, empty, excessive or oversized archives', async () => {
  await assert.rejects(readArticleZip(new File(['note'], 'note.rar')), /ZIP/)
  await assert.rejects(readArticleZip(new File(['invalid'], 'x.zip')), /损坏/)
  await assert.rejects(readArticleZip({ name: 'x.zip', size: 50 * 1024 ** 2 + 1 }), /50 MiB/)
  await assert.rejects(readArticleZip(await archive({ 'a.png': 'png' })), /Markdown/)
  const encrypted = await archive({ 'x.md': 'x' }, (buf, pos) => buf.writeUInt16LE(1, pos + 8))
  await assert.rejects(readArticleZip(encrypted), /未加密/)
  const many = (n) => Object.fromEntries(Array.from({ length: n }, (_, i) => [i + '.md', 'x']))
  await assert.rejects(readArticleZip(await archive(many(101))), /100 篇/)
  await assert.rejects(readArticleZip(await archive(many(1001))), /1000 个/)
  const large = await archive({ 'a.md': 'a', 'b.bin': 'b' }, (buf, pos) => {
    buf.writeUInt32LE(100 * 1024 ** 2, pos + 24)
  })
  await assert.rejects(readArticleZip(large), /100 MiB/)
})

test('rejects paths outside the archive or colliding after normalization', async () => {
  for (const path of ['../p.md', '/p.md', 'a\\..\\p.md', 'D:\\p.md'])
    await assert.rejects(readArticleZip(await archive({ [path]: 'text' })), /路径/)
  for (const path of ['./a.md', 'a//b.md']) {
    const canonical = path.replace('./', '').replace('//', '/')
    await assert.rejects(readArticleZip(await archive({ [path]: 'a', [canonical]: 'b' })), /重复路径/)
  }
})

test('checks CRC and actual size of each stream, including lazy attachments', async () => {
  const corrupt = (buf, pos) => buf.writeUInt32LE(0, pos + 16)
  const wrongSize = (buf, pos) => buf.writeUInt32LE(1, pos + 24)
  for (const change of [corrupt, wrongSize]) {
    const file = await archive({ 'x.md': 'text'.repeat(20000), 'y.md': 'y' }, change)
    const { documents } = await readArticleZip(file)
    assert.match(documents[0].error, /校验/)
    assert.equal(documents[1].text, 'y')
  }
  const file = await archive({ 'bad.txt': 'text', 'ok.md': 'ok' }, corrupt, 'STORE')
  const { assets } = await readArticleZip(file)
  await assert.rejects(assets.get('bad.txt')(), /校验/)
})
