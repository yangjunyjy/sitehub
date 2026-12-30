<template>
  <div class="directory" :class="{ split: !readonly && canPick }">
    <div class="outline">
      <div class="directory-heading">
        <div class="directory-stats">
          <strong>阅读顺序</strong>
          <span>{{ stages.length }} 个阶段 · {{ linked.size }} 篇文章</span>
        </div>
        <el-button v-if="!readonly" type="primary" plain :icon="Plus" @click="addStage">新增阶段</el-button>
      </div>
      <el-empty v-if="!stages.length" description="还没有安排阅读阶段" :image-size="90">
        <template v-if="!readonly" #default>
          <el-button @click="useTemplate">使用五阶段模板</el-button>
          <p class="template">{{ stageTemplate.join(' · ') }}</p>
        </template>
      </el-empty>
      <p v-else-if="!readonly && !canPick" class="warning">缺少文章列表权限，暂时无法从文章库添加内容。</p>
      <section
        v-for="(stage, index) in stages"
        :key="stage.key"
        :data-stage="stage.key"
        class="stage"
        :class="{ target: dropIndex === index || (!readonly && canPick && selectedKey === stage.key) }"
        @dragover="dragOver($event, index)"
        @dragleave.self="dropIndex = -1"
        @drop.prevent="drop(index)"
        @dragend="clearDrag"
      >
        <header>
          <span
            v-if="!readonly"
            draggable="true"
            title="拖动调整阶段位置"
            class="drag"
            @dragstart="drag($event, index)"
          >
            <el-icon><Rank /></el-icon>
          </span>
          <button type="button" :aria-expanded="!collapsed.has(stage.key)" @click="toggle(stage.key)">
            <el-icon><ArrowRight v-if="collapsed.has(stage.key)" /><ArrowDown v-else /></el-icon>
            <strong>{{ String(index + 1).padStart(2, '0') }}</strong>
            <span>{{ stage.title || '未命名阶段' }}</span>
          </button>
          <small>{{ stage.articles.length }} 篇</small>
          <template v-if="!readonly">
            <AdminRowAction
              action="moveUp"
              label="上移阶段"
              :disabled="index === 0"
              @click="moveItem(stages, index, index - 1)"
            />
            <AdminRowAction
              action="moveDown"
              label="下移阶段"
              :disabled="index === stages.length - 1"
              @click="moveItem(stages, index, index + 1)"
            />
            <AdminRowAction action="delete" label="删除阶段" @click="removeStage(index)" />
          </template>
        </header>
        <div v-show="!collapsed.has(stage.key)" class="stage-body">
          <div class="stage-fields">
            <el-input
              v-model="stage.title"
              aria-label="阶段标题"
              placeholder="阶段标题（必填）"
              maxlength="200"
              :disabled="readonly"
            />
            <el-input
              v-model="stage.description"
              aria-label="阶段说明"
              placeholder="阶段说明（可选）"
              :disabled="readonly"
            />
          </div>
          <div v-for="(article, i) in stage.articles" :key="article.id" class="article">
            <div class="article-name">
              <small>{{ String(i + 1).padStart(2, '0') }}</small>
              <span>{{ article.title }}</span>
              <el-tag v-if="article.unavailable" size="small" type="danger">失效，请解除关联</el-tag>
              <el-tag v-else-if="!article.published" size="small" type="info">未公开</el-tag>
              <el-tag v-else-if="article.pending" size="small" type="warning">有未发布修改</el-tag>
            </div>
            <div class="chapter-actions">
              <el-checkbox v-model="article.required" :disabled="readonly">必读</el-checkbox>
              <template v-if="!readonly">
                <AdminRowAction
                  action="moveUp"
                  label="上移文章"
                  :disabled="i === 0"
                  @click="moveItem(stage.articles, i, i - 1)"
                />
                <AdminRowAction
                  action="moveDown"
                  label="下移文章"
                  :disabled="i === stage.articles.length - 1"
                  @click="moveItem(stage.articles, i, i + 1)"
                />
                <el-dropdown
                  trigger="click"
                  :persistent="false"
                  :disabled="stages.length < 2"
                  @command="(target) => transfer(stage, i, target)"
                >
                  <el-button link :disabled="stages.length < 2"
                    >移至<el-icon><ArrowDown /></el-icon
                  ></el-button>
                  <template #dropdown>
                    <el-dropdown-menu>
                      <el-dropdown-item
                        v-for="(target, n) in stages"
                        :key="target.key"
                        :command="n"
                        :disabled="target === stage"
                      >
                        <span class="move-label">第 {{ n + 1 }} 阶段 · {{ target.title || '未命名阶段' }}</span>
                      </el-dropdown-item>
                    </el-dropdown-menu>
                  </template>
                </el-dropdown>
                <AdminRowAction action="delete" label="解除关联" @click="unlink(stage, i)" />
              </template>
            </div>
          </div>
          <el-button
            v-if="!readonly"
            :disabled="!canPick"
            class="add-article"
            :icon="Plus"
            @click="pickFor(stage)"
          >
            从文章库添加
          </el-button>
        </div>
      </section>
    </div>
    <ArticlePicker
      v-if="!readonly && canPick && opened"
      ref="picker"
      v-model="selectedKey"
      :linked="linked"
      :stages="stages"
      @add="addArticles"
    />
  </div>
