import request from '@/utils/request';

const articleCount = (project) =>
  (project.stages || []).reduce((count, stage) => count + (stage.articles?.length || 0), 0);

const normalize = (project) => ({
  ...project,
  stages: project.stages || [],
  tags: project.tags || [],
  articleCount: project.articleCount ?? articleCount(project),
  stageCount: project.stageCount ?? (project.stages || []).length,
});

export const projectList = (params = {}, options = {}) =>
  request.get('/blog/projects', { params, signal: options.signal }).then((response) => ({
    ...response,
    data: {
      ...response.data,
      items: (response.data?.items || []).map(normalize),
    },
  }));

export const projectDetail = (slug, options = {}) =>
  request.get('/blog/projects/detail', {
    params: { slug },
    signal: options.signal,
  }).then((response) => ({ ...response, data: normalize(response.data) }));
