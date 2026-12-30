<script setup>
import { computed, ref } from "vue";
import BlogIcon from "@/components/BlogIcon.vue";
import { projectState } from "@/utils/project";

const props = defineProps({
  project: { type: Object, required: true },
  mode: { type: String, required: true },
});
const brokenCover = ref(false);
const saved = computed(() => projectState(props.project.slug, "subscribed", 0) === 1);
</script>

<template>
  <RouterLink
    :to="{ name: 'project', params: { slug: project.slug } }"
    class="entry" :class="mode"
  >
    <img v-if="project.cover && !brokenCover" :src="project.cover" loading="lazy" alt="" @error="brokenCover = true" />
    <div class="copy">
      <div class="eyebrow">
        <span v-if="saved" title="已在本机收藏" aria-label="已在本机收藏"><BlogIcon name="bookmark" :size="15" /></span>
        <strong v-if="project.featured">精选</strong>
        <span>{{ project.category }}</span>
        <span>{{ project.status }}</span>
      </div>
      <h3>{{ project.title }}</h3>
      <p v-if="project.summary">{{ project.summary }}</p>
    </div>
    <div class="facts">
      <span>{{ project.stageCount }} 个阶段 · {{ project.articleCount }} 篇</span>
      <div class="progress" :aria-label="'项目进度 ' + project.progress + '%'">
        <div><i :style="{ width: project.progress + '%' }" /></div>
        {{ project.progress }}%
      </div>
    </div>
    <span class="enter">
      <span v-if="mode === 'feature'">进入专栏</span>
      <BlogIcon name="arrow" :size="19" />
    </span>
  </RouterLink>
</template>

<style scoped lang="scss">
.entry {
  position: relative;
  display: grid;
  grid-template-columns: minmax(0, 1fr) 158px auto;
  align-items: center;
  column-gap: clamp(22px, 4vw, 56px);
  padding: 26px 12px 26px 0;
  border-bottom: 1px solid var(--journal-rule);
  transition: background .2s, border-color .2s;
  &:hover, &:focus-visible {
    h3, .enter { color: var(--journal-accent); }
    .enter { transform: translateX(4px); }
  }
}
img {
  width: 128px;
  height: 92px;
  object-fit: cover;
  border-radius: 4px;
}
.row:has(img) { grid-template-columns: auto minmax(0, 1fr) 158px auto; }
.copy { min-width: 0; }
.eyebrow, .facts, .enter, .progress {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 13px;
  color: var(--journal-muted);
}
.eyebrow {
  flex-wrap: wrap;
  overflow-wrap: anywhere;
  span { display: inline-flex; align-items: center; }
  span + span::before, strong + span::before { content: "·"; margin-right: 10px; }
  svg { fill: var(--journal-accent); color: var(--journal-accent); }
  strong { color: var(--journal-accent); }
}
h3 {
  margin: 6px 0 0;
  font: 650 clamp(20px, 2vw, 23px)/1.42 var(--journal-serif);
  text-wrap: balance;
  transition: color .2s;
}
p {
  margin: 6px 0 0;
  color: var(--journal-muted);
  font-size: 14px;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}
.facts {
  flex-direction: column;
  align-items: stretch;
  font-variant-numeric: tabular-nums;
  gap: 6px;
}
.progress {
  div { flex: 1; height: 3px; background: #e9e3da; }
  i { display: block; height: 100%; background: #b0593c; }
}
.enter {
  transition: transform .2s;
  svg { transform: rotate(-90deg); }
}
.feature, .card {
  border: 1px solid var(--journal-rule);
  background: #fffefa;
  border-radius: 6px;
  &:hover { border-color: #bc9485; }
}
.feature {
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 28px 36px;
  margin-top: 28px;
  padding: clamp(22px, 3.2vw, 38px);
  background: #fffdf8;
  &::before {
    content: "";
    position: absolute;
    left: -1px;
    top: 32px;
    width: 3px;
    height: 36px;
    background: #ac5034;
  }
  img {
    grid-area: 1 / 2 / 3 / 3;
    width: clamp(210px, 25vw, 310px);
    height: auto;
    aspect-ratio: 16 / 10;
  }
  .copy { grid-column: 1 / -1; }
  &:has(img) {
    grid-template-columns: minmax(0, 1fr) auto auto;
    img { grid-column: 3; }
    .copy { grid-column: 1 / 3; }
  }
  .eyebrow { color: var(--journal-accent); }
  strong { font-weight: 600; }
  h3 { margin-top: 14px; font-size: clamp(23px, 2.75vw, 32px); }
  p { font-size: 15px; white-space: normal; text-wrap: pretty; }
  .facts { flex-direction: row; gap: 22px; max-width: 520px; }
  .progress { flex: 1; color: var(--journal-accent); }
  .enter { color: var(--journal-accent); font-size: 14px; font-weight: 600; }
}
.card {
  grid-template-columns: minmax(0, 1fr) auto;
  align-content: start;
  grid-template-rows: 1fr auto;
  gap: 24px;
  padding: 26px;
  &:has(img) { grid-template-rows: auto 1fr auto; }
  img, .copy { grid-column: 1 / -1; align-self: start; }
  img { width: 100%; height: auto; aspect-ratio: 16 / 7; }
  .facts { flex-direction: row; gap: 18px; }
  .progress { flex: 1; }
}
@media (max-width: 810px) {
  .entry, .row:has(img), .feature:has(img) {
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 14px 24px;
    .copy { grid-column: 1 / -1; }
    img { grid-area: auto / 1 / auto / -1; width: 100%; height: auto; aspect-ratio: 16 / 7; }
    .facts { flex-direction: row; gap: 14px; max-width: 400px; }
    .progress { flex: 1; }
    p { white-space: normal; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; }
  }
  .feature .enter span { display: none; }
  .entry.row:has(img) {
    img { grid-area: 1 / 2; width: 84px; height: 68px; }
    .copy { grid-area: 1 / 1; }
    .enter { justify-self: end; }
    .facts { grid-area: 2 / 1 / 3 / -1; margin-right: 40px; }
    .enter { grid-area: 2 / 2; }
  }
}
@media (max-width: 480px) {
  .entry.card { padding: 18px; }
  .entry.row { padding-right: 0; }
}
</style>
