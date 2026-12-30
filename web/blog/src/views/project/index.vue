<script setup>
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import BlogIcon from '@/components/BlogIcon.vue';
import ContentState from '@/components/ContentState.vue';
import { projectDetail } from '@/api/projects';
import { displayDate } from '@/utils/format';

const route = useRoute();
const project = ref(null);
const loading = ref(true);
const error = ref('');
const openStages = ref(new Set());
const readArticles = ref(new Set());
const subscribed = ref(false);
let controller;
let generation = 0;

const slug = computed(() => String(route.params.slug || ''));
const allArticles = computed(() => (project.value?.stages || []).flatMap((stage) => stage.articles || []));
const readCount = computed(() => allArticles.value.filter((article) => readArticles.value.has(String(article.id))).length);
const readProgress = computed(() => allArticles.value.length ? Math.round((readCount.value / allArticles.value.length) * 100) : 0);
const currentStage = computed(() => project.value?.stages?.find((stage) => (stage.articles || []).some((article) => String(article.id) === String(route.query.article))) || null);
const projectsRouteName = 'projects';
const bookmarkIcon = 'bookmark';
const plusIcon = 'plus';

function storageKey(name) {
  return `sitehub:project:${slug.value}:${name}`;
}

function restoreState() {
  try {
    const savedStages = JSON.parse(localStorage.getItem(storageKey('stages')) || '[]');
    const savedArticles = JSON.parse(localStorage.getItem(storageKey('read')) || '[]');
    openStages.value = new Set(Array.isArray(savedStages) ? savedStages : []);
    readArticles.value = new Set(Array.isArray(savedArticles) ? savedArticles : []);
    subscribed.value = localStorage.getItem(storageKey('subscribed')) === '1';
  } catch {
    openStages.value = new Set();
    readArticles.value = new Set();
    subscribed.value = false;
  }
}

function persistState() {
  try {
    localStorage.setItem(storageKey('stages'), JSON.stringify([...openStages.value]));
    localStorage.setItem(storageKey('read'), JSON.stringify([...readArticles.value]));
    localStorage.setItem(storageKey('subscribed'), subscribed.value ? '1' : '0');
  } catch {}
}

function stageOpen(stage) {
  return openStages.value.has(stage.id);
}

function toggleStage(id) {
  const next = new Set(openStages.value);
  if (next.has(id)) next.delete(id);
  else next.add(id);
  openStages.value = next;
  persistState();
}

function chapterLocation(article) {
  return { name: 'article', params: { id: article.id }, query: { project: slug.value, article: article.id } };
}

function markRead(article) {
  const next = new Set(readArticles.value);
  next.add(String(article.id));
  readArticles.value = next;
  persistState();
}

function toggleSubscription() {
  subscribed.value = !subscribed.value;
  persistState();
}

function stageProgress(stage) {
  const articles = stage.articles || [];
  if (!articles.length) return 0;
  return Math.round((articles.filter((article) => readArticles.value.has(String(article.id))).length / articles.length) * 100);
}

async function load() {
  const id = ++generation;
  controller?.abort();
  controller = new AbortController();
  loading.value = true;
  error.value = '';
  project.value = null;
  try {
    const result = await projectDetail(slug.value, { signal: controller.signal });
    if (id !== generation) return;
    if (!result.data?.title || !Array.isArray(result.data?.stages)) throw new Error('专栏响应无效，请稍后重试');
    project.value = result.data;
    document.title = `${project.value.title} · 项目专栏 · 云间小记`;
    restoreState();
    if (project.value.stages[0]) openStages.value = new Set([project.value.stages[0].id, ...openStages.value]);
  } catch (failure) {
    if (id === generation && failure.name !== 'CanceledError' && failure.code !== 'ERR_CANCELED') error.value = failure.message;
  } finally {
    if (id === generation) loading.value = false;
  }
}

watch(slug, load, { immediate: true });
onBeforeUnmount(() => {
  generation++;
  controller?.abort();
});
</script>

