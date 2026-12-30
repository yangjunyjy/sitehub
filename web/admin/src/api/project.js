import request from '@/utils/request'
import { uint64 } from '../utils/native-api.mjs'

export const getProjectList = (params = {}, config = {}) =>
  request.get('/blog/admin/projects', { params, ...config })

export const getProjectDetail = (id, config = {}) =>
  request.get('/blog/admin/projects/detail', { params: { id: uint64(id) }, ...config })

const normalizeStage = stage => ({
  title: String(stage.title || '').trim(),
  description: String(stage.description || '').trim(),
  sortOrder: Number(stage.sortOrder || 0),
  articles: (stage.articleIds || []).map((articleId, index) => ({
    articleId: uint64(articleId),
    sortOrder: index,
    required: false,
  })),
})

export const saveProject = form => request.post('/blog/admin/projects/save', {
  id: form.id ? uint64(form.id) : undefined,
  title: form.title.trim(),
  slug: form.slug.trim(),
  cover: form.cover.trim(),
  summary: form.summary.trim(),
  description: form.description.trim(),
  category: form.category.trim(),
  status: form.status,
  progress: Number(form.progress || 0),
  tags: form.tags,
  featured: Boolean(form.featured),
  publicationStatus: form.publicationStatus,
  authorName: form.authorName.trim(),
  stages: form.stages.map(normalizeStage),
})

export const deleteProject = id => request.post('/blog/admin/projects/delete', { id: uint64(id) })
