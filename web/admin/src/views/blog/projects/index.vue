<template>
  <AdminListPage
    title="项目专栏"
    preference-key="projects"
    :columns="columns"
    :filter-model="filters"
    :loading="loading"
    :error="loadError"
    v-model:current-page="pagination.page"
    v-model:page-size="pagination.size"
    :total="pagination.total"
    :page-sizes="[10, 20, 50]"
    @search="search"
    @reset="reset"
    @refresh="loadList"
    @page-change="loadList"
  >
    <template #filters>
      <el-form-item label="关键词">
        <el-input v-model="filters.keyword" clearable placeholder="搜索专栏" />
      </el-form-item>
      <el-form-item label="项目状态">
        <el-select v-model="filters.status" clearable placeholder="全部状态">
          <el-option v-for="item in projectStatuses" :key="item" :label="item" :value="item" />
        </el-select>
      </el-form-item>
      <el-form-item label="排列顺序">
        <el-select v-model="filters.sort">
          <el-option label="精选与排序值" value="default" />
          <el-option label="最近更新" value="latest" />
          <el-option label="最早更新" value="oldest" />
        </el-select>
      </el-form-item>
    </template>
    <template #advanced>
      <el-form-item label="项目分类">
        <el-input v-model="filters.category" clearable maxlength="50" placeholder="完整分类名" />
      </el-form-item>
      <el-form-item label="技术标签">
        <el-input v-model="filters.tag" clearable maxlength="50" placeholder="完整标签名" />
      </el-form-item>
    </template>
    <template #actions>
      <el-button
        v-if="can('create')"
        type="primary"
        :icon="Plus"
        :disabled="busy || !canCreatePage"
        @click="router.push(router.page('blog/projects/create/index'))"
      >
        新建专栏
      </el-button>
    </template>
    <template #tabs>
      <div class="publication-tabs" role="group" aria-label="发布状态">
        <button
          v-for="tab in tabs"
          :key="tab.value"
          type="button"
          :aria-pressed="publication === tab.value"
          @click="filterPublication(tab.value)"
        >
          {{ tab.label }}
        </button>
      </div>
    </template>
    <template #notice v-if="!canEditPage || (can('create') && !canCreatePage)">
      缺少{{ !canEditPage ? '专栏编辑' : '新建专栏' }}页面访问权限，请联系管理员分配菜单。
    </template>
    <template #default="{ tableHeight, tableProps }">
      <AdminDataTable
        v-bind="tableProps"
        :data="projects"
        :max-height="tableHeight"
        row-key="id"
        :empty-text="loadError ? '专栏加载失败，请重试' : '暂无匹配专栏，可调整筛选条件或新建专栏'"
      >
        <template #content="{ row }">
          <div class="project-cell">
            <div class="project-cover">
              <el-image v-if="coverAddress(row.cover)" :src="coverAddress(row.cover)" fit="cover" alt="">
                <template #error
                  ><el-icon><Collection /></el-icon
                ></template>
              </el-image>
              <el-icon v-else><Collection /></el-icon>
            </div>
            <div class="project-copy">
              <div class="title-line">
                <el-icon v-if="row.featured" aria-label="精选" title="精选"><StarFilled /></el-icon>
                <button type="button" :disabled="busy || !canEditPage" @click="openProject(row)">
                  {{ row.title }}
                </button>
              </div>
              <p>{{ row.category }} · {{ row.author?.name || '未署名' }} · /{{ row.slug }}</p>
            </div>
          </div>
        </template>
        <template #directory="{ row }">{{ row.stageCount }} 阶段 · {{ row.articleCount }} 篇</template>
        <template #progress="{ row }">
          <div class="progress-label">
            <span>{{ row.status }}</span
            >{{ row.progress }}%
          </div>
          <el-progress :percentage="Number(row.progress)" :stroke-width="5" :show-text="false" />
        </template>
        <template #publicationStatus="{ row }">
          <el-tag :type="publicationByValue[row.publicationStatus]?.type" size="small">
            {{ publicationByValue[row.publicationStatus]?.label || '未知状态' }}
          </el-tag>
        </template>
        <template #updatedAt="{ row }">{{ formatDate(row.updatedAt) }}</template>
        <template #actions="{ row }">
          <AdminRowActions>
            <AdminRowAction
              :action="can('update') ? 'edit' : 'view'"
              :disabled="busy || !canEditPage"
              @click="openProject(row)"
            />
            <AdminRowAction
              v-if="can('delete')"
              action="delete"
              :loading="deleting === row.id"
              :disabled="busy"
              @click="remove(row)"
            />
          </AdminRowActions>
        </template>
      </AdminDataTable>
    </template>
  </AdminListPage>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Collection, Plus, StarFilled } from '@element-plus/icons-vue'
import AdminListPage from '@/components/admin/AdminListPage.vue'
import AdminDataTable from '@/components/admin/AdminDataTable.vue'
import AdminRowAction from '@/components/admin/AdminRowAction.vue'
import AdminRowActions from '@/components/admin/AdminRowActions.vue'
import { useAdminList } from '@/composables/useAdminList'
import { useRbacStore } from '@/store/rbac'
import { deleteProject, getProjectList } from '@/api/project'
import { coverAddress, projectStatuses, publicationStatuses } from './editor.js'

