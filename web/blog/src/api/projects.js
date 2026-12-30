import request from "@/utils/request";
import { safeURL } from "@/utils/format";

function normalize(project) {
  const stages = (project.stages || []).map(stage => ({
    ...stage,
    articles: stage.articles || [],
  }));
  return {
    ...project,
    stages,
    tags: project.tags || [],
    articleCount: Number(project.articleCount ?? stages.reduce((sum, stage) => sum + stage.articles.length, 0)),
    stageCount: Number(project.stageCount ?? stages.length),
    progress: Math.max(0, Math.min(100, Number(project.progress) || 0)),
    cover: safeURL(project.cover),
    repoUrl: safeURL(project.repoUrl),
    demoUrl: safeURL(project.demoUrl),
  };
}

export async function projectList(params = {}, options = {}) {
  const response = await request.get("/blog/projects", { params, signal: options.signal });
  const { data } = response;
  if (!Array.isArray(data?.items) || !Number.isSafeInteger(data.total) || data.total < 0)
    throw new Error("专栏列表响应无效，请稍后重试");
  return { ...response, data: {
    ...data,
    categories: data.categories || [],
    tags: data.tags || [],
    items: data.items.map(normalize),
  } };
}

export async function projectDetail(slug, options = {}) {
  const response = await request.get("/blog/projects/detail", { params: { slug }, signal: options.signal });
  if (!response.data?.title || !response.data.slug)
    throw new Error("专栏响应无效，请稍后重试");
  return { ...response, data: normalize(response.data) };
}
