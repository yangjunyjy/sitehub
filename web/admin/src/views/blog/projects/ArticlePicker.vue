<template>
  <aside ref="panel" class="library">
    <h2>
      文章库 <small>{{ pagination.total }} 篇</small>
    </h2>
    <form class="search" @submit.prevent="search">
      <el-input
        ref="searchField"
        v-model="filters.title"
        aria-label="搜索文章标题"
        placeholder="搜索文章标题"
        clearable
        @clear="search"
      />
      <el-select v-model="filters.status" aria-label="文章状态" placeholder="全部文章" @change="search">
        <el-option v-for="status in statuses" :key="status.value" :label="status.label" :value="status.value" />
      </el-select>
      <el-button native-type="submit" :icon="Search" aria-label="查询文章" />
    </form>
    <div v-loading="loading" class="results">
      <el-alert v-if="loadError" :title="loadError" type="error" :closable="false">
        <el-button link type="primary" @click="loadList">重试</el-button>
      </el-alert>
      <el-empty v-else-if="!loading && !rows.length" description="未找到匹配文章" :image-size="60" />
      <div v-for="row in rows" :key="row.id" class="result">
        <el-checkbox
          :model-value="linked.has(row.id) || selected.has(row.id)"
          :disabled="linked.has(row.id) || loading"
          @change="(checked) => toggle(row, checked)"
        >
          <span>{{ row.title || '未命名文章' }}</span>
          <small v-if="row.published_title && row.published_title !== row.title" class="public-title">
            公开标题 · {{ row.published_title }}
          </small>
        </el-checkbox>
        <small v-if="linked.has(row.id)">已关联</small>
        <small v-else-if="row.has_unpublished_changes">有未发布修改</small>
        <small v-else :class="{ published: row.status === 1 }">{{ statusLabels[row.status] }}</small>
      </div>
    </div>
    <el-pagination
      v-if="pagination.total > pagination.size"
      class="pages"
      v-model:current-page="pagination.page"
      :page-size="pagination.size"
      :total="pagination.total"
      :pager-count="5"
      size="small"
      layout="prev, pager, next"
      @current-change="loadList"
    />
    <div class="destination">
      添加到
      <el-select v-model="target" aria-label="目标阶段" placeholder="请先新增阶段" :disabled="!stages.length">
        <el-option
          v-for="(stage, i) in stages"
          :key="stage.key"
          :value="stage.key"
          :label="i + 1 + ' · ' + (stage.title || '未命名阶段')"
        />
      </el-select>
    </div>
    <div class="buttons">
      <el-button v-if="selected.size" link @click="selected.clear()">清空选择</el-button>
      <span v-else class="hint">按勾选顺序添加</span>
      <el-button :disabled="!selected.size || !target" type="primary" @click="apply"
        >添加 {{ selected.size }} 篇</el-button
      >
    </div>
  </aside>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { Search } from '@element-plus/icons-vue'
import { useAdminList } from '@/composables/useAdminList'
import { getArticleList } from '@/api/article'
import { articleListParams } from '@/utils/articles'

const props = defineProps({ linked: { type: Set, required: true }, stages: { type: Array, required: true } })
const emit = defineEmits(['add'])
const target = defineModel({ type: Number })
const panel = ref()
const searchField = ref()
function focus() {
  panel.value.scrollIntoView({ block: 'nearest' })
  searchField.value.focus()
}
defineExpose({ focus })
const rows = ref([])
const selected = reactive(new Map())
const statuses = [
  { label: '全部文章', value: '' },
  { label: '已发布', value: '1' },
  { label: '草稿', value: '0' },
  { label: '定时发布', value: '2' },
]
const statusLabels = Object.fromEntries(statuses.map((item) => [item.value, item.label]))
const filters = reactive({ title: '', status: '' })
const appliedFilters = reactive({ ...filters })
const pagination = reactive({ page: 1, size: 8, total: 0 })
const { loading, loadError, loadList } = useAdminList({
  fetcher: getArticleList,
  rows,
  pagination,
  params: () => articleListParams(appliedFilters, pagination.page, pagination.size),
  selectRows: (data) => (data.items || []).map((row) => ({ ...row, id: String(row.id) })),
  errorMessage: '文章库加载失败',
})
function search() {
  Object.assign(appliedFilters, filters)
  pagination.page = 1
  loadList()
}
function toggle(row, checked) {
  if (!checked) return selected.delete(row.id)
  selected.set(row.id, {
    id: row.id,
    title: row.published_title || row.title || '未命名文章',
    published: row.status === 1,
    required: false,
    pending: !!row.has_unpublished_changes,
  })
}
function apply() {
  const articles = [...selected.values()].filter((article) => !props.linked.has(article.id))
  if (!target.value || !articles.length) return
  emit('add', articles)
  selected.clear()
}
onMounted(loadList)
</script>

<style scoped lang="scss">
.library {
  position: sticky;
  top: 0;
  border: 1px solid var(--line);
  border-radius: 12px;
  padding: 20px;
  background: #fff;
  min-width: 0;
  display: flex;
  flex-direction: column;
  max-height: max(420px, 100dvh - 255px);
}
h2 {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin-bottom: 18px;
  font-size: 17px;
}
h2 small {
  font-size: 12px;
  font-weight: 400;
}
.hint {
  color: #65748a;
  font-size: 12px;
  margin-right: auto;
}
.destination {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  align-items: center;
  gap: 12px;
  margin: 14px 0;
  padding-top: 16px;
  border-top: 1px solid var(--line);
  color: #55677a;
}
.search .el-button {
  padding-inline: 10px;
}
.search > .el-input {
  min-width: 0;
}
.search,
.result,
.buttons {
  display: flex;
  align-items: center;
  gap: 10px;
}
.search .el-select {
  flex: 0 0 105px;
}
.results {
  min-height: 100px;
  max-height: 430px;
  overflow: auto;
  margin: 12px 0;
}
.result {
  min-height: 48px;
  border-bottom: 1px solid #eff2f6;
  justify-content: space-between;
}
.result .el-checkbox {
  margin-right: 0;
  height: auto;
  white-space: normal;
  min-width: 0;
  flex: 1;
  padding: 8px 0;
}
.result :deep(.el-checkbox__label) {
  overflow-wrap: anywhere;
  min-width: 0;
  line-height: 1.6;
}
small {
  flex: none;
  color: #66778d;
}
.published {
  color: #087357;
}
.public-title {
  display: block;
  font-size: 12px;
  font-weight: 400;
}
.pages,
.buttons {
  justify-content: flex-end;
}
.buttons .el-button {
  margin: 0;
}
.buttons .is-link {
  margin-right: auto;
}
@media (max-width: 1150px) {
  .library {
    position: static;
    max-height: none;
  }
}
@media (max-width: 480px) {
  .search {
    flex-wrap: wrap;
  }
  .search .el-select {
    flex: 1;
  }
  .results {
    max-height: 36vh;
  }
}
</style>