</template>

<script setup>
import { computed, nextTick, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowRight, ArrowDown, Plus, Rank } from '@element-plus/icons-vue'
import AdminRowAction from '@/components/admin/AdminRowAction.vue'
import { useRbacStore } from '@/store/rbac'
import { createStage, moveItem, stageTemplate } from './editor.js'
import ArticlePicker from './ArticlePicker.vue'

const stages = defineModel({ type: Array, required: true })
const props = defineProps({ readonly: Boolean, active: Boolean })
const rbac = useRbacStore()
const canPick = computed(() => rbac.hasPermission('blog:article:list'))
const collapsed = reactive(new Set())
const linked = computed(
  () => new Set(stages.value.flatMap((stage) => stage.articles.map((article) => article.id))),
)
const picker = ref()
const opened = ref(false)
const selectedKey = ref()
watch(
  () => props.active,
  (active) => {
    if (active) opened.value = true
  },
  { immediate: true },
)
watch(
  () => stages.value.map((stage) => stage.key),
  (keys) => {
    if (!keys.includes(selectedKey.value)) selectedKey.value = keys[0]
  },
  { immediate: true },
)

async function pickFor(stage) {
  selectedKey.value = stage.key
  await nextTick()
  picker.value?.focus()
}
async function addArticles(articles) {
  const stage = stages.value.find((item) => item.key === selectedKey.value)
  if (!stage) return
  stage.articles.push(...articles)
  collapsed.delete(stage.key)
  ElMessage.success(`已添加 ${articles.length} 篇文章到「${stage.title || '未命名阶段'}」`)
  await nextTick()
  document.querySelector(`.project-editor [data-stage="${stage.key}"]`)?.scrollIntoView({ block: 'nearest' })
}
const dragged = ref(-1)
const dropIndex = ref(-1)

function drag(event, index) {
  dragged.value = index
  event.dataTransfer.effectAllowed = 'move'
  event.dataTransfer.setData('text/plain', String(index))
}
function dragOver(event, index) {
  if (dragged.value < 0 || props.readonly) return
  event.preventDefault()
  dropIndex.value = index
}
function clearDrag() {
  dragged.value = dropIndex.value = -1
}
function drop(index) {
  if (!props.readonly) moveItem(stages.value, dragged.value, index)
  clearDrag()
}
function toggle(key) {
  if (collapsed.has(key)) collapsed.delete(key)
  else collapsed.add(key)
}
function addStage() {
  const stage = createStage()
  stages.value.push(stage)
  selectedKey.value = stage.key
  focusStage(stage.key)
}
async function focusStage(key) {
  collapsed.delete(key)
  await nextTick()
  document.querySelector(`.project-editor [data-stage="${key}"] input`)?.focus()
}
defineExpose({ focusStage })
function useTemplate() {
  stages.value = stageTemplate.map((title) => createStage({ title }))
}
function transfer(stage, index, to) {
  const target = stages.value[to]
  if (!target || target === stage) return
  target.articles.push(stage.articles.splice(index, 1)[0])
  collapsed.delete(target.key)
}
async function removeStage(index) {
  const stage = stages.value[index]
  const message = stage.articles.length
    ? `删除该阶段会解除 ${stage.articles.length} 篇文章的关联，原文将保留。也可取消后通过「移至」将文章移到其他阶段。`
    : `确定删除「${stage.title || '未命名阶段'}」吗？`
  const confirmed = await ElMessageBox.confirm(message, '删除阶段', {
    type: 'warning',
    confirmButtonText: '删除阶段',
    cancelButtonText: '取消',
    confirmButtonType: 'danger',
  }).then(
    () => true,
    () => false,
  )
  if (confirmed) stages.value.splice(index, 1)
}
async function unlink(stage, index) {
  const confirmed = await ElMessageBox.confirm(
    `确定从此阶段移除「${stage.articles[index].title}」？原文将保留。`,
    '解除关联',
    { type: 'warning', confirmButtonText: '解除关联', cancelButtonText: '取消' },
  ).then(
    () => true,
    () => false,
  )
  if (confirmed) stage.articles.splice(index, 1)
}
</script>

