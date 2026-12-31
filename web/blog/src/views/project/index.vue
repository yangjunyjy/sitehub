<script setup>
import { computed, onBeforeUnmount, ref, watch } from "vue";
import { useRoute } from "vue-router";
import BlogIcon from "@/components/BlogIcon.vue";
import ContentState from "@/components/ContentState.vue";
import { projectDetail, projectList } from "@/api/projects";
import { usePageMeta } from "@/composables/usePageMeta";
import { displayDate } from "@/utils/format";
import { chapterLocation, projectChapters, projectState, saveProjectState } from "@/utils/project";
import reflection from "@/assets/projects/reflection.webp";
import "../projects/journal.scss";

const route = useRoute();
const project = ref(null);
const loading = ref(true);
const missing = ref(false);
const error = ref("");
const related = ref([]);
const brokenCover = ref(false);
const saved = ref(false);
const notice = ref("");
const open = ref(new Set());
const read = ref(new Set());
const chapters = computed(() => projectChapters(project.value));
const unread = computed(() => chapters.value.filter(chapter => !read.value.has(String(chapter.id))));
const readCount = computed(() => chapters.value.length - unread.value.length);
const minutes = computed(() => chapters.value.reduce((sum, chapter) => sum + Number(chapter.readingTime || 0), 0));
const resume = computed(() => unread.value[0] || chapters.value[0]);
const recent = computed(() => chapters.value.filter(chapter => Date.parse(chapter.publishedAt) > 0)
  .sort((a, b) => Date.parse(b.publishedAt) - Date.parse(a.publishedAt)).slice(0, 3));
const expanded = computed(() => project.value.stages.every(stage => open.value.has(String(stage.id))));
const chapterTo = article => chapterLocation(project.value.slug, article);

usePageMeta(() => project.value && {
  title: project.value.title + " · 项目专栏",
  summary: project.value.summary || project.value.description,
  image: new URL((!brokenCover.value && project.value.cover) || reflection, window.location.origin).href,
});

function toggleStage(id) {
  const key = String(id);
  if (open.value.has(key)) open.value.delete(key);
  else open.value.add(key);
  saveProjectState(project.value.slug, "stages", [...open.value]);
}
function toggleAll() {
  open.value = new Set(expanded.value ? [] : project.value.stages.map(stage => String(stage.id)));
  saveProjectState(project.value.slug, "stages", [...open.value]);
}
function toggleSaved() {
  const success = saveProjectState(project.value.slug, "subscribed", saved.value ? 0 : 1);
  if (success) saved.value = !saved.value;
  notice.value = success ? "" : "浏览器未允许本机存储，无法保存收藏。";
}
function restore(project) {
  const { slug, stages } = project;
  saved.value = projectState(slug, "subscribed", 0) === 1;
  read.value = new Set(projectState(slug, "read", []));
  const preferred = chapters.value.find(article => String(article.id) === route.query.article);
  const stage = preferred?.stageId || resume.value?.stageId || stages[0]?.id;
  open.value = new Set(projectState(slug, "stages", stage ? [String(stage)] : []));
  if (preferred) open.value.add(String(preferred.stageId));
}

let controller;
async function load() {
  controller?.abort();
  controller = new AbortController();
  const { signal } = controller;
  loading.value = true;
  missing.value = brokenCover.value = false;
  error.value = notice.value = "";
  related.value = [];
  project.value = null;
  try {
    const { data } = await projectDetail(route.params.slug, { signal });
    if (signal.aborted) return;
    project.value = data;
    restore(data);
  } catch (failure) {
    if (signal.aborted) return;
    missing.value = failure.status === 404;
    error.value = failure.message || "专栏加载失败，请稍后重试";
    return;
  } finally {
    if (!signal.aborted) loading.value = false;
  }
  // Recommendations are optional and independent of the directory.
  const { category, slug } = project.value;
  if (category) {
    try {
      const { data } = await projectList({ category, page: 1, pageSize: 4 }, { signal });
      if (!signal.aborted) related.value = data.items.filter(item => item.slug !== slug).slice(0, 3);
    } catch { /* Keep the current project readable if this secondary request fails. */ }
  }
}
watch(() => route.params.slug, load, { immediate: true });
onBeforeUnmount(() => controller?.abort());
</script>