<template>
  <main class='project-page'>
    <ContentState v-if='loading' loading title='正在打开专栏' description='正在整理阅读目录。' />
    <ContentState v-else-if='error' :error='error' @retry='load' />
    <ContentState v-else-if='!project' title='找不到这个专栏' description='链接有误，或专栏已经下线。' />
    <template v-else>
      <section class='project-head'>
        <div class='project-head-shell'>
          <nav class='project-crumb' aria-label='专栏位置'>
            <RouterLink :to='{ name: projectsRouteName }'>项目专栏</RouterLink>
            <span aria-hidden='true'>/</span>
            <strong>{{ project.title }}</strong>
          </nav>
          <div class='project-head-main'>
            <div v-if='project.cover' class='project-head-cover' :style='{ backgroundImage: `url(${JSON.stringify(project.cover)})` }' aria-hidden='true' />
            <div>
              <div class='project-overline'><span>{{ project.category }}</span><i />{{ project.status }}</div>
              <h1>{{ project.title }}</h1>
              <p>{{ project.summary }}</p>
              <div class='project-tags'>
                <span v-for='tag in project.tags' :key='tag'>{{ tag }}</span>
              </div>
            </div>
            <button class='subscribe-button' type='button' :class='{ subscribed }' @click='toggleSubscription'>
              <BlogIcon :name='subscribed ? bookmarkIcon : plusIcon' :size='16' />{{ subscribed ? '已订阅' : '订阅专栏' }}
            </button>
          </div>
          <div class='project-stats'>
            <span>{{ project.author?.name || '云间小记' }}</span>
            <span>{{ project.articleCount }} 篇文章</span>
            <span>{{ project.stages.length }} 个阶段</span>
            <span>更新于 {{ displayDate(project.updatedAt) }}</span>
          </div>
        </div>
      </section>

      <section class='project-layout'>
        <div class='project-main'>
          <div class='project-reading-progress'>
            <div>
              <strong>阅读进度</strong>
              <span>{{ readCount }} / {{ allArticles.length }} 篇</span>
            </div>
            <div class='progress-track'><span :style='{ width: `${readProgress}%` }' /></div>
            <span class='progress-percent'>{{ readProgress }}%</span>
          </div>

          <section class='outline-panel' aria-labelledby='outline-title'>
            <div class='outline-heading'>
              <div>
                <p class='panel-kicker'>READING ROUTE</p>
                <h2 id='outline-title'>专栏目录</h2>
              </div>
              <span>{{ project.stages.length }} 个阶段</span>
            </div>
            <div class='stages'>
              <section v-for='(stage, index) in project.stages' :key='stage.id' class='stage' :class='{ open: stageOpen(stage), current: currentStage?.id === stage.id }'>
                <button class='stage-toggle' type='button' :aria-expanded='stageOpen(stage)' @click='toggleStage(stage.id)'>
                  <span class='stage-index'>{{ String(index + 1).padStart(2, '0') }}</span>
                  <span class='stage-title'>
                    <strong>{{ stage.title }}</strong>
                    <small v-if='stage.description'>{{ stage.description }}</small>
                  </span>
                  <span class='stage-count'>{{ stage.articles?.length || 0 }} 篇</span>
                  <BlogIcon name='chevron' :size='17' />
                </button>
                <Transition name='stage-expand'>
                  <div v-if='stageOpen(stage)' class='chapter-list'>
                    <RouterLink v-for='(article, articleIndex) in stage.articles' :key='article.id' class='chapter' :class='{ read: readArticles.has(String(article.id)), selected: String(route.query.article) === String(article.id) }' :to='chapterLocation(article)' @click='markRead(article)'>
                      <span class='chapter-number'>{{ String(articleIndex + 1).padStart(2, '0') }}</span>
                      <span class='chapter-title'>{{ article.title }}</span>
                      <span class='chapter-meta'>{{ article.readingTime }} 分钟</span>
                      <span class='chapter-check' aria-hidden='true'>{{ readArticles.has(String(article.id)) ? '✓' : '' }}</span>
                    </RouterLink>
                    <p v-if='!stage.articles?.length' class='stage-empty'>这一阶段还在准备中。</p>
                  </div>
                </Transition>
              </section>
            </div>
          </section>
        </div>

        <aside class='project-aside'>
          <section class='aside-card author-card'>
            <div class='author-avatar'>{{ (project.author?.name || '云').slice(0, 1) }}</div>
            <div><strong>{{ project.author?.name || '云间小记' }}</strong><span>专栏作者</span></div>
            <p>把一个项目拆开来做，也把过程慢慢写下来。</p>
          </section>
          <section class='aside-card about-card'>
            <h2>关于这个专栏</h2>
            <p>{{ project.summary }}</p>
            <div class='progress-summary'><span>项目进度</span><strong>{{ project.progress }}%</strong></div>
            <div class='progress-track'><span :style='{ width: `${project.progress}%` }' /></div>
          </section>
          <RouterLink class='back-projects' :to='{ name: projectsRouteName }'><span>←</span> 返回专栏广场</RouterLink>
        </aside>
      </section>
    </template>
  </main>