defineOptions({ name: 'ProjectList' })

const columns = [
  { key: 'content', label: '专栏', minWidth: 290 },
  { key: 'directory', label: '目录', width: 138 },
  { key: 'progress', label: '项目进度', width: 134 },
  { key: 'publicationStatus', label: '发布状态', width: 102 },
  { key: 'sortOrder', prop: 'sortOrder', label: '排序值', width: 88 },
  { key: 'updatedAt', label: '更新时间', width: 126 },
  { key: 'actions', label: '操作', width: 116, fixed: 'right', utility: true },
]
const publicationByValue = Object.fromEntries(publicationStatuses.map((tab) => [tab.value, tab]))
const tabs = [{ value: '', label: '全部专栏' }, ...publicationStatuses]
const rbac = useRbacStore()
const router = useRouter()
const can = (action) => rbac.hasPermission(`blog:project:${action}`)
const canEditPage = computed(() => router.page('blog/projects/editor/index').name !== 'Forbidden')
const canCreatePage = computed(() => router.page('blog/projects/create/index').name !== 'Forbidden')
const projects = ref([])
const initialFilters = { keyword: '', category: '', tag: '', status: '', sort: 'default' }
const filters = reactive({ ...initialFilters })
const appliedFilters = reactive({ ...initialFilters })
const publication = ref('')
const pagination = reactive({ page: 1, size: 10, total: 0 })
const { loading, loadError, loadList } = useAdminList({
  fetcher: getProjectList,
  rows: projects,
  pagination,
  params: () => ({
    page: pagination.page,
    pageSize: pagination.size,
    keyword: appliedFilters.keyword.trim() || undefined,
    category: appliedFilters.category.trim() || undefined,
    tag: appliedFilters.tag.trim() || undefined,
    publicationStatus: publication.value || undefined,
    status: appliedFilters.status || undefined,
    sort: appliedFilters.sort === 'default' ? undefined : appliedFilters.sort,
  }),
  selectRows: (data) => (Array.isArray(data.items) ? data.items : []),
  errorMessage: '专栏加载失败，请重试',
})

function filterPublication(value) {
  publication.value = value
  pagination.page = 1
  loadList()
}
function search() {
  Object.assign(appliedFilters, filters)
  filterPublication(publication.value)
}
function reset() {
  Object.assign(filters, initialFilters)
  publication.value = ''
  search()
}
const formatDate = (value) => (value ? new Date(value).toLocaleDateString('zh-CN').replaceAll('/', '-') : '—')
const deleting = ref(null)
const busy = computed(() => deleting.value !== null)

function openProject(row) {
  router.push(router.page('blog/projects/editor/index', { params: { id: row.id } }))
}

async function remove(row) {
  if (busy.value) return
  deleting.value = row.id
  try {
    await ElMessageBox.confirm(
      `确定删除「${row.title}」及全部阶段？关联的 ${row.articleCount} 篇原文会保留。`,
      '删除专栏',
      { type: 'warning', confirmButtonText: '确认删除', confirmButtonType: 'danger', cancelButtonText: '取消' },
    )
    await deleteProject(row.id, row.version)
    if (projects.value.length === 1 && pagination.page > 1) pagination.page--
    ElMessage.success('专栏已删除')
    loadList()
  } catch (error) {
    if (error !== 'cancel' && error !== 'close') ElMessage.error(error.message || '删除失败')
  } finally {
    deleting.value = null
  }
}

onMounted(loadList)
</script>

<style scoped lang="scss">
.publication-tabs,
.project-cell,
.title-line,
.progress-label {
  display: flex;
  align-items: center;
}
.publication-tabs {
  flex-wrap: wrap;
  gap: 6px;
  padding-bottom: 10px;
}
.publication-tabs button,
.title-line button {
  border: 0;
  font: inherit;
  cursor: pointer;
  color: inherit;
  background: transparent;
}
.publication-tabs button {
  padding: 8px 12px;
  border-radius: 6px;
  color: #606266;
}
.publication-tabs button[aria-pressed='true'] {
  color: #176ab8;
  background: #ecf5ff;
  font-weight: 600;
}
.project-cell {
  gap: 14px;
}
.project-cover,
.project-cover :deep(.el-image) {
  width: 68px;
  height: 48px;
  flex: none;
  display: grid;
  place-items: center;
  border-radius: 6px;
  color: #508ec4;
  background: #eef5fa;
  font-size: 22px;
}
.project-copy {
  min-width: 0;
}
.title-line {
  gap: 5px;
}
.title-line .el-icon {
  color: #df9514;
  font-size: 16px;
  flex: none;
}
.title-line button,
.project-copy p {
  text-overflow: ellipsis;
  overflow: hidden;
  white-space: nowrap;
}
.title-line button {
  font-weight: 600;
}
.title-line button:hover {
  color: #176ab8;
}
.project-copy p,
.progress-label {
  color: #606a78;
  font-size: 12px;
}
.project-copy p {
  margin-top: 3px;
}
.progress-label {
  justify-content: space-between;
  margin-bottom: 5px;
}
</style>