<template>
  <section class="project-journal project">
    <header class="project-hero">
      <img class="landscape" :src="reflection" alt="" fetchpriority="high" />
      <div class="project-shell">
        <nav class="crumb" aria-label="专栏位置">
          <RouterLink :to="{ name: 'projects' }">← 项目专栏</RouterLink>
          <template v-if="project">
            <span>/</span>
            <RouterLink :to="{ name: 'projects', query: { category: project.category } }">{{ project.category }}</RouterLink>
          </template>
        </nav>
        <div v-if="project" class="intro">
          <div class="intro-copy">
            <h1>{{ project.title }}</h1>
            <p v-if="project.summary">{{ project.summary }}</p>
            <div class="byline">
              <span v-if="project.author?.name">{{ project.author.name }}</span>
              <span v-if="project.updatedAt">更新于 {{ displayDate(project.updatedAt) }}</span>
              <span>{{ project.stages.length }} 个阶段 · {{ chapters.length }} 篇</span>
            </div>
            <div class="actions">
              <RouterLink v-if="resume" class="primary" :to="chapterTo(resume)">
                {{ !readCount ? '开始阅读' : unread.length ? '继续阅读' : '从头再读' }}
                <BlogIcon name="arrow" :size="17" />
              </RouterLink>
              <button :aria-pressed="saved" @click="toggleSaved">
                <BlogIcon name="bookmark" :size="16" />{{ saved ? '已在本机收藏' : '收藏到本机' }}
              </button>
              <span v-if="notice" role="status">{{ notice }}</span>
            </div>
          </div>
          <img v-if="project.cover && !brokenCover" class="cover" :src="project.cover" alt="" @error="brokenCover = true" />
        </div>
      </div>
    </header>
    <div class="project-shell">
      <ContentState v-if="missing" title="找不到这个专栏" description="链接有误，或专栏已经下线。" />
      <ContentState v-else-if="loading || error" :loading="loading" :error="error" @retry="load" />
      <div v-else-if="project" class="layout">
        <div class="directory journal-panel">
          <div class="heading">
            <h2>专栏目录</h2>
            <button v-if="project.stages.length > 1" @click="toggleAll">{{ expanded ? '全部收起' : '全部展开' }}</button>
          </div>
          <div v-if="chapters.length" class="reading">
            <span>本机已读 {{ readCount }} / {{ chapters.length }} 篇</span>
            <progress :value="readCount" :max="chapters.length" aria-label="阅读进度" />
            <span v-if="minutes">全栏约 {{ minutes }} 分钟</span>
          </div>
          <section v-for="(stage, index) in project.stages" :key="stage.id" class="stage">
            <button class="toggle" :aria-expanded="open.has(String(stage.id))" @click="toggleStage(stage.id)">
              <span class="number">{{ String(index + 1).padStart(2, '0') }}</span>
              <span><strong>{{ stage.title }}</strong><small v-if="stage.description">{{ stage.description }}</small></span>
              <small>{{ stage.articles.length }} 篇</small>
              <BlogIcon name="chevron" :size="17" />
            </button>
            <div v-if="open.has(String(stage.id))" class="chapters">
              <RouterLink v-for="article in stage.articles" :key="article.id" class="chapter"
                :class="{ current: route.query.article === String(article.id) }" :to="chapterTo(article)">
                <span>{{ article.title }} <small v-if="article.required" class="required">必读</small></span>
                <small v-if="read.has(String(article.id))" class="read">✓ 已读</small>
                <small v-else-if="article.readingTime">{{ article.readingTime }} 分钟</small>
                <BlogIcon name="chevron" :size="14" />
              </RouterLink>
              <p v-if="!stage.articles.length">本阶段暂未发布文章。</p>
            </div>
          </section>
          <ContentState v-if="!project.stages.length" title="目录筹备中" description="文章发布后可在这里按阶段阅读。" />
        </div>

        <aside>
          <section class="overview journal-panel">
            <h2>项目概况</h2>
            <div class="status"><span>{{ project.status }}</span>项目进度 {{ project.progress }}%</div>
            <progress :value="project.progress" max="100" aria-label="项目进度" />
            <p v-if="project.description">{{ project.description }}</p>
            <div v-if="project.tags.length" class="tags">
              <RouterLink v-for="tag in project.tags" :key="tag" :to="{ name: 'projects', query: { tag } }">#{{ tag }}</RouterLink>
            </div>
            <div v-if="project.demoUrl || project.repoUrl" class="resources">
              <a v-if="project.demoUrl" :href="project.demoUrl" target="_blank" rel="noopener noreferrer">在线演示 ↗</a>
              <a v-if="project.repoUrl" :href="project.repoUrl" target="_blank" rel="noopener noreferrer">代码仓库 ↗</a>
            </div>
          </section>
          <section v-if="recent.length" class="journal-panel">
            <h2>最近更新</h2>
            <RouterLink v-for="article in recent" :key="article.id" :to="chapterTo(article)">
              <time :datetime="article.publishedAt">{{ displayDate(article.publishedAt) }}</time>
              {{ article.title }}
            </RouterLink>
          </section>
          <section v-if="related.length" class="journal-panel">
            <h2>同类专栏</h2>
            <RouterLink v-for="item in related" :key="item.slug" :to="{ name: 'project', params: { slug: item.slug } }">
              {{ item.title }}
            </RouterLink>
          </section>
        </aside>
      </div>
    </div>
  </section>
