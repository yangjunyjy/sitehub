<template>
  <AdminListPage
    class="article-list"
    :columns="columns"
    preference-key="articles"
    title="文章管理"
    :filter-model="filters"
    :error="loadError"
    :loading="loading || batchBusy"
    v-model:current-page="pagination.page"
    v-model:page-size="pagination.size"
    :total="pagination.total"
    :page-sizes="[10, 20, 50]"
    @search="search"
    @reset="reset"
    @refresh="refresh"
    @page-change="loadList"
  >
    <template #filters>
      <el-form-item label="标题">
        <el-input v-model="filters.title" :prefix-icon="Search" placeholder="搜索文章标题" aria-label="文章标题搜索" clearable />
      </el-form-item>
      <el-form-item label="分类">
        <el-select v-model="filters.categoryId" placeholder="全部分类" filterable clearable>
          <el-option v-for="item in categories" :key="item.id" :label="item.name" :value="item.id" />
        </el-select>
      </el-form-item>
      <el-form-item label="标签">
        <el-select v-model="filters.tagId" placeholder="全部标签" filterable clearable>
          <el-option v-for="item in tags" :key="item.id" :label="item.name" :value="item.id" />
        </el-select>
      </el-form-item>
    </template>
    <template #actions>
      <el-button type="primary" :icon="Plus" v-if="!inTrash && can('create')" @click="create">新建文章</el-button>
      <el-button v-if="!inTrash && can('create')" :icon="Upload" @click="importOpen = true">批量导入 ZIP</el-button>
      <el-button :icon="Download" :loading="exporting" :disabled="!canBatch" @click="exportSelected">
        导出所选{{ selected.length ? ` (${selected.length})` : '' }}
      </el-button>
      <template v-if="can('delete')">
        <el-button v-if="!inTrash" type="danger" plain :icon="Delete" :disabled="!canBatch"
          @click="batch('delete')">批量删除</el-button>
        <template v-else>
          <el-button :icon="RefreshLeft" :disabled="!canBatch" @click="batch('restore')">批量恢复</el-button>
          <el-button type="danger" plain :icon="Delete" :disabled="!canBatch" @click="batch('purge')">彻底删除</el-button>
          <el-button type="danger" text :disabled="blocked" @click="batch('purge', null)">清空回收站</el-button>
        </template>
      </template>
    </template>
    <template #tabs
      ><div class="article-status-tabs" role="tablist" aria-label="文章发布状态">
        <button
          v-for="tab in statuses"
          :key="tab.value"
          role="tab"
          :disabled="batchBusy"
          :aria-selected="filters.status === tab.value"
          :class="{ active: filters.status === tab.value }"
          @click="changeStatus(tab.value)"
        >
          {{ tab.label }}
        </button>
      </div></template
    >
    <template #notice v-if="optionsError || batchBusy || inTrash">
      <span v-if="batchBusy" role="status">{{ batchProgress }}</span>
      <span v-else-if="inTrash">回收站中的文章可恢复为草稿。彻底删除会同时移除历史版本、评论与专栏关联。</span>
      <span v-if="optionsError">{{ optionsError }}<el-button link type="primary" @click="loadOptions">重试</el-button></span>
    </template>
    <template #default="{ tableHeight, tableProps }"
      ><AdminDataTable
        v-bind="tableProps"
        :max-height="tableHeight"
        ref="tableRef"
        :data="articles"
        row-key="id"
        class="admin-table article-table"
        @selection-change="selected = $event"
        :empty-text="
          loadError ? '文章加载失败，请点击刷新重试' : '暂无匹配文章，可以调整筛选或新建文章'
        "
      >
        <template #content="{ row }"
          ><div class="article-cell">
            <el-image v-if="row.cover" :src="row.cover" fit="cover" class="article-cover"
              ><template #error
                ><div class="cover-fallback">
                  <el-icon><Document /></el-icon></div></template
            ></el-image>
            <div v-else class="article-cover cover-fallback">
              <el-icon><Document /></el-icon>
            </div>
            <div class="article-copy">
              <button
                v-if="can('update') || can('select') || can('list')"
                @click="edit(row)"
                class="article-title"
              >
                {{ row.title || '未命名草稿' }}
              </button>
              <span v-else class="article-title">{{ row.title || '未命名草稿' }}</span>
              <p>{{ row.summary || '暂无摘要' }}</p>
            </div>
          </div></template
        >
        <template #taxonomy="{ row }"
          ><div class="category-name">{{ row.category?.name || '未分类' }}</div>
          <div class="article-tags">
            <span v-for="(tag, index) in row.tags.slice(0, 2)" :key="tag.id || index">{{
              tag.name
            }}</span
            ><small v-if="row.tags.length > 2">+{{ row.tags.length - 2 }}</small>
          </div></template
        >
        <template #status="{ row }"
          ><span class="article-state" :class="row.deleted_at ? 'trashed' : `status-${row.status}`"
            ><i />{{ row.deleted_at ? '回收站' : statusLabel(row.status) }}</span
          ></template
        >
        <template #views="{ row }">{{ Number(row.views || 0).toLocaleString() }}</template>
        <template #updatedAt="{ row }"
          ><div class="article-date">
            {{ formatDate(row.updatedAt) }}<small>{{ formatTime(row.updatedAt) }}</small>
          </div></template
        >
        <template #isTop="{ row }"
          ><el-switch
            :model-value="row.isTop"
            :loading="busy.has(row.id)"
            :disabled="!!loadError || !can('audit') || !!row.deleted_at"
            :aria-label="`置顶 ${row.title}`"
            @change="(value) => toggleTop(row, value)"
        /></template>
        <template #actions="{ row }"
          ><AdminRowActions :inert="batchBusy || undefined"
            ><AdminRowAction
              v-if="can('update') || can('select') || can('list')"
              :action="can('update') ? 'edit' : 'view'"
              @click="edit(row)" /><AdminRowAction
              action="export"
              :disabled="busy.has(row.id)"
              @click="exportOne(row)" /><AdminRowAction
              v-if="can('delete') && !row.deleted_at"
              action="delete"
              label="移入回收站"
              :disabled="busy.has(row.id) || !!loadError"
              @click="remove(row)" /><AdminRowAction
              v-if="can('delete') && row.deleted_at"
              action="restore"
              :disabled="busy.has(row.id)"
              @click="restore(row)" />
            <AdminRowAction
              v-if="can('delete') && row.deleted_at"
              action="delete"
              label="彻底删除"
              :disabled="blocked || busy.has(row.id)"
              @click="batch('purge', [row])" />
          </AdminRowActions
        ></template> </AdminDataTable
    ></template>
    <template #dialogs>
      <ArticleBatchImport
        v-if="importOpen && can('create')"
        :categories="categories"
        :tags="tags"
        can-view-drafts
        @close="importOpen = false"
        @imported="loadList"
        @drafts="viewDrafts"
      />
    </template>
  </AdminListPage>
