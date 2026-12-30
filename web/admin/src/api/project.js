import request from '@/utils/request'
import { uint64 } from '../utils/native-api.mjs'

export const getProjectList = (params = {}, config = {}) =>
  request.get('/blog/admin/projects', { params, ...config })

export const getProjectDetail = (id, config = {}) =>
  request.get('/blog/admin/projects/detail', { params: { id: uint64(id) }, ...config })

export const saveProject = (payload) => request.post('/blog/admin/projects/save', payload, { silentError: true })

export const deleteProject = (id, version) =>
  request.post('/blog/admin/projects/delete', { id: uint64(id), version: uint64(version) }, { silentError: true })