</template>

<style scoped lang="scss">
.project-hero { padding: clamp(90px, 7vw, 124px) 0 86px; }
.landscape { object-position: 28% 50%; }
.project-journal .project-hero::before {
  background:
    linear-gradient(180deg, #1726368a, transparent 32%, #16212c44),
    linear-gradient(100deg, #10282bf0 0%, #192c37a8 37%, transparent 90%);
}
.crumb, .byline, .actions, .actions > *, .heading, .reading, .status, .tags, .resources {
  display: flex;
  align-items: center;
  gap: 12px;
  font-size: 14px;
  color: var(--journal-muted);
}
a:hover, button:hover { color: var(--journal-accent); }
button { border: none; background: none; color: inherit; padding: 0; }
.crumb, .byline, .actions, .actions > * { color: #fcf8f0; }
.crumb {
  gap: 14px;
  a:first-child { white-space: nowrap; }
  a:hover { color: white; text-decoration: underline; }
  span { opacity: .6; }
}
.intro {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: clamp(24px, 5vw, 72px);
  margin-top: 26px;
  .intro-copy { min-width: 0; max-width: 720px; }
  .cover {
    width: 31%;
    max-height: 260px;
    object-fit: contain;
    border-radius: 12px;
    border: 6px solid #fffdf1;
    box-shadow: 0 16px 36px #14273066;
    background: #fffdf1;
  }
  p { margin: 14px 0; font-size: 16px; line-height: 1.8; text-wrap: pretty; }
}
h1, h2 { font: 650 clamp(28px, 3.6vw, 43px)/1.32 var(--journal-serif); margin: 0; text-wrap: balance; }
h2 { font-size: 25px; color: var(--journal-ink); }
.byline {
  flex-wrap: wrap;
  gap: 4px 12px;
  margin-top: 18px;
  font-size: 13px;
  span + span::before { content: "·"; margin-right: 12px; }
}
.actions {
  flex-wrap: wrap;
  margin-top: 28px;
  gap: 12px;
  a, button {
    gap: 9px;
    padding: 0 19px;
    min-height: 44px;
    border-radius: 9px;
    border: 1px solid #fffa;
    background: #17303770;
    &:hover { background: #183341b0; color: white; }
  }
  .primary {
    color: #26383e;
    background: #ffefd6;
    border-color: transparent;
    font-weight: 600;
    svg { transform: rotate(-90deg); }
    &:hover { background: #fff8ed; color: #773b20; }
  }
  button[aria-pressed=true] svg { fill: currentColor; }
}
.layout {
  position: relative;
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(260px, 30%);
  gap: 26px;
  align-items: start;
  margin-top: calc(-1 * var(--journal-overlap));
}
.directory { padding: clamp(22px, 3vw, 36px) clamp(20px, 3vw, 40px) 10px; }
.heading { justify-content: space-between; }
.heading button { min-height: 34px; }
.reading { gap: 16px; padding: 20px 0 26px; font-size: 13px; border-bottom: 1px solid var(--journal-rule); }
progress {
  display: block;
  min-width: 0;
  width: 100%;
  height: 4px;
  flex: 1;
  appearance: none;
  border: 0;
  background: #eae4db;
  &::-webkit-progress-bar { background: #eae4db; }
  &::-webkit-progress-value { background: #ae573a; }
  &::-moz-progress-bar { background: #ae573a; }
}
.stage + .stage { border-top: 1px solid var(--journal-rule); }
.toggle, .chapter {
  display: grid;
  grid-template-columns: 42px minmax(0, 1fr) auto 18px;
  gap: 12px;
  align-items: center;
  width: 100%;
  text-align: left;
  padding: 23px 0;
  small { font-size: 13px; color: var(--journal-muted); }
  strong { font-size: 18px; font-weight: 600; }
  strong + small { display: block; margin-top: 4px; }
  svg { transition: transform .2s; color: var(--journal-muted); }
  &[aria-expanded=true] svg { transform: rotate(90deg); }
}
.number {
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  font: italic 20px/1.2 Georgia, serif;
  color: var(--journal-accent);
  background: var(--journal-wash);
  border-radius: 50%;
}
.toggle[aria-expanded=true] .number { background: #324f4c; color: #fff6e6; }
.chapters { margin: -4px 0 16px 54px; }
.chapters p { font-size: 14px; color: var(--journal-muted); }
.chapter {
  grid-template-columns: minmax(0, 1fr) auto 18px;
  padding: 13px 0;
  border-top: 1px solid #eae5de;
  font-size: 15px;
  &.current { color: var(--journal-accent); }
  .required { font-size: 12px; padding: 2px 5px; background: var(--journal-wash); color: var(--journal-accent); white-space: nowrap; }
  .read { color: #396c54; }
  svg { grid-column: 3; }
}
aside {
  font-size: 14px;
  h2 { font-size: 20px; margin-bottom: 14px; }
  section { padding: clamp(20px, 2vw, 28px); }
  section + section { margin-top: 20px; }
  section > a { display: block; padding: 13px 0; border-top: 1px solid var(--journal-rule); }
  time { display: block; font-size: 12px; color: var(--journal-muted); }
}
.overview {
  progress { height: 6px; border-radius: 9px; overflow: hidden; }
  p { margin: 18px 0 0; line-height: 1.85; color: var(--journal-muted); white-space: pre-line; }
}
.status {
  justify-content: space-between;
  font-size: 13px;
  margin-bottom: 8px;
  span { color: var(--journal-accent); }
}
.tags, .resources { flex-wrap: wrap; margin-top: 16px; gap: 8px 14px; color: var(--journal-accent); }
.resources { border-top: 1px solid var(--journal-rule); padding-top: 14px; }
.tags a:hover, .resources a:hover { text-decoration: underline; }
@media (max-width: 820px) {
  .layout { grid-template-columns: minmax(0, 1fr); }
  .intro { flex-direction: column; align-items: start; }
  .intro .cover { width: auto; max-height: 210px; max-width: 100%; align-self: center; }
  .project-journal .project-hero::before {
    background: linear-gradient(180deg, #1a2c408f, #12282d80 38%, #0d2733c2);
  }
  .project-hero { padding: 88px 0 60px; }
  .intro p { font-size: 14px; }
  .layout { gap: 18px; }
}
@media (max-width: 520px) {
  .landscape { object-position: 39% 50%; }
  h1 { font-size: clamp(23px, 7.4vw, 29px); }
  .toggle { grid-template-columns: 24px minmax(0, 1fr) auto 16px; gap: 8px; padding: 18px 0; }
  .number { width: 24px; height: 24px; font-size: 14px; }
  .directory { padding-inline: 16px; }
  .byline { gap: 3px 10px; font-size: 12px; }
  .byline span + span::before { display: none; }
  .reading { font-size: 12px; }
  h2 { font-size: 22px; }
  .toggle strong { font-size: 16px; }
  .chapters { margin-left: 0; }
  .chapter { gap: 8px; font-size: 14px; }
  .actions { margin-top: 20px; gap: 8px; }
  .actions a, .actions button { padding-inline: 10px; }
  .reading { gap: 10px; }
}
</style>
