const MiB = 1024 * 1024
const image = /\.(png|jpe?g|gif|webp)$/i
const attachment = /\.(pdf|txt|zip|csv|json|ya?ml)$/i
const invalidZip = () => new Error('ZIP 文件损坏或格式不支持，请使用未加密的普通 ZIP 压缩包')
const damagedFile = () => new Error('文件解压或校验失败，请重新打包')

// ZIP CRC-32. JSZip's built-in checkCRC32 inflates *every* entry during load,
// including large unreferenced attachments.
const crcTable = Uint32Array.from({ length: 256 }, (_, code) => {
  for (let bit = 0; bit < 8; bit++) code = (code >>> 1) ^ (code & 1 ? 0xedb88320 : 0)
  return code
})
function checksum(bytes) {
  let crc = -1
  for (const byte of bytes) crc = (crc >>> 8) ^ crcTable[(crc ^ byte) & 255]
  return ~crc
}

// JSZip indexes all entries and merges identical names. Bound the directory
// before loading, including entries that will not be extracted.
function checkDirectory(buffer) {
  const view = new DataView(buffer)
  const u16 = (offset) => view.getUint16(offset, true)
  const u32 = (offset) => view.getUint32(offset, true)
  // The end-of-central-directory record is 22 bytes plus an optional comment.
  let end = buffer.byteLength - 22
  const start = Math.max(0, end - 65535)
  while (end >= start && u32(end) !== 0x06054b50) end--
  if (end < start || end + 22 + u16(end + 20) !== buffer.byteLength) throw invalidZip()
  const count = u16(end + 10)
  let offset = u32(end + 16)
  if (u32(end + 4) || u16(end + 8) !== count || offset + u32(end + 12) !== end)
    throw invalidZip()
  if (count > 1000) throw new Error('ZIP 最多包含 1000 个文件和目录')
  let total = 0
  for (let i = 0; i < count; i++) {
    if (offset + 46 > end || u32(offset) !== 0x02014b50) throw invalidZip()
    total += u32(offset + 24)
    if (total > 100 * MiB) throw new Error('ZIP 解压后总大小不能超过 100 MiB')
    offset += 46 + u16(offset + 28) + u16(offset + 30) + u16(offset + 32)
  }
  if (offset !== end) throw invalidZip()
  return count
}

function decodeFileName(bytes) {
  // Windows ZIP tools may encode unflagged filenames in GBK.
  try {
    return new TextDecoder('utf-8', { fatal: true }).decode(bytes)
  } catch {
    return new TextDecoder('gb18030').decode(bytes)
  }
}

function filePath(entry) {
  // JSZip normalizes ../ away. Validate the original name before resolving references.
  const raw = (entry.unsafeOriginalName ?? entry.name).replaceAll('\\', '/').normalize('NFC')
  const parts = raw.split('/').filter((name) => name && name !== '.')
  if (/^\/|[\x00-\x1f\ufffd]/.test(raw) || /^[a-z]:/i.test(parts[0]) || parts.includes('..'))
    throw new Error('ZIP 内含不安全的路径或无法识别的文件名')
  if (parts.some((name) => name.startsWith('.') || name === '__MACOSX')) return ''
  if (/^(thumbs\.db|desktop\.ini)$/i.test(parts.at(-1))) return ''
  if ((entry.unixPermissions & 0xf000) === 0xa000) return ''
  return parts.join('/')
}

// Stop as soon as a stream exceeds its declared size, even for a forged header.
async function extract(entry, maxBytes, message) {
  const { uncompressedSize: size, crc32 } = entry._data
  if (!size) throw new Error('文件内容为空')
  if (size > maxBytes) throw new Error(message)
  return new Promise((resolve, reject) => {
    const result = new Uint8Array(size)
    let offset = 0
    const stream = entry.internalStream('uint8array')
    stream.on('data', (chunk) => {
      offset += chunk.length
      if (offset > size) {
        stream.pause()
        reject(damagedFile())
        return
      }
      result.set(chunk, offset - chunk.length)
    })
    stream.on('error', () => reject(damagedFile()))
    stream.on('end', () => {
      if (offset !== size || checksum(result) !== crc32) reject(damagedFile())
      else resolve(result)
    })
    stream.resume()
  })
}

async function readMarkdown(entry) {
  const bytes = await extract(entry, 2_000_000, '单篇 Markdown 文件不能超过 2 MB')
  let text
  try {
    text = new TextDecoder('utf-8', { fatal: true }).decode(bytes)
  } catch {
    throw new Error('请将 Markdown 文件保存为 UTF-8 编码')
  }
  if (!text.trim()) throw new Error('文件内容为空')
  if (text.includes('\0')) throw new Error('文件含有无效的文本字符')
  let length = 0
  for (const char of text) {
    if (++length > 500_000) throw new Error('单篇文章不能超过 50 万字')
  }
  return text
}

export async function readArticleZip(file) {
  if (!/\.zip$/i.test(file?.name)) throw new Error('请选择 ZIP 压缩包')
  if (!file.size || file.size > 50 * MiB) throw new Error('ZIP 不能为空且大小不能超过 50 MiB')
  const buffer = await file.arrayBuffer()
  const count = checkDirectory(buffer)
  const { default: JSZip } = await import('jszip')
  let zip
  try {
    zip = await JSZip.loadAsync(buffer, { decodeFileName })
  } catch {
    throw invalidZip()
  }
  const entries = Object.values(zip.files)
  if (entries.length !== count) throw new Error('ZIP 内包含重复路径，请检查后重新打包')
  const articles = new Map()
  const assets = new Map()
  let ignored = 0
  for (const entry of entries) {
    if (entry.dir) continue
    const path = filePath(entry)
    if (articles.has(path) || assets.has(path)) throw new Error('ZIP 内包含重复路径，请检查后重新打包')
    if (/\.(md|markdown)$/i.test(path)) {
      articles.set(path, entry)
      if (articles.size > 100) throw new Error('每次最多导入 100 篇文章，请分批压缩')
    } else if (image.test(path)) {
      assets.set(path, () => extract(entry, 10 * MiB, '单张图片不能超过 10 MiB'))
    } else if (attachment.test(path)) {
      assets.set(path, () => extract(entry, 50 * MiB, '单个附件不能超过 50 MiB'))
    } else ignored++
  }
  if (!articles.size) throw new Error('ZIP 中没有可导入的 Markdown 文件（.md 或 .markdown）')
  const documents = []
  for (const [path, entry] of articles) {
    try {
      documents.push({ path, text: await readMarkdown(entry) })
    } catch (error) {
      documents.push({ path, error: error.message })
    }
  }
  return { documents, assets, ignored }
}
