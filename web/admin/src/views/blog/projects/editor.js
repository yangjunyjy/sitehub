import { externalAddress } from '../../../utils/external-address.mjs'
import { uint64 } from '../../../utils/native-api.mjs'

export const projectStatuses = ['规划中', '进行中', '已完成', '维护中']
export const publicationStatuses = [
  { value: 'draft', label: '草稿', type: 'warning' },
  { value: 'published', label: '已发布', type: 'success' },
  { value: 'archived', label: '已归档', type: 'info' },
]
export const stageTemplate = ['项目缘起', '需求与设计', '核心实现', '测试与发布', '复盘与后续']

export function coverAddress(value) {
  const url = value?.trim() || ''
  if (/^\/(?!\/)/.test(url) && !/[\s\\]/.test(url)) return url
  return externalAddress(url)
}

// A UI key survives reordering. Only persisted stage IDs are sent to the server.
let stageKey = 0
export function createStage(stage = {}) {
  return {
    key: ++stageKey,
    id: stage.id,
    title: stage.title || '',
    description: stage.description || '',
    articles: (stage.articles || []).map((article) => ({
      id: String(article.id),
      title: article.title || '未命名文章',
      published: !!article.published,
      required: !!article.required,
      unavailable: !!article.unavailable,
    })),
  }
}

export function projectForm(data = {}) {
  return {
    id: data.id,
    version: data.version,
    title: data.title || '',
    slug: data.slug || '',
    cover: data.cover || '',
    summary: data.summary || '',
    description: data.description || '',
    category: data.category || '技术专题',
    status: data.status || '规划中',
    progress: Number(data.progress || 0),
    tags: [...(data.tags || [])],
    featured: !!data.featured,
    publicationStatus: data.publicationStatus || 'draft',
    authorName: data.author?.name || '',
    repoUrl: data.repoUrl || '',
    demoUrl: data.demoUrl || '',
    sortOrder: Number(data.sortOrder || 0),
    stages: (data.stages || []).map(createStage),
  }
}

export function projectPayload(form) {
  return {
    ...(form.id ? { id: uint64(form.id), version: uint64(form.version) } : {}),
    title: form.title.trim(),
    slug: form.slug.trim(),
    cover: form.cover.trim(),
    summary: form.summary.trim(),
    description: form.description.trim(),
    category: form.category.trim(),
    status: form.status,
    progress: form.progress,
    tags: [...new Set((form.tags || []).map((tag) => tag.trim()).filter(Boolean))],
    featured: form.featured,
    publicationStatus: form.publicationStatus,
    authorName: form.authorName.trim(),
    repoUrl: form.repoUrl.trim(),
    demoUrl: form.demoUrl.trim(),
    sortOrder: form.sortOrder ?? 0,
    stages: form.stages.map((stage, index) => ({
      ...(stage.id ? { id: uint64(stage.id) } : {}),
      title: stage.title.trim(),
      description: stage.description.trim(),
      sortOrder: index,
      articles: stage.articles.map((article, order) => ({
        articleId: uint64(article.id),
        required: article.required,
        sortOrder: order,
      })),
    })),
  }
}

export function moveItem(items, from, to) {
  if (from < 0 || to < 0 || from >= items.length || to >= items.length || from === to) return
  items.splice(to, 0, items.splice(from, 1)[0])
}
