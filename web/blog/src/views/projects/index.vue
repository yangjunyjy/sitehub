<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import BlogIcon from "@/components/BlogIcon.vue";
import BlogPagination from "@/components/BlogPagination.vue";
import ContentState from "@/components/ContentState.vue";
import { projectList } from "@/api/projects";
import { projectFilters, projectStatuses } from "@/utils/project";
import { usePageMeta } from "@/composables/usePageMeta";
import ProjectEntry from "./components/ProjectEntry.vue";
import ridges from "@/assets/projects/ridges.webp";
import "./journal.scss";

const route = useRoute();
const router = useRouter();
const search = ref("");
const searchInput = ref(null);
const filtersOpen = ref(false);
const grid = ref(true);
try { grid.value = localStorage.getItem("sitehub:project-view") !== "list"; } catch {}
const pageSize = 10;
const result = ref({ items: [], categories: [], tags: [], total: 0 });
const loading = ref(true);
const error = ref("");
const filters = computed(() => projectFilters(route.query));
const filterCount = computed(() => [filters.value.status, filters.value.tag, filters.value.sort].filter(Boolean).length);
const active = computed(() => Boolean(filterCount.value || filters.value.category || filters.value.keyword));
const pages = computed(() => Math.max(1, Math.ceil(result.value.total / pageSize)));
const categories = computed(() => {
  const items = result.value.categories;
  const all = { name: "", count: items.reduce((sum, entry) => sum + Number(entry.count), 0) };
  const selected = filters.value.category;
  return selected && !items.some(entry => entry.name === selected)
    ? [all, ...items, { name: selected, count: 0 }] : [all, ...items];
});
const featured = computed(() => {
  const first = result.value.items[0];
  return !active.value && filters.value.page === 1 && first?.featured ? first : null;
});
const entries = computed(() => featured.value ? result.value.items.slice(1) : result.value.items);
usePageMeta(() => ({
  title: "项目专栏", summary: "从立项到上线，按阶段阅读项目开发手记。",
  image: new URL(ridges, window.location.origin).href,
}));

let controller, searchTimer;
function navigate(changes, replace = false) {
  clearTimeout(searchTimer);
  const query = { ...route.query, page: undefined, q: search.value.trim() || undefined, ...changes };
  const next = { path: route.path, query };
  if (replace) router.replace(next);
  else router.push(next);
}
function submitSearch() {
  navigate({ q: search.value.trim() || undefined }, true);
}
function clearAll() {
  search.value = "";
  navigate({ category: undefined, status: undefined, tag: undefined, sort: undefined });
}
function onKeydown(event) {
  if (event.key !== "/" || event.ctrlKey || event.metaKey || event.altKey ||
    event.target.matches?.("input, textarea, select, [contenteditable]")) return;
  event.preventDefault();
  searchInput.value?.focus();
}
function setGrid(value) {
  grid.value = value;
  try { localStorage.setItem("sitehub:project-view", value ? "grid" : "list"); } catch {}
}
function changePage(page) {
  navigate({ page: page === 1 ? undefined : page });
  window.scrollTo(0, 0);
}

async function load() {
  controller?.abort();
  controller = new AbortController();
  const { signal } = controller;
  loading.value = true;
  error.value = "";
  try {
    const { data } = await projectList({ ...filters.value, pageSize }, { signal });
    if (signal.aborted) return;
    result.value = data;
    if (filters.value.page > pages.value)
      navigate({ page: pages.value === 1 ? undefined : pages.value }, true);
  } catch (failure) {
    if (!signal.aborted) error.value = failure.message || "专栏加载失败，请稍后重试";
  } finally {
    if (!signal.aborted) loading.value = false;
  }
}
watch(filters, (next) => {
  clearTimeout(searchTimer);
  search.value = next.keyword;
  load();
}, { immediate: true });
watch(search, value => {
  clearTimeout(searchTimer);
  if (value.trim() !== filters.value.keyword) searchTimer = setTimeout(submitSearch, 350);
});
onMounted(() => window.addEventListener("keydown", onKeydown));
onBeforeUnmount(() => {
  controller?.abort();
  clearTimeout(searchTimer);
  window.removeEventListener("keydown", onKeydown);
});
</script>