</template>

<style scoped lang='scss'>
.project-page { --journal-accent: #3975ae; --journal-wash: #edf6ff; --journal-rule: #e2e9f0; --journal-paper: #fff; min-height: 100vh; background: var(--journal-paper); color: var(--journal-ink); padding-bottom: 80px; }
.project-head { border-bottom: 1px solid var(--journal-rule); background: #fffefa; padding: clamp(92px, 10vw, 132px) 24px 30px; }
.project-head-shell { width: min(100%, 1120px); margin: auto; }
.project-crumb { display: flex; gap: 10px; align-items: center; margin-bottom: 34px; color: var(--journal-muted); font-size: 13px; a:hover { color: var(--journal-accent); } span { color: #aaa2a1; } strong { color: var(--journal-ink); font-weight: 500; } }
.project-head-main { display: grid; grid-template-columns: 156px minmax(0, 1fr) auto; align-items: start; gap: 24px; }
.project-head-cover { width: 156px; height: 104px; border-radius: 10px; background: linear-gradient(135deg, #d8eafd, #f2f8ff 50%, #c9e1f7); background-position: center; background-size: cover; box-shadow: 0 8px 22px rgb(40 91 139 / 12%); }
.project-overline { display: flex; align-items: center; gap: 9px; color: var(--journal-accent); font-size: 12px; i { width: 3px; height: 3px; border-radius: 50%; background: currentColor; } }
h1 { margin: 16px 0 12px; font: 650 clamp(32px, 4vw, 50px)/1.18 var(--journal-serif); letter-spacing: -.04em; }
.project-head-main p { max-width: 650px; margin: 0; color: var(--journal-muted); font-size: 16px; }
.project-tags { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 20px; span { border-bottom: 1px solid var(--journal-rule); padding: 3px 0; color: var(--journal-muted); font-size: 12px; &:not(:last-child)::after { content: ' · '; margin-left: 8px; color: #b0a5a1; } } }
.subscribe-button { align-self: start; display: inline-flex; align-items: center; gap: 8px; border: 1px solid var(--journal-accent); background: var(--journal-accent); color: #fff; padding: 10px 16px; font-size: 13px; transition: background .2s, color .2s; &:hover { background: transparent; color: var(--journal-accent); } &.subscribed { background: transparent; color: var(--journal-accent); } }
.project-stats { display: flex; flex-wrap: wrap; gap: 0 18px; margin-top: 34px; color: var(--journal-muted); font-size: 12px; span + span::before { content: '·'; margin-right: 18px; color: #b0a5a1; } }
.project-layout { display: grid; grid-template-columns: minmax(0, 1fr) 300px; gap: clamp(28px, 5vw, 70px); width: min(100% - 48px, 1120px); margin: 36px auto 0; }
.project-reading-progress { display: grid; grid-template-columns: auto minmax(150px, 1fr) auto; gap: 15px; align-items: center; margin-bottom: 18px; color: var(--journal-muted); font-size: 12px; strong { color: var(--journal-ink); font-weight: 500; } }
.progress-track { height: 4px; background: #e7e2dc; span { display: block; height: 100%; background: var(--journal-accent); transition: width .5s cubic-bezier(.2,.7,.2,1); } }
.progress-percent { font-variant-numeric: tabular-nums; }
.outline-panel { border: 1px solid var(--journal-rule); background: #fffefa; }
.outline-heading { display: flex; align-items: end; justify-content: space-between; gap: 14px; border-bottom: 1px solid var(--journal-rule); padding: 25px 28px 21px; h2 { margin: 4px 0 0; font: 600 26px/1.2 var(--journal-serif); } > span { color: var(--journal-muted); font-size: 12px; } }
.panel-kicker { margin: 0; color: var(--journal-accent); font-size: 10px; letter-spacing: .12em; }
.stage { border-bottom: 1px solid var(--journal-rule); &:last-child { border-bottom: 0; } &.current .stage-index { color: var(--journal-accent); } }
.stage-toggle { display: grid; grid-template-columns: 42px minmax(0, 1fr) auto 20px; align-items: center; gap: 12px; width: 100%; border: 0; background: transparent; padding: 19px 28px; text-align: left; color: var(--journal-ink); &:hover { background: var(--journal-wash); } }
.stage-index { color: #aaa1a0; font: 18px Georgia, serif; }
.stage-title { display: grid; gap: 3px; strong { font-size: 15px; font-weight: 600; } small { color: var(--journal-muted); font-size: 12px; } }
.stage-count { color: var(--journal-muted); font-size: 12px; }
.stage-toggle :deep(svg) { transition: transform .25s; }
.stage.open .stage-toggle :deep(svg) { transform: rotate(90deg); }
.chapter-list { padding: 0 28px 13px 82px; }
.chapter { display: grid; grid-template-columns: 30px minmax(0, 1fr) auto 20px; align-items: center; gap: 8px; border-top: 1px solid #eeeae5; padding: 13px 0; color: var(--journal-ink); font-size: 13px; &:hover, &.selected { color: var(--journal-accent); } &.selected { padding-left: 10px; border-left: 2px solid var(--journal-accent); } &.read .chapter-title { color: var(--journal-muted); } }
.chapter-number { color: #a39b98; font-variant-numeric: tabular-nums; }
.chapter-title { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.chapter-meta { color: var(--journal-muted); font-size: 11px; white-space: nowrap; }
.chapter-check { color: var(--journal-accent); font-size: 15px; }
.stage-empty { margin: 0; border-top: 1px solid #eeeae5; padding: 13px 0; color: var(--journal-muted); font-size: 12px; }
.stage-expand-enter-active, .stage-expand-leave-active { overflow: hidden; transition: max-height .28s ease, opacity .2s; } .stage-expand-enter-from, .stage-expand-leave-to { max-height: 0; opacity: 0; } .stage-expand-enter-to, .stage-expand-leave-from { max-height: 500px; opacity: 1; }
.project-aside { display: grid; align-content: start; gap: 14px; }
.aside-card { border: 1px solid var(--journal-rule); background: #fffefa; padding: 22px; }
.author-card { display: grid; grid-template-columns: 44px 1fr; gap: 4px 12px; align-items: center; .author-avatar { display: grid; grid-row: span 2; place-items: center; width: 44px; height: 44px; border-radius: 50%; background: var(--journal-wash); color: var(--journal-accent); font: 20px var(--journal-serif); } strong { font-size: 15px; font-weight: 600; } span { color: var(--journal-muted); font-size: 11px; } p { grid-column: 1 / -1; margin: 14px 0 0; color: var(--journal-muted); font-size: 13px; } }
.about-card { h2 { margin: 0 0 13px; font: 600 20px var(--journal-serif); } p { margin: 0 0 22px; color: var(--journal-muted); font-size: 13px; line-height: 1.9; } }
.progress-summary { display: flex; justify-content: space-between; margin-bottom: 8px; color: var(--journal-muted); font-size: 12px; strong { color: var(--journal-ink); font-weight: 500; } }
.back-projects { display: inline-flex; gap: 8px; align-items: center; padding: 10px 0; color: var(--journal-accent); font-size: 13px; &:hover span { transform: translateX(-3px); } span { transition: transform .2s; } }
@media (max-width: 800px) { .project-head-main { grid-template-columns: 1fr auto; } .project-head-cover { grid-row: span 2; } .subscribe-button { align-self: start; } .project-layout { grid-template-columns: 1fr; } .project-aside { grid-template-columns: repeat(2, minmax(0, 1fr)); } .back-projects { grid-column: 1 / -1; } }
@media (max-width: 560px) { .project-head { padding-inline: 16px; } .project-head-shell, .project-layout { width: calc(100% - 32px); } .project-crumb { margin-bottom: 25px; } .project-head-main p { font-size: 14px; } .project-stats { margin-top: 25px; gap: 5px 12px; } .project-stats span + span::before { margin-right: 12px; } .project-layout { margin-top: 23px; } .project-reading-progress { grid-template-columns: auto auto; .progress-track { grid-column: 1 / -1; grid-row: 2; } .progress-percent { justify-self: end; } } .outline-heading { padding-inline: 18px; } .stage-toggle { grid-template-columns: 30px minmax(0, 1fr) 20px; padding-inline: 18px; .stage-count { display: none; } } .chapter-list { padding-inline: 48px 18px; } .chapter { grid-template-columns: 25px minmax(0, 1fr) 18px; .chapter-meta { display: none; } } .project-aside { grid-template-columns: 1fr; } .back-projects { grid-column: auto; } }
</style>