<style scoped lang="scss">
.directory {
  display: grid;
  gap: 22px;
  align-items: start;
}
.directory.split {
  grid-template-columns: minmax(0, 1fr) clamp(350px, 31%, 470px);
}
.outline {
  min-width: 0;
  container-type: inline-size;
}
.directory-stats {
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: 6px 14px;
}
.directory-stats strong {
  font-size: 18px;
  color: #23374e;
}
.directory-stats span {
  font-size: 13px;
}
.outline > .el-empty {
  background: white;
  border-radius: 12px;
  margin-top: 16px;
  border: 1px dashed #c8d4e4;
}
@media (max-width: 1150px) {
  .directory.split {
    grid-template-columns: minmax(0, 1fr);
  }
}
.directory-heading,
header,
header button,
.article,
.article-name,
.chapter-actions {
  display: flex;
  align-items: center;
}
.directory-heading {
  justify-content: space-between;
  color: #556a80;
}
.template {
  margin-top: 14px;
  font-size: 12px;
  color: #61778a;
  text-align: center;
  line-height: 1.8;
}
.warning {
  margin-top: 12px;
  color: #966613;
}
.stage {
  margin-top: 16px;
  border-radius: 11px;
  border: 1px solid var(--line);
  overflow: hidden;
  background: #fff;
}
.stage.target {
  box-shadow: 0 3px 12px #245ec60a;
}
.stage.target header {
  background: #edf4ff;
}
.stage.target {
  border-color: #9cbff4;
}
header {
  padding: 12px 16px;
  background: #fafbfd;
}
.drag {
  display: inline-flex;
  color: #8495a5;
  padding: 6px;
  cursor: grab;
  user-select: none;
}
header button {
  font: inherit;
  flex: 1;
  min-width: 0;
  gap: 8px;
  background: none;
  border: 0;
  cursor: pointer;
  color: #28445b;
}
header button .el-icon {
  flex: none;
}
header button strong {
  color: #2274be;
}
header button span {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  font-weight: 600;
}
small {
  flex: none;
  margin: 0 10px;
  color: #62788b;
  font-variant-numeric: tabular-nums;
}
.stage-body {
  padding: 16px 20px;
}
.stage-fields {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.6fr);
  gap: 10px;
  margin-bottom: 9px;
}
.article {
  gap: 12px;
  padding: 7px 0;
  border-top: 1px solid #edf0f4;
}
.stage-fields + .article {
  border: 0;
}
.article-name {
  flex: 1;
  min-width: 0;
  gap: 8px;
  color: #2f3e51;
  line-height: 1.5;
  overflow-wrap: anywhere;
}
.article-name small {
  margin: 0 4px 0 0;
}
.article-name .el-tag {
  flex: none;
}
.chapter-actions {
  margin-left: auto;
}
.chapter-actions .el-checkbox {
  margin-right: 10px;
}
.chapter-actions .el-dropdown {
  margin: 0 7px;
}
.move-label {
  max-width: min(300px, 70vw);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.add-article {
  margin-top: 5px;
  width: 100%;
  border-style: dashed;
  color: #2771b2;
}
@container (max-width: 580px) {
  .article {
    flex-direction: column;
    align-items: stretch;
    gap: 4px;
  }
  .stage-fields {
    grid-template-columns: minmax(0, 1fr);
  }
  .stage-body {
    padding: 12px;
  }
  header {
    padding: 6px;
  }
  .directory-heading {
    gap: 8px;
  }
  .directory-stats {
    flex-direction: column;
  }
  .drag {
    display: none;
  }
  .article-name {
    font-size: 13px;
  }
}
</style>