<template>
  <section class="project-journal projects">
    <header class="project-hero">
      <img class="landscape" :src="ridges" fetchpriority="high" alt="" />
      <div class="project-shell">
        <div class="masthead" aria-hidden="true">
          <svg width="49" height="23" viewBox="0 0 49 23" fill="none" stroke="currentColor" stroke-linejoin="round">
            <path d="M1 20 14 9l6 4 9-11 18 18H1ZM14 20l6-7m4-5 5 3 4-5" />
            <circle cx="8" cy="5" r="3" fill="currentColor" stroke="none" />
          </svg>
          Project Journals
        </div>
        <h1>项目专栏</h1>
        <p>从立项到上线，按阶段阅读项目开发手记。</p>
        <form role="search" @submit.prevent="submitSearch">
          <BlogIcon name="search" :size="18" />
          <input ref="searchInput" v-model="search" maxlength="200" placeholder="搜索专栏或技术标签" aria-label="搜索专栏" />
          <button v-if="search" type="button" aria-label="清除搜索" @click="search = ''; submitSearch(); searchInput.focus()">
            <BlogIcon name="close" :size="18" />
          </button>
          <kbd v-else>/</kbd>
        </form>
      </div>
    </header>
    <div class="project-shell">
      <div class="toolbar journal-panel">
        <nav aria-label="专栏分类">
          <button
            v-for="{ name, count } in categories" :key="name"
            :aria-pressed="filters.category === name"
            @click="navigate({ category: name || undefined })"
          >
            {{ name || '全部' }} <small v-if="count">{{ count }}</small>
          </button>
        </nav>
        <label class="category-select">
          <select aria-label="专栏分类" :value="filters.category" @change="navigate({ category: $event.target.value || undefined })">
            <option v-for="{ name, count } in categories" :key="name" :value="name">
              {{ name || '全部分类' }} ({{ count }})
            </option>
          </select>
          <BlogIcon name="chevron" :size="14" />
        </label>
        <button class="filter-toggle" :aria-expanded="filtersOpen" aria-controls="filters" @click="filtersOpen = !filtersOpen">
          筛选 {{ filterCount || '' }} <BlogIcon name="chevron" :size="14" />
        </button>
        <div id="filters" :class="{ open: filtersOpen }">
          <label>
            <select aria-label="技术标签" :value="filters.tag" @change="navigate({ tag: $event.target.value || undefined })">
              <option value="">全部标签</option>
              <option v-if="filters.tag && !result.tags.includes(filters.tag)">{{ filters.tag }}</option>
              <option v-for="tag in result.tags" :key="tag">{{ tag }}</option>
            </select>
            <BlogIcon name="chevron" :size="14" />
          </label>
          <label>
            <select aria-label="项目状态" :value="filters.status" @change="navigate({ status: $event.target.value || undefined })">
              <option value="">全部状态</option>
              <option v-for="status in projectStatuses" :key="status">{{ status }}</option>
            </select>
            <BlogIcon name="chevron" :size="14" />
          </label>
          <label>
            <select aria-label="排序方式" :value="filters.sort" @change="navigate({ sort: $event.target.value || undefined })">
              <option value="">推荐排序</option>
              <option value="latest">最近更新</option>
              <option value="oldest">最早更新</option>
            </select>
            <BlogIcon name="chevron" :size="14" />
          </label>
        </div>
      </div>

      <div class="results" :aria-busy="loading">
        <ProjectEntry v-if="!loading && !error && featured" :key="featured.slug" :project="featured" mode="feature" />
        <div v-if="active || (!loading && !error && entries.length)" class="result-heading" :class="{ 'after-feature': featured }">
          <h2 v-if="featured">更多专栏</h2>
          <span v-else role="status">{{ loading ? '正在加载…' : error ? '' : '共 ' + result.total + ' 个专栏' }}</span>
          <button v-if="active" class="reset" @click="clearAll">清空筛选</button>
          <div v-if="!loading && !error && entries.length" class="switch">
            <button :aria-pressed="!grid" aria-label="列表视图" @click="setGrid(false)"><BlogIcon name="menu" :size="18" /></button>
            <button :aria-pressed="grid" aria-label="卡片视图" @click="setGrid(true)"><BlogIcon name="grid" :size="17" /></button>
          </div>
        </div>
        <ContentState v-if="loading || error" :loading="loading" :error="error" @retry="load" />
        <template v-else-if="result.items.length">
          <div v-if="entries.length" :class="grid ? 'grid' : 'list'">
            <ProjectEntry v-for="(item, index) in entries" :key="item.slug" :project="item"
              :position="index + (featured ? 1 : 0)" :mode="grid ? 'card' : 'row'" />
          </div>
          <BlogPagination v-if="pages > 1" label="专栏分页" :page="filters.page" :pages="pages" @change="changePage" />
        </template>
        <ContentState
          v-else :title="active ? '没有找到匹配的专栏' : '专栏筹备中'"
          :description="active ? '试试更短的关键词，或清空筛选查看全部专栏。' : '专栏发布后会出现在这里。'"
        />
      </div>
    </div>
  </section>
</template>