</template>
<script setup>
import AdminRowAction from '@/components/admin/AdminRowAction.vue'
import AdminRowActions from '@/components/admin/AdminRowActions.vue'
import AdminListPage from '@/components/admin/AdminListPage.vue'
import AdminDataTable from '@/components/admin/AdminDataTable.vue'
import { columns } from './columns'

import { computed, ref, reactive, onMounted, onActivated, watch, defineAsyncComponent } from 'vue'
import { useRouter, useRoute, onBeforeRouteLeave } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Download, Upload, Document, Search, Delete, RefreshLeft } from '@element-plus/icons-vue'
import { getArticleList, getArticleDetail, deleteArticle, toggleArticleTop, batchArticleAction } from '@/api/article'
import { useWorkspaceStore } from '@/store/workspace'
import { collectTrash, runArticleBatch } from '@/utils/article-batch'
import { useRbacStore } from '@/store/rbac'
import { getArticleOptions, articleAction } from '@/api/article'
import { createUUID } from '@/utils/uuid'
import {
  articleListParams,
  normalizeArticle,
  articleError,
  articleMarkdown,
  articleFilename,
  saveBlob,
} from '@/utils/articles'
defineOptions({ name: 'ArticleList' })
const ArticleBatchImport = defineAsyncComponent(() => import('./components/ArticleBatchImport.vue'))
const importOpen = ref(false)
const workspace = useWorkspaceStore()
const batchBusy = ref(false)
const batchProgress = ref('')
const rbac = useRbacStore()
const can = (action) => rbac.hasPermission(`blog:article:${action}`)
const router = useRouter(),
  route = useRoute(),
  loading = ref(false),
  exporting = ref(false),
  loadError = ref(''),
  optionsError = ref(''),
  articles = ref([]),
  categories = ref([]),
  tags = ref([]),
  selected = ref([]),
  tableRef = ref(),
  busy = reactive(new Set())
