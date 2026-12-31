import test from 'node:test'
import assert from 'node:assert/strict'
import { inspectArticleLinks } from '../src/utils/article-import-links.js'

const inspect = (text, ...files) =>
  inspectArticleLinks(text, '笔记/教程/文章.md', new Map(files.map((file) => [file, () => {}])))

test('resolves nested ZIP paths and rewrites each inline destination without altering the Markdown', () => {
  const image = '笔记/图片/示例 1.PNG'
  const pdf = '笔记/教程/guide(v2).pdf'
  const md = [
    '> ![封面](<../图片/示例 1.PNG> "图片说明")',
    '- [![图](../图片/%E7%A4%BA%E4%BE%8B%201.PNG?v=1)](./guide\\(v2\\).pdf#page=3)',
    '- [说明](guide(v2).pdf "PDF")',
  ].join('\r\n')
  const links = inspect(md, image, pdf)
  assert.deepEqual(links.paths, [image, pdf])
  assert.deepEqual(links.missing, [])
  assert.equal(links.rewrite(new Map()), md)
  const urls = new Map([
    [image, '/assets?id=1'],
    [pdf, '/assets?id=2'],
  ])
  assert.equal(
    links.rewrite(urls),
    [
      '> ![封面](</assets?id=1> "图片说明")',
      '- [![图](/assets?id=1)](/assets?id=2#page=3)',
      '- [说明](/assets?id=2 "PDF")',
    ].join('\r\n'),
  )
})

test('ignores code, absolute URLs and normal navigation even if they resemble ZIP assets', () => {
  const untouched = [
    '`![示例](x.png)`',
    '代码 <code>![示例](x.png)</code>',
    '',
    '~~~md',
    '![示例](x.png)',
    '~~~',
    '',
    '    ![示例](x.png)',
    '',
    '![站内](/v1/blog/assets?id=123) ![外链](https://site.com/p.png) ![cdn](//cdn.com/file.png)',
    '![内嵌](data:image/png;base64,xxx) [网页](about) [章节](../next.md) [目录](./docs/)',
    '[锚点](#foo.pdf) [协议](mailto:test.png) [盘符](C:/x.png) [绝对](%2Fx.png)',
  ].join('\n')
  const file = '笔记/教程/x.png'
  const links = inspect(untouched + '\n\n![示例](x.png)', file)
  assert.deepEqual(links.paths, [file])
  assert.deepEqual(links.missing, [])
  assert.equal(links.rewrite(new Map([[file, '/asset']])), untouched + '\n\n![示例](/asset)')
})

test('rewrites referenced definitions once and leaves unused definitions and missing files intact', () => {
  const md =
    '![图][图例] ![图例] [表](lost.csv) [表](lost.csv)\n\n[图例]: ../a.jpg "原图"\n[别的]: no.txt'
  const links = inspect(md, '笔记/a.jpg')
  assert.deepEqual(links.paths, ['笔记/a.jpg'])
  assert.deepEqual(links.missing, ['lost.csv'])
  assert.equal(links.rewrite(new Map([['笔记/a.jpg', '/a']])), md.replace('../a.jpg', '/a'))
})

test('reports missing images, never resolves paths above the archive and preserves links without uploads', () => {
  const md =
    '![越界](../../../a.png) ![越界](..%2F..%2F..%2Fa.png) ![未知](b.svg) [附件](../../a.png)'
  const links = inspect(md, 'a.png')
  assert.deepEqual(links.paths, ['a.png'])
  assert.deepEqual(links.missing, ['../../../a.png', '..%2F..%2F..%2Fa.png', 'b.svg'])
  assert.equal(links.rewrite(new Map([['a.png', '/ok']])), md.replace('(../../a.png)', '(/ok)'))
})
