<script setup>
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import { projectDetail } from '@/api/projects';

const projectRouteName = 'project';
const props = defineProps({
  slug: { type: String, required: true },
  articleId: { type: String, required: true },
});

const project = ref(null);
let generation = 0;
let controller;

const chapters = computed(() =>
  (project.value?.stages || []).flatMap((stage) =>
    (stage.articles || []).map((article) => ({ ...article, stageTitle: stage.title })),
  ),
);
const currentIndex = computed(() =>
  chapters.value.findIndex((article) => String(article.id) === String(props.articleId)),
);
const current = computed(() => chapters.value[currentIndex.value] || null);
const previous = computed(() => (currentIndex.value > 0 ? chapters.value[currentIndex.value - 1] : null));
const next = computed(() =>
  currentIndex.value >= 0 && currentIndex.value < chapters.value.length - 1
    ? chapters.value[currentIndex.value + 1]
    : null,
);
const progress = computed(() => {
  if (!chapters.value.length || currentIndex.value < 0) return 0;
  return Math.round(((currentIndex.value + 1) / chapters.value.length) * 100);
});

function chapterLocation(article) {
  return {
    name: 'article',
    params: { id: String(article.id) },
    query: { project: props.slug, article: String(article.id) },
  };
}

async function load() {
  const id = ++generation;
  controller?.abort();
  controller = new AbortController();
  try {
    const result = await projectDetail(props.slug, { signal: controller.signal });
    if (id === generation) project.value = result.data;
  } catch {
    if (id === generation) project.value = null;
  }
}

function markRead() {
  try {
    const key = `sitehub:project:${props.slug}:read`;
    const saved = JSON.parse(localStorage.getItem(key) || '[]');
    const ids = Array.isArray(saved) ? saved.map(String) : [];
    if (!ids.includes(String(props.articleId))) {
      localStorage.setItem(key, JSON.stringify([...ids, String(props.articleId)]));
    }
  } catch {}
}

watch(
  () => [props.slug, props.articleId],
  () => {
    markRead();
    load();
  },
  { immediate: true },
);
onBeforeUnmount(() => {
  generation++;
  controller?.abort();
});
</script>

<template>
  <section v-if='project && current' class='project-article-context' aria-label='项目专栏阅读导航'>
    <div class='project-context-main'>
      <router-link class='project-context-back' :to='{ name: projectRouteName, params: { slug: props.slug } }'>
        <span aria-hidden='true'>←</span>
        {{ project.title }}
      </router-link>
      <span class='project-context-stage'>{{ current.stageTitle }}</span>
      <span class='project-context-position'>{{ currentIndex + 1 }} / {{ chapters.length }}</span>
    </div>
    <div class='project-context-progress' aria-hidden='true'>
      <span :style='{ width: `${progress}%` }'></span>
    </div>
    <nav class='project-context-pager' aria-label='专栏文章切换'>
      <router-link v-if='previous' :to='chapterLocation(previous)' class='project-context-link is-previous'>
        <small>上一篇</small>
        <strong>{{ previous.title }}</strong>
      </router-link>
      <span v-else class='project-context-link is-disabled'>
        <small>已经是第一篇</small>
        <strong>从项目开始阅读</strong>
      </span>
      <router-link v-if='next' :to='chapterLocation(next)' class='project-context-link is-next'>
        <small>下一篇</small>
        <strong>{{ next.title }}</strong>
      </router-link>
      <span v-else class='project-context-link is-disabled'>
        <small>已经读到最后</small>
        <strong>回到项目目录</strong>
      </span>
    </nav>
  </section>
</template>

<style scoped lang='scss'>
.project-article-context {
  width: min(100%, 710px);
  margin: 0 auto 28px;
  border-block: 1px solid var(--journal-rule);
  color: var(--journal-ink);
}
.project-context-main {
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 48px;
  font-size: 13px;
}
.project-context-back {
  color: var(--journal-accent);
  font-weight: 650;
}
.project-context-back span {
  margin-right: 5px;
}
.project-context-stage,
.project-context-position {
  color: var(--journal-muted);
}
.project-context-stage::before,
.project-context-position::before {
  content: '·';
  margin-right: 12px;
  color: var(--journal-rule);
}
.project-context-progress {
  height: 2px;
  background: var(--journal-wash);
}
.project-context-progress span {
  display: block;
  height: 100%;
  background: var(--journal-accent);
  transition: width 260ms ease;
}
.project-context-pager {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
  padding: 16px 0 18px;
}
.project-context-link {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 4px;
  color: var(--journal-ink);
  transition: color 180ms ease, transform 180ms ease;
}
.project-context-link:hover {
  color: var(--journal-accent);
  transform: translateY(-1px);
}
.project-context-link.is-next {
  align-items: flex-end;
  text-align: right;
}
.project-context-link.is-disabled {
  color: var(--journal-muted);
}
.project-context-link small {
  font-size: 12px;
  color: var(--journal-muted);
}
.project-context-link strong {
  overflow: hidden;
  font-size: 14px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}
@media (max-width: 640px) {
  .project-article-context {
    margin-bottom: 22px;
  }
  .project-context-main {
    flex-wrap: wrap;
    gap: 6px 10px;
    padding: 10px 0;
  }
  .project-context-pager {
    gap: 10px;
  }
  .project-context-link strong {
    font-size: 13px;
  }
}
</style>
