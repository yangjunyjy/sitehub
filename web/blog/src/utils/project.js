export const projectStatuses = ["规划中", "进行中", "已完成", "维护中"];

export function projectFilters(query) {
  const text = (value) => typeof value === "string" ? value.trim() : "";
  return {
    category: text(query.category),
    tag: text(query.tag),
    status: projectStatuses.includes(query.status) ? query.status : "",
    sort: ["latest", "oldest"].includes(query.sort) ? query.sort : "",
    keyword: text(query.q).slice(0, 200),
    page: /^[1-9]\d*$/.test(text(query.page)) ? Math.min(100000, Number(query.page)) : 1,
  };
}

export function projectChapters(project) {
  return project?.stages.flatMap(stage =>
    stage.articles.map(article => ({ ...article, stageTitle: stage.title, stageId: stage.id })),
  ) || [];
}

export function chapterLocation(slug, article) {
  return {
    name: "article",
    params: { id: String(article.id) },
    query: { project: slug },
  };
}

// Keep the previous keys so existing on-device reading history and bookmarks survive.
export function projectState(slug, key, fallback) {
  try {
    const value = JSON.parse(localStorage.getItem(`sitehub:project:${slug}:${key}`));
    if (Array.isArray(fallback)) return Array.isArray(value) ? value.map(String) : fallback;
    return value ?? fallback;
  } catch {
    return fallback;
  }
}

export function saveProjectState(slug, key, value) {
  try {
    localStorage.setItem(`sitehub:project:${slug}:${key}`, JSON.stringify(value));
    return true;
  } catch {
    return false;
  }
}
