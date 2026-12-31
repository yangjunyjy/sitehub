// Take a snapshot before confirmation. Never page through a list while deleting from it.
export async function collectTrash(fetchPage) {
  const articles = new Map()
  let expected
  for (let page = 1; ; page++) {
    const { items, total } = await fetchPage({ page, pageSize: 50, trash: true })
    expected ??= total
    if (total !== expected || (!items.length && articles.size !== total)) throw changed()
    for (const { id, version, title, deleted_at } of items) {
      if (!deleted_at || !id || !version || articles.has(id)) throw changed()
      articles.set(id, { id, version, title })
    }
    if (articles.size >= total) break
  }
  if (articles.size !== expected) throw changed()
  return [...articles.values()]
}
function changed() {
  return new Error('回收站内容发生变化，请刷新后再清空')
}

export async function runArticleBatch(rows, submit) {
  const succeeded = []
  const failed = []
  for (let start = 0; start < rows.length; start += 50) {
    const group = rows.slice(start, start + 50)
    try {
      const results = await submit(group, start)
      const byID = new Map(results.map(result => [String(result.id), result.message]))
      for (const row of group) {
        const message = byID.get(String(row.id))
        if (message === '') succeeded.push(row)
        else failed.push({ row, message: message || '未收到操作结果，请刷新确认' })
      }
    } catch (error) {
      const message = error === 'cancel' || error === 'close' ? '操作已取消' : '请求中断，请刷新确认结果'
      for (const row of rows.slice(start)) failed.push({ row, message })
      break
    }
  }
  return { succeeded, failed }
}
