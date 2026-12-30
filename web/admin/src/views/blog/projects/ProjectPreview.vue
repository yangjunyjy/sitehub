<template>
  <article>
    <div class="category">{{ form.category }} / 项目专栏</div>
    <header>
      <div>
        <h1>{{ form.title || '专栏标题' }}</h1>
        <p v-if="form.summary">{{ form.summary }}</p>
        <small>
          <template v-if="form.authorName">{{ form.authorName }} · </template>
          {{ stages.length }} 个阶段 · {{ visibleCount }} 篇
        </small>
      </div>
      <img
        v-if="coverAddress(form.cover) && !brokenCover"
        :src="coverAddress(form.cover)"
        alt=""
        @error="brokenCover = true"
      />
      <small v-if="brokenCover">封面加载失败，发布后将隐藏</small>
    </header>
    <div class="layout">
      <div>
        <h2>专栏目录</h2>
        <p v-if="!stages.length">目录筹备中</p>
        <section v-for="(stage, index) in stages" :key="stage.key">
          <h3>
            <b>{{ String(index + 1).padStart(2, '0') }}</b
            >{{ stage.title || '未命名阶段' }}
          </h3>
          <small v-if="stage.description">{{ stage.description }}</small>
          <p v-if="!stage.articles.length">本阶段暂未发布文章。</p>
          <p v-for="article in stage.articles" :key="article.id" class="chapter">
            {{ article.title }}
            <small v-if="article.required" class="required">必读</small>
          </p>
        </section>
      </div>
      <aside>
        <h2>项目概况</h2>
        <p>{{ form.status }} · 项目进度 {{ form.progress }}%</p>
        <el-progress :percentage="form.progress" :show-text="false" :stroke-width="4" color="#ae573a" />
        <p v-if="form.description" class="description">{{ form.description }}</p>
        <div class="links">
          <span v-for="(tag, i) in form.tags" :key="i">#{{ tag }}</span>
        </div>
        <div class="links">
          <a
            v-if="externalAddress(form.demoUrl.trim())"
            :href="form.demoUrl.trim()"
            target="_blank"
            rel="noopener noreferrer"
            >在线演示 ↗</a
          >
          <a
            v-if="externalAddress(form.repoUrl.trim())"
            :href="form.repoUrl.trim()"
            target="_blank"
            rel="noopener noreferrer"
            >代码仓库 ↗</a
          >
        </div>
      </aside>
    </div>
  </article>
</template>

<script setup>
import { computed, ref } from 'vue'
import { externalAddress } from '@/utils/external-address.mjs'
import { coverAddress } from './editor.js'

const props = defineProps({ form: { type: Object, required: true }, visibleCount: Number })
const brokenCover = ref(false)
const stages = computed(() =>
  props.form.stages.map((stage) => ({
    ...stage,
    articles: stage.articles.filter((article) => article.published),
  })),
)
</script>

<style scoped lang="scss">
article {
  color: #2b2c2c;
  overflow-wrap: anywhere;
  line-height: 1.8;
}
header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  margin: 18px 0 32px;
}
header img {
  width: 31%;
  aspect-ratio: 16 / 10;
  border-radius: 6px;
  object-fit: cover;
}
.category,
small,
p {
  color: #6e6862;
}
h1,
h2,
b {
  font-family: Georgia, 'Songti SC', 'SimSun', serif;
}
h1 {
  font-size: 28px;
  line-height: 1.4;
}
h2 {
  font-size: 20px;
  padding-bottom: 8px;
  border-bottom: 2px solid #343332;
}
p {
  margin: 10px 0;
}
.layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 32%;
  gap: 36px;
}
section {
  padding: 16px 0;
  border-bottom: 1px solid #e9e4dd;
}
h3 {
  font-size: 16px;
}
b,
.required,
a {
  color: #9b492c;
}
b {
  margin-right: 12px;
}
.description {
  white-space: pre-line;
}
.chapter {
  color: #343331;
}
.chapter small {
  margin-left: 6px;
}
.links {
  display: flex;
  gap: 5px 12px;
  flex-wrap: wrap;
  margin-top: 14px;
}
@media (max-width: 600px) {
  header {
    flex-direction: column;
    align-items: stretch;
  }
  header img {
    width: 100%;
  }
  .layout {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
