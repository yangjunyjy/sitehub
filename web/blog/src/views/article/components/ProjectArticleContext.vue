<script setup>
import { computed, ref, watch } from "vue";
import { projectDetail } from "@/api/projects";
import { chapterLocation, projectChapters, projectState, saveProjectState } from "@/utils/project";

const props = defineProps({
  slug: { type: String, default: "" },
  articleId: { type: String, required: true },
});
const project = ref(null);
const footer = ref(null);
const chapters = computed(() => projectChapters(project.value));
const index = computed(() => chapters.value.findIndex(article => String(article.id) === props.articleId));
const current = computed(() => chapters.value[index.value]);
const previous = computed(() => chapters.value[index.value - 1]);
const next = computed(() => chapters.value[index.value + 1]);
const directory = computed(() => ({
  name: "project",
  params: { slug: project.value.slug },
  query: { article: props.articleId },
}));

watch(() => props.slug, async (slug, _, onCleanup) => {
  project.value = null;
  if (!slug) return;
  const controller = new AbortController();
  onCleanup(() => controller.abort());
  try {
    const { data } = await projectDetail(slug, { signal: controller.signal });
    if (!controller.signal.aborted) project.value = data;
  } catch {
    // A withdrawn or unavailable project must not block a published article.
  }
}, { immediate: true });

// The footer exists only after the article is confirmed to belong to this
// public directory. Following a link alone should not mark a chapter read.
watch(footer, (element, _, onCleanup) => {
  if (!element) return;
  const slug = project.value.slug;
  const id = props.articleId;
  const observer = new IntersectionObserver(([entry]) => {
    if (!entry.isIntersecting || footer.value !== element) return;
    const ids = projectState(slug, "read", []);
    if (!ids.includes(id)) saveProjectState(slug, "read", [...ids, id]);
    observer.disconnect();
  });
  observer.observe(element);
  onCleanup(() => observer.disconnect());
});
</script>

<template>
  <nav v-if="current" class="context" aria-label="专栏阅读位置">
    <RouterLink :to="directory">← {{ project.title }}</RouterLink>
    <span>{{ current.stageTitle }}</span>
    <span>第 {{ index + 1 }} / {{ chapters.length }} 篇</span>
    <div>
      <RouterLink v-if="previous" :to="chapterLocation(project.slug, previous)">上一篇</RouterLink>
      <RouterLink v-if="next" :to="chapterLocation(project.slug, next)">下一篇</RouterLink>
    </div>
  </nav>
  <slot />
  <nav v-if="current" ref="footer" class="pager" aria-label="专栏文章切换">
    <RouterLink :to="previous ? chapterLocation(project.slug, previous) : directory">
      <small>← {{ previous ? '上一篇' : '专栏目录' }}</small>
      {{ previous ? previous.title : project.title }}
    </RouterLink>
    <RouterLink :to="next ? chapterLocation(project.slug, next) : directory">
      <small>{{ next ? '下一篇' : '返回目录' }} →</small>
      {{ next ? next.title : project.title }}
    </RouterLink>
  </nav>
</template>

<style scoped lang="scss">
nav {
  width: min(100%, var(--reader-measure));
  margin: 0 auto;
  color: var(--journal-ink);
  overflow-wrap: anywhere;
}
.context {
  display: flex;
  align-items: center;
  gap: 6px 14px;
  flex-wrap: wrap;
  padding: 16px 0;
  border-bottom: 1px solid var(--journal-rule);
  color: var(--journal-muted);
  font-size: 13px;
  a { color: var(--journal-accent); }
  a:hover { text-decoration: underline; }
  div { margin-left: auto; display: flex; gap: 14px; }
}
.pager {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 24px;
  border-top: 1px solid var(--journal-rule);
  padding: 18px 0;
  font-size: 15px;
  a:last-child { text-align: right; }
  a:hover { color: var(--journal-accent); }
  small { display: block; margin-bottom: 5px; color: var(--journal-muted); font-size: 13px; }
}
@media (max-width: 540px) {
  .context > a { width: 100%; }
  .pager { gap: 12px; font-size: 14px; }
}
</style>
