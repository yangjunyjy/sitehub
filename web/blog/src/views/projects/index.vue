<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import BlogIcon from '@/components/BlogIcon.vue';
import ContentState from '@/components/ContentState.vue';
import { projectList } from '@/api/projects';

const route = useRoute();
const router = useRouter();
const searchInput = ref(String(route.query.q || ''));
const projects = ref([]);
const loading = ref(true);
const error = ref('');
const viewMode = ref('grid');
const searchInputRef = ref(null);
const categories = ['全部', '技术专题', '开源工具', '产品实践', '实战教程', '生活记录'];
const statuses = [
  { value: '', label: '全部状态' },
  { value: '进行中', label: '进行中' },
  { value: '已完成', label: '已完成' },
  { value: '规划中', label: '规划中' },
];
let controller;
let generation = 0;
let searchTimer;

try { viewMode.value = localStorage.getItem('sitehub:project-view') || 'grid'; } catch {}

const activeCategory = computed(() => String(route.query.category || ''));
const activeStatus = computed(() => String(route.query.status || ''));
const activeSort = computed(() => String(route.query.sort || 'latest'));
const keyword = computed(() => String(route.query.q || '').trim());
const hasFilters = computed(() => Boolean(keyword.value || activeCategory.value || activeStatus.value));
const resultsClass = computed(() => `project-grid is-${viewMode.value}`);
const emptyDescription = computed(() => hasFilters.value ? '试试换一个关键词或筛选条件。' : '专栏内容准备中，稍后再来看看。');

function projectLocation(project) { return { name: 'project', params: { slug: project.slug } }; }
function coverStyle(project) {
  return project.cover ? { backgroundImage: `url(${JSON.stringify(project.cover)})` } : {};
}
function progressStyle(project) { return { width: `${Math.max(0, Math.min(100, Number(project.progress) || 0))}%` }; }
function updateQuery(patch) {
  const query = { ...route.query, ...patch };
  for (const key of Object.keys(query)) if (query[key] === undefined || query[key] === null || query[key] === '') delete query[key];
  delete query.page;
  router.push({ name: 'projects', query });
}
function selectCategory(category) { updateQuery({ category: category === '全部' ? undefined : category }); }
function setStatus(event) { updateQuery({ status: event.target.value || undefined }); }
function setSort(event) { updateQuery({ sort: event.target.value === 'latest' ? undefined : event.target.value }); }
function setViewMode(mode) { viewMode.value = mode; try { localStorage.setItem('sitehub:project-view', mode); } catch {} }
function clearSearch() { searchInput.value = ''; updateQuery({ q: undefined }); searchInputRef.value?.focus(); }

async function load() {
  const id = ++generation;
  controller?.abort();
  controller = new AbortController();
  loading.value = true;
  error.value = '';
  try {
    const result = await projectList({ keyword: keyword.value, category: activeCategory.value, status: activeStatus.value, sort: activeSort.value }, { signal: controller.signal });
    if (id !== generation) return;
    if (!Array.isArray(result.data?.items)) throw new Error('专栏列表响应无效，请稍后重试');
    projects.value = result.data.items;
  } catch (failure) {
    if (id !== generation || failure.name === 'CanceledError' || failure.code === 'ERR_CANCELED') return;
    error.value = failure.message;
    projects.value = [];
  } finally { if (id === generation) loading.value = false; }
}
watch(() => route.query, () => { searchInput.value = String(route.query.q || ''); load(); }, { immediate: true });
watch(searchInput, value => {
  if (value === String(route.query.q || '')) return;
  clearTimeout(searchTimer);
  searchTimer = setTimeout(() => updateQuery({ q: value.trim() || undefined }), 260);
});
function onKeydown(event) {
  const target = event.target;
  if (event.key === '/' && target?.tagName !== 'INPUT' && target?.tagName !== 'TEXTAREA' && !target?.isContentEditable) { event.preventDefault(); searchInputRef.value?.focus(); }
}
onMounted(() => window.addEventListener('keydown', onKeydown));
onBeforeUnmount(() => { generation++; controller?.abort(); clearTimeout(searchTimer); window.removeEventListener('keydown', onKeydown); });
</script>