const statuses = [
  { label: '全部文章', value: '' },
  { label: '已发布', value: '1' },
  { label: '草稿箱', value: '0' },
  { label: '定时发布', value: '2' },
  { label: '回收站', value: 'trash' },
]
const filters = reactive({
  title: String(route.query.keyword || ''),
  status: ['0', '1', '2', 'trash'].includes(route.query.status) ? route.query.status : '',
  categoryId: '',
  tagId: '',
})
const appliedFilters = reactive({ ...filters })
const inTrash = computed(() => appliedFilters.status === 'trash')
const blocked = computed(() => loading.value || exporting.value || !!loadError.value || batchBusy.value || busy.size > 0)
const canBatch = computed(() => selected.value.length > 0 && !blocked.value)
onBeforeRouteLeave(to => !batchBusy.value || to.path === '/login')
const pagination = reactive({ page: 1, size: 10, total: 0 })
let requestID = 0,
  mounted = false
const statusLabel = (value) => ({ 0: '草稿', 1: '已发布', 2: '定时发布' })[value] || '未知状态'
const formatDate = (value) =>
  value ? new Date(value).toLocaleDateString('zh-CN').replaceAll('/', '-') : '—'
const formatTime = (value) =>
  value ? new Date(value).toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' }) : ''
async function loadList() {
  const id = ++requestID
  loading.value = true
  loadError.value = ''
  selected.value = []
  try {
    const result = await getArticleList(
      articleListParams(appliedFilters, pagination.page, pagination.size),
      { silentError: true },
    )
    if (id !== requestID) return
    articles.value = (Array.isArray(result.data?.items) ? result.data.items : [])
      .filter(Boolean)
      .map(normalizeArticle)
    for (const view of workspace.views) {
      if (!view.articleId) continue
      const article = articles.value.find(row => String(row.id) === String(view.articleId))
      if (article) workspace.setTitle(view.path, article.title)
    }
    pagination.total = Number(result.data?.total || 0)
    tableRef.value?.clearSelection()
  } catch (error) {
    if (id === requestID) {
      loadError.value = articleError(error, '文章列表加载失败')
      articles.value = []
      pagination.total = 0
    }
  } finally {
    if (id === requestID) loading.value = false
  }
}
async function loadOptions() {
  optionsError.value = ''
  try {
    const { data } = await getArticleOptions()
    categories.value = data.categories
    tags.value = data.tags
  } catch (e) {
    optionsError.value = articleError(e)
  }
}
function search() {
  Object.assign(appliedFilters, filters)
  pagination.page = 1
  loadList()
}
function changeStatus(status) {
  filters.status = status
  search()
}
function reset() {
  Object.assign(filters, { title: '', status: '', categoryId: '', tagId: '' })
  search()
}
function viewDrafts() {
  Object.assign(filters, { title: '', status: '0', categoryId: '', tagId: '' })
  search()
}
function refresh() {
  loadOptions()
  loadList()
}
const create = () => router.push(router.page('blog/articles/create/index'))
const edit = (row) => router.push(router.page('blog/articles/editor/index', { params: { id: row.id } }))
async function toggleTop(row, value) {
  if (busy.has(row.id)) return
  busy.add(row.id)
  try {
    const response = await toggleArticleTop(row.id, value, row.version)
    Object.assign(row, normalizeArticle(response.data))
    ElMessage.success(value ? '文章已置顶' : '已取消置顶')
  } catch (error) {
    ElMessage.error(articleError(error))
  } finally {
    busy.delete(row.id)
  }
}
async function batch(action, selection = selected.value) {
  if (blocked.value || !can('delete')) return
  const clear = selection === null
  const title = clear ? '清空回收站' : { delete: '批量移入回收站', restore: '恢复为草稿', purge: '彻底删除' }[action]
  batchBusy.value = true
  batchProgress.value = clear ? '正在核对回收站全部文章…' : '等待确认…'
  let submitted = false
  try {
    const rows = clear
      ? await collectTrash(async (params) => (await getArticleList(params, { silentError: true })).data)
      : [...selection]
    if (!rows.length) return ElMessage.info(clear ? '回收站已经为空' : '请先选择文章')
    const subject = clear ? `整个回收站的 ${rows.length} 篇文章（包括筛选范围外的文章）`
      : rows.length === 1 ? `“${rows[0].title}”` : `选中的 ${rows.length} 篇文章`
    const message = {
      delete: `确认将${subject}移入回收站？已发布的文章将下架，可从回收站恢复为草稿。`,
      restore: `确认将${subject}恢复为草稿？`,
      purge: `将永久删除${subject}及其历史版本、评论和专栏关联，无法恢复。`,
    }[action]
    const options = {
      type: 'warning', confirmButtonText: title, cancelButtonText: '取消',
      confirmButtonClass: action === 'restore' ? '' : 'el-button--danger',
    }
    if (clear) {
      await ElMessageBox.prompt(message + '请输入“清空”确认。', title, {
        ...options, inputPattern: /^清空$/, inputErrorMessage: '请输入“清空”', inputPlaceholder: '清空',
      })
    } else await ElMessageBox.confirm(message, title, options)
    submitted = true
    const { succeeded, failed } = await runArticleBatch(rows, async (group, offset) => {
      batchProgress.value = `${title} · ${offset} / ${rows.length}`
      return (await batchArticleAction(action, group)).data.items
    })
    if (action === 'purge') {
      const ids = new Set(succeeded.map(row => String(row.id)))
      for (const view of workspace.views) {
        if (view.articleId && ids.has(String(view.articleId))) workspace.remove(view.path)
      }
    }
    if (failed.length) {
      const lines = failed.slice(0, 5).map(({ row, message }) => `《${row.title}》${message}`)
      await ElMessageBox.alert(lines.join('。'), `已处理 ${succeeded.length} 篇，失败 ${failed.length} 篇`, {
        type: 'warning', confirmButtonText: '知道了',
      })
    } else ElMessage.success(`${title}成功，共 ${succeeded.length} 篇`)
  } catch (e) {
    if (e !== 'cancel' && e !== 'close') ElMessage.error(articleError(e))
  } finally {
    if (submitted) {
      pagination.page = 1
      await loadList()
    }
    batchBusy.value = false
  }
}
async function remove(row) {
  try {
    await ElMessageBox.confirm(`将“${row.title || '未命名草稿'}”移入回收站？之后可以恢复。`, '移入回收站', {
      type: 'warning',
      confirmButtonText: '移入回收站',
      confirmButtonType: 'danger',
      cancelButtonText: '取消',
    })
  } catch {
    return
  }
  busy.add(row.id)
  try {
    await deleteArticle(row.id, row.version)
    if (articles.value.length === 1 && pagination.page > 1) pagination.page--
    await loadList()
    ElMessage.success('文章已移入回收站')
  } catch (error) {
    ElMessage.error(articleError(error))
  } finally {
    busy.delete(row.id)
  }
}
async function restore(row) {
  if (busy.has(row.id)) return
  busy.add(row.id)
  try {
    await articleAction('restore', {
      id: row.id,
      version: row.version,
      request_id: createUUID(),
    })
    if (articles.value.length === 1 && pagination.page > 1) pagination.page--
    await loadList()
    ElMessage.success('文章已恢复到草稿箱')
  } catch (error) {
    ElMessage.error(articleError(error))
  } finally {
    busy.delete(row.id)
  }
}
async function exportOne(row) {
  busy.add(row.id)
  try {
    const detail = (await getArticleDetail(row.id)).data
    saveBlob(
      new Blob([articleMarkdown(detail)], { type: 'text/markdown;charset=utf-8' }),
      articleFilename(detail),
    )
    ElMessage.success('文章已导出')
  } catch (error) {
    ElMessage.error(articleError(error, '导出失败'))
  } finally {
    busy.delete(row.id)
  }
}
async function exportSelected() {
  if (!selected.value.length || exporting.value) return
  exporting.value = true
  const rows = [...selected.value]
  try {
    const JSZip = (await import('jszip')).default,
      zip = new JSZip()
    for (const row of rows) {
      const detail = (await getArticleDetail(row.id)).data
      zip.file(articleFilename(detail), articleMarkdown(detail))
    }
    saveBlob(
      await zip.generateAsync({ type: 'blob' }),
      `articles-${new Date().toISOString().slice(0, 10)}.zip`,
    )
    ElMessage.success(`已导出 ${rows.length} 篇完整文章`)
  } catch (error) {
    ElMessage.error(articleError(error, '导出失败'))
  } finally {
    exporting.value = false
  }
}
watch(
  () => [route.query.keyword, route.query.status],
  () => {
    if (route.meta.componentPath !== 'blog/articles/index') return
    filters.title = String(route.query.keyword || '')
    filters.status = ['0', '1', '2', 'trash'].includes(route.query.status) ? route.query.status : ''
    search()
  },
)
onMounted(() => {
  mounted = true
  refresh()
})
onActivated(() => {
  if (mounted && !loading.value) loadList()
})
</script>
<style lang="scss" scoped src="./articles.scss"></style>
