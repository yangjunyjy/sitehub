<script setup>
import { computed, ref, watch } from "vue";
import BlogIcon from "@/components/BlogIcon.vue";
import { projectState } from "@/utils/project";
import light from "@/assets/projects/forest-light.webp";
import lake from "@/assets/projects/blue-lake.webp";
import morning from "@/assets/projects/morning.webp";
import firs from "@/assets/projects/firs.webp";
import dawn from "@/assets/projects/lake-dawn.webp";
import highlands from "@/assets/projects/highlands.webp";

const props = defineProps({
  project: { type: Object, required: true },
  mode: { type: String, required: true },
  position: { type: Number, default: 0 },
});
const photos = [light, lake, morning, firs, dawn, highlands];
const brokenCover = ref(false);
const photo = computed(() => (!brokenCover.value && props.project.cover) || photos[props.position % photos.length]);
const saved = computed(() => projectState(props.project.slug, "subscribed", 0) === 1);
watch(() => props.project.cover, () => { brokenCover.value = false; });
</script>

<template>
  <RouterLink
    :to="{ name: 'project', params: { slug: project.slug } }"
    class="entry journal-panel" :class="mode"
  >
    <div class="cover">
      <img :src="photo" :loading="mode === 'feature' ? 'eager' : 'lazy'" alt="" @error="brokenCover = true" />
      <strong v-if="project.featured">
        <svg width="14" height="14" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
          <path d="M10 0Q11 9 20 10Q11 11 10 20Q9 11 0 10Q9 9 10 0"/>
        </svg>
        精选
      </strong>
    </div>
    <div class="copy">
      <div class="eyebrow">
        <span>{{ project.category }}</span>
        <span class="status">{{ project.status }}</span>
        <span v-if="saved" title="已在本机收藏" aria-label="已在本机收藏"><BlogIcon name="bookmark" :size="15" /></span>
      </div>
      <h3>{{ project.title }}</h3>
      <p v-if="project.summary">{{ project.summary }}</p>
      <div class="facts">
        <span>{{ project.stageCount }} 个阶段 · {{ project.articleCount }} 篇</span>
        <div class="progress" :aria-label="'项目进度 ' + project.progress + '%'">
          <div><i :style="{ width: project.progress + '%' }" /></div>
          {{ project.progress }}%
        </div>
      </div>
    </div>
    <span class="enter">
      <span v-if="mode === 'feature'">进入专栏</span>
      <BlogIcon name="arrow" :size="18" />
    </span>
  </RouterLink>
</template>

<style scoped lang="scss">
.entry {
  --pad: clamp(18px, 2vw, 24px);
  position: relative;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  grid-template-rows: auto 1fr;
  overflow: hidden;
  transition: box-shadow .25s, border-color .25s;
  &:hover, &:focus-visible {
    box-shadow: 0 12px 32px #39281e15;
    border-color: #dacbbb;
    h3, .enter { color: var(--journal-accent); }
  }
}
.cover {
  position: relative;
  overflow: hidden;
  aspect-ratio: 2.15;
  background: #ede6d9;
  img {
    width: 100%;
    height: 100%;
    display: block;
    object-fit: cover;
  }
  strong {
    position: absolute;
    top: 14px;
    left: 16px;
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 4px 11px;
    color: #7a4223;
    background: #fffbf1ed;
    border-radius: 6px;
    font-size: 13px;
    letter-spacing: .12em;
  }
}
.copy {
  padding: var(--pad);
  min-width: 0;
  display: flex;
  flex-direction: column;
}
.eyebrow, .facts, .enter, .progress {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 13px;
  color: var(--journal-muted);
}
.eyebrow {
  flex-wrap: wrap;
  gap: 4px 14px;
  color: var(--journal-accent);
  span { display: inline-flex; align-items: center; }
  .status {
    color: var(--journal-muted);
    &::before { content: ""; margin-right: 14px; width: 1px; height: 12px; background: #d7d5c9; }
  }
  svg { fill: currentColor; }
}
h3 {
  margin: 8px 0 0;
  font: 650 clamp(20px, 2vw, 23px)/1.45 var(--journal-serif);
  text-wrap: balance;
  transition: color .2s;
}
p {
  margin: 8px 0 0;
  color: var(--journal-muted);
  font-size: 14px;
  line-height: 1.75;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.facts {
  margin-top: auto;
  padding: 22px 32px 0 0;
  gap: clamp(14px, 1.5vw, 20px);
  font-variant-numeric: tabular-nums;
}
.progress {
  flex: 1;
  div { flex: 1; max-width: 130px; height: 4px; background: #eeeae3; border-radius: 6px; }
  i { display: block; height: 100%; background: #bc7146; border-radius: inherit; }
}
.enter {
  position: absolute;
  bottom: var(--pad);
  right: var(--pad);
  height: 21px;
  color: var(--journal-accent);
  transition: transform .2s;
  svg { transform: rotate(-90deg); }
}
.feature {
  --pad: clamp(26px, 3.3vw, 44px);
  grid-template-columns: 43% minmax(0, 1fr);
  grid-template-rows: auto;
  margin-top: 28px;
  .cover { aspect-ratio: auto; min-height: clamp(250px, 20vw, 290px); }
  img { position: absolute; }
  strong { top: 22px; left: 24px; }
  h3 { margin-top: 16px; font-size: clamp(24px, 2.4vw, 32px); }
  p { font-size: 15px; -webkit-line-clamp: 3; }
  .facts { padding: 32px 122px 0 0; }
  .enter { font-size: 14px; font-weight: 600; }
}
.row {
  grid-template-columns: 188px minmax(0, 1fr);
  grid-template-rows: auto;
  .cover { aspect-ratio: auto; }
  img { position: absolute; }
  .facts { padding-top: 12px; }
  .enter { top: calc(50% - 10px); }
  .copy { padding-right: 56px; }
}
@media (max-width: 810px) {
  .feature {
    --pad: 22px;
    .facts { padding-right: 36px; }
    .enter span { display: none; }
  }
}
@media (max-width: 700px) {
  .feature {
    --pad: 18px;
    margin-top: 20px;
    grid-template-columns: minmax(0, 1fr);
    .cover { min-height: 0; aspect-ratio: 2; }
    h3 { font-size: clamp(20px, 6.4vw, 23px); margin-top: 8px; }
    p { font-size: 14px; -webkit-line-clamp: 2; }
    .facts { padding-top: 20px; }
    strong { top: 12px; left: 12px; }
  }
  .row {
    grid-template-columns: 28% minmax(0, 1fr);
    --pad: 14px;
    .copy { padding-right: var(--pad); }
    .facts { padding-right: 0; flex-wrap: wrap; gap: 6px; }
    .progress { min-width: 55px; }
    h3 { font-size: 18px; }
    .enter, p { display: none; }
    strong { left: 6px; top: 8px; font-size: 12px; padding: 2px 6px; }
  }
}
@media (prefers-reduced-motion: no-preference) {
  img { transition: transform .55s; }
  .entry:hover img { transform: scale(1.035); }
  .entry:hover .enter { transform: translateX(3px); }
}
</style>