<template>
  <main class="projects-page">
    <section class="projects-shell">
      <header class="projects-heading">
        <div><h1>发现专栏</h1><p>跟随作者，系统阅读一个主题。</p></div>
        <label class="project-search"><BlogIcon name="search" :size="18" /><input ref="searchInputRef" v-model="searchInput" type="search" placeholder="搜索专栏或作者" aria-label="搜索专栏或作者" /><button v-if="searchInput" type="button" aria-label="清除搜索" @click="clearSearch">×</button><kbd>/</kbd></label>
      </header>
      <div class="project-toolbar">
        <nav class="project-categories" aria-label="专栏分类"><button v-for="category in categories" :key="category" type="button" :class="{ active: (category === '全部' && !activeCategory) || category === activeCategory }" @click="selectCategory(category)">{{ category }}</button></nav>
        <div class="project-controls"><label class="select-control"><span class="sr-only">项目状态</span><select :value="activeStatus" @change="setStatus"><option v-for="status in statuses" :key="status.value" :value="status.value">{{ status.label }}</option></select></label><label class="select-control"><span class="sr-only">排序方式</span><select :value="activeSort" @change="setSort"><option value="latest">最近更新</option><option value="oldest">最早更新</option></select></label><div class="view-switch" aria-label="切换显示方式"><button type="button" :class="{ active: viewMode === 'grid' }" aria-label="卡片视图" @click="setViewMode('grid')"><BlogIcon name="grid" :size="16" /></button><button type="button" :class="{ active: viewMode === 'list' }" aria-label="列表视图" @click="setViewMode('list')"><BlogIcon name="menu" :size="16" /></button></div></div>
      </div>
      <ContentState v-if="loading" loading title="正在整理专栏" description="马上就好。" />
      <ContentState v-else-if="error" :error="error" @retry="load" />
      <ContentState v-else-if="!projects.length" title="还没有找到专栏" :description="emptyDescription" />
      <TransitionGroup v-else name="project-card" tag="div" :class="resultsClass">
        <RouterLink v-for="project in projects" :key="project.slug" class="project-card" :to="projectLocation(project)">
          <div class="project-cover" :style="coverStyle(project)"><span class="project-status">{{ project.status || '规划中' }}</span><span class="project-count">{{ project.articleCount }} 篇文章</span></div>
          <div class="project-card-body"><div class="project-card-category">{{ project.category || '技术专题' }}</div><h2>{{ project.title }}</h2><p>{{ project.summary || '暂无专栏简介' }}</p><div class="project-card-meta"><span class="project-author">{{ project.author?.name || '匿名作者' }}</span><span class="project-divider" /> <span>{{ project.articleCount }} 篇 · {{ project.stageCount }} 个阶段</span><span class="project-live"><i />更新中</span></div><div class="project-progress"><span :style="progressStyle(project)" /></div></div>
        </RouterLink>
      </TransitionGroup>
    </section>
  </main>
</template>