<style scoped lang="scss">
.masthead, form, .toolbar, nav, #filters, button, .result-heading, .switch {
  display: flex;
  align-items: center;
}
.landscape { object-position: 68% 12%; }
.project-hero { padding: clamp(106px, 8.3vw, 138px) 0 86px; }
.masthead {
  gap: 13px;
  text-transform: uppercase;
  font: 600 12px/1.4 Georgia, serif;
  letter-spacing: 3px;
  color: #ffe3b6;
}
h1, h2 { margin: 12px 0 0; font: 650 clamp(38px, 4vw, 58px)/1.3 var(--journal-serif); letter-spacing: .1em; }
h2 { font-size: 25px; margin: 0; letter-spacing: .03em; }
p { margin: 10px 0 26px; font-size: 16px; letter-spacing: .05em; }
button, select, input {
  color: inherit;
  border: 0;
  background: transparent;
  padding: 0;
}
button { min-height: 34px; justify-content: center; }
button:hover, button[aria-pressed=true], select:hover, .reset { color: var(--journal-accent); }
form {
  width: min(100%, 360px);
  border: 1px solid #fffc;
  color: var(--journal-muted);
  background: #fffefbf5;
  padding: 0 16px;
  gap: 10px;
  border-radius: 10px;
  font-size: 14px;
  &:focus-within { outline: 3px solid #ffe3b6a6; }
}
input { min-width: 0; flex: 1; height: 44px; outline: 0; color: var(--journal-ink); }
kbd { border: 1px solid var(--journal-rule); border-radius: 4px; padding-inline: 6px; font: 13px/1.6 var(--font-sans); }
.toolbar {
  position: relative;
  gap: 24px;
  justify-content: space-between;
  margin-top: calc(-1 * var(--journal-overlap));
  padding-inline: clamp(16px, 2.5vw, 32px);
  color: var(--journal-muted);
}
nav {
  gap: clamp(18px, 2.5vw, 36px);
  overflow-x: auto;
  scrollbar-width: thin;
  font-size: 15px;
  button {
    flex: none;
    gap: 6px;
    padding: 19px 0;
    border-bottom: 2px solid transparent;
    &:focus-visible { outline-offset: -2px; }
    &[aria-pressed=true] { border-color: currentColor; font-weight: 600; }
  }
  small { opacity: .8; font: 12px Georgia, serif; }
}
.filter-toggle { display: none; flex: none; gap: 4px; }
.filter-toggle svg, label svg { transform: rotate(90deg); }
#filters { gap: 24px; font-size: 14px; }
label {
  position: relative;
  display: flex;
  align-items: center;
  svg { position: absolute; right: 0; pointer-events: none; }
}
select { width: 100%; max-width: 118px; appearance: none; padding: 9px 20px 9px 0; text-overflow: ellipsis; cursor: pointer; }
.category-select { display: none; color: var(--journal-accent); font-size: 14px; }
.result-heading {
  gap: 16px;
  padding-top: 26px;
  color: var(--journal-muted);
  font-size: 14px;
  &.after-feature { padding-top: 36px; color: var(--journal-ink); }
}
.switch {
  gap: 2px;
  margin-left: auto;
  button { width: 34px; border-radius: 8px; }
  button[aria-pressed=true] { background: var(--journal-wash); }
}
.list, .grid { display: grid; grid-template-columns: minmax(0, 1fr); gap: 20px; margin-block: 18px 28px; }
.grid { grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 24px; }
@media (max-width: 1020px) {
  .grid { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 18px; }
}
@media (max-width: 860px) {
  .toolbar { flex-wrap: wrap; gap: 0 12px; }
  nav { flex: 1; }
  .filter-toggle { display: flex; font-size: 14px; }
  .filter-toggle[aria-expanded=true] svg { transform: rotate(-90deg); }
  #filters {
    display: none;
    width: 100%;
    justify-content: space-between;
    gap: 12px;
    border-top: 1px solid var(--journal-rule);
    padding-block: 5px;
    &.open { display: flex; }
  }
}
@media (max-width: 700px) {
  .grid { grid-template-columns: minmax(0, 1fr); }
  .project-hero { padding: 96px 0 64px; }
  .masthead { font-size: 10px; letter-spacing: 2px; }
  form { width: 100%; }
  input { font-size: 16px; }
  kbd { display: none; }
  p { font-size: 14px; letter-spacing: 0; margin-bottom: 20px; }
  nav { display: none; }
  .category-select { display: flex; }
  .category-select select { max-width: 48vw; min-height: 50px; }
  #filters { font-size: 13px; gap: 6px; }
  #filters label, #filters select { min-width: 0; }
  .switch button { width: 40px; height: 40px; }
}
</style>