<style scoped lang="scss">
.projects-page { min-height: 100vh; padding: 104px 0 80px; background: #fff; color: #1d2a38; }
.projects-shell { width: min(100% - 64px, 1216px); margin: auto; }
.projects-heading { display: flex; align-items: end; justify-content: space-between; gap: 40px; padding-bottom: 34px; }
.projects-heading h1 { margin: 0 0 8px; color: #172433; font-size: clamp(32px, 4vw, 44px); line-height: 1.12; letter-spacing: -.04em; }
.projects-heading p { margin: 0; color: #718093; font-size: 16px; }
.project-search { display: flex; align-items: center; gap: 10px; width: min(100%, 330px); border: 1px solid #e4eaf0; border-radius: 9px; background: #f8fafc; padding: 11px 13px; color: #718093; transition: border-color .2s, box-shadow .2s; }
.project-search:focus-within { border-color: #90bff0; box-shadow: 0 0 0 3px rgb(80 148 224 / 12%); }
.project-search input { min-width: 0; flex: 1; border: 0; outline: 0; background: transparent; color: #1d2a38; font-size: 13px; }
.project-search button { border: 0; background: transparent; color: #8e9bab; font-size: 20px; line-height: 1; }
.project-search kbd { border: 1px solid #dbe3ea; border-radius: 4px; padding: 1px 6px; color: #8d9aaa; font: 11px var(--font-sans); }
.project-toolbar { display: flex; align-items: center; justify-content: space-between; gap: 24px; border-bottom: 1px solid #e7edf2; }
.project-categories { display: flex; gap: 32px; overflow-x: auto; }
.project-categories button { position: relative; border: 0; background: transparent; padding: 15px 0 13px; color: #738092; font-size: 14px; white-space: nowrap; }
.project-categories button::after { position: absolute; right: 0; bottom: -1px; left: 0; height: 2px; background: transparent; content: ''; }
.project-categories button:hover, .project-categories button.active { color: #286fca; }
.project-categories button.active::after { background: #3f86df; }
.project-controls { display: flex; align-items: center; gap: 10px; }
.select-control { position: relative; }
.select-control::after { position: absolute; top: 50%; right: 10px; border: 4px solid transparent; border-top-color: #8c9aaa; content: ''; transform: translateY(2px); pointer-events: none; }
.select-control select { appearance: none; border: 1px solid #e3e9ef; border-radius: 7px; background: #fff; padding: 8px 30px 8px 11px; color: #667689; font-size: 12px; outline: 0; }
.view-switch { display: flex; gap: 3px; }
.view-switch button { display: grid; place-items: center; width: 32px; height: 32px; border: 1px solid transparent; border-radius: 6px; background: transparent; color: #8c9aaa; }
.view-switch button.active { border-color: #d7e6f7; background: #edf6ff; color: #3975ae; }
.project-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 24px; padding-top: 32px; }
.project-grid.is-list { grid-template-columns: 1fr; gap: 0; }
.project-card { overflow: hidden; border: 1px solid #e4eaf0; border-radius: 15px; background: #fff; box-shadow: 0 5px 18px rgb(33 63 90 / 4%); transition: transform .24s, border-color .24s, box-shadow .24s; }
.project-card:hover, .project-card:focus-visible { border-color: #8dbbf0; box-shadow: 0 16px 34px rgb(36 91 143 / 12%); transform: translateY(-3px); }
.project-cover { position: relative; display: flex; align-items: flex-end; justify-content: space-between; height: 176px; background: linear-gradient(135deg, #d5e7fb, #f1f7fd 50%, #c6def5); background-position: center; background-size: cover; padding: 14px; }
.project-cover::after { position: absolute; inset: 0; background: linear-gradient(180deg, transparent 48%, rgb(11 30 49 / 42%)); content: ''; }
.project-status, .project-count { position: relative; z-index: 1; border-radius: 5px; background: rgb(22 45 68 / 76%); padding: 5px 8px; color: #fff; font-size: 11px; }
.project-status { background: rgb(49 119 201 / 90%); }
.project-card-body { padding: 18px 18px 16px; }
.project-card-category { color: #3975ae; font-size: 12px; }
.project-card h2 { margin: 8px 0 8px; color: #172433; font-size: 19px; line-height: 1.35; letter-spacing: -.02em; }
.project-card p { display: -webkit-box; min-height: 42px; margin: 0 0 16px; overflow: hidden; color: #728094; font-size: 13px; line-height: 1.65; -webkit-box-orient: vertical; -webkit-line-clamp: 2; }
.project-card-meta { display: flex; align-items: center; gap: 8px; color: #7f8c9c; font-size: 11px; white-space: nowrap; }
.project-author { color: #34485c; font-weight: 600; }
.project-divider { width: 1px; height: 13px; background: #dce4eb; }
.project-live { display: inline-flex; align-items: center; gap: 5px; margin-left: auto; color: #4d9b68; }
.project-live i { width: 6px; height: 6px; border-radius: 50%; background: #41b568; }
.project-progress { height: 3px; margin-top: 15px; overflow: hidden; border-radius: 9px; background: #edf1f5; }
.project-progress span { display: block; height: 100%; border-radius: inherit; background: #5c9de8; }
.project-grid.is-list .project-card { display: grid; grid-template-columns: 220px minmax(0, 1fr); border-width: 0 0 1px; border-radius: 0; box-shadow: none; }
.project-grid.is-list .project-cover { height: 150px; margin: 16px 0; border-radius: 9px; }
.project-grid.is-list .project-card-body { padding: 28px 24px; }
.project-card-enter-active, .project-card-leave-active { transition: opacity .25s, transform .25s; }
.project-card-enter-from, .project-card-leave-to { opacity: 0; transform: translateY(8px); }
.sr-only { position: absolute; width: 1px; height: 1px; overflow: hidden; clip: rect(0 0 0 0); white-space: nowrap; }
@media (max-width: 900px) { .project-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); } .project-toolbar { align-items: start; flex-direction: column; padding-bottom: 0; } .project-controls { width: 100%; justify-content: flex-end; padding-bottom: 10px; } }
@media (max-width: 640px) { .projects-shell { width: min(100% - 32px, 1216px); } .projects-page { padding-top: 82px; } .projects-heading { align-items: start; flex-direction: column; gap: 22px; } .project-search { width: 100%; } .project-grid, .project-grid.is-list { grid-template-columns: 1fr; } .project-grid.is-list .project-card { display: block; } .project-grid.is-list .project-cover { height: 176px; margin: 0; border-radius: 0; } .project-grid.is-list .project-card-body { padding: 18px; } .project-categories { width: 100%; gap: 24px; } .project-controls { justify-content: space-between; } }
</style>
