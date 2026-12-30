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
      <el-form-item label="专栏名称">
        <el-input v-model="filters.keyword" clearable placeholder="搜索标题、简介或标签" />
      </el-form-item>
      <el-form-item label="发布状态">
        <el-select v-model="filters.status" clearable placeholder="全部状态">
          <el-option v-for="item in publicationStatuses" :key="item.value" :label="item.label" :value="item.value" />
        </el-select>
      </el-form-item>
    </template>
    <template #actions>
      <el-button v-if="can('create')" type="primary" :icon="Plus" @click="openCreate">新建专栏</el-button>
    </template>
    <template #default="{ tableHeight, tableProps }">
      <AdminDataTable v-bind="tableProps" :data="projects" :max-height="tableHeight" row-key="id" class="project-admin-table">
        <template #content="{ row }">
          <div class="project-cell">
            <el-image v-if="row.cover" :src="row.cover" fit="cover" class="project-cover" preview-teleported />
            <div v-else class="project-cover project-cover--empty"><el-icon><Collection /></el-icon></div>
            <div class="project-copy">
              <button class="project-title" type="button" @click="openEdit(row)">{{ row.title }}</button>
              <p>{{ row.summary || '暂无简介' }}</p>
              <small>/{{ row.slug }}</small>
            </div>
          </div>
        </template>
        <template #progress="{ row }">
          <div class="progress-cell"><el-progress :percentage="Number(row.progress || 0)" :stroke-width="6" :show-text="false" /><span>{{ row.progress || 0 }}%</span></div>
        </template>
        <template #publicationStatus="{ row }">
          <el-tag :type="publicationTag(row.publicationStatus)" size="small">{{ publicationLabel(row.publicationStatus) }}</el-tag>
        </template>
        <template #updatedAt="{ row }">{{ formatDate(row.updatedAt) }}</template>
        <template #actions="{ row }">
          <AdminRowActions>
            <AdminRowAction action="edit" :disabled="!can('update')" @click="openEdit(row)" />
            <AdminRowAction action="delete" :disabled="!can('delete')" @click="remove(row)" />
          </AdminRowActions>
        </template>
      </AdminDataTable>
    </template>
  </AdminListPage>

  <el-drawer v-model="editorOpen" :title="editing ? '编辑项目专栏' : '创建项目专栏'" size="min(920px, 96vw)" destroy-on-close :close-on-click-modal="false">
    <div class="project-editor-layout">
      <el-form ref="formRef" :model="form" :rules="rules" label-position="top" class="project-editor-form">
        <section class="editor-section">
          <div class="editor-section-heading"><div><strong>专栏信息</strong><span>先确定专栏主题，再将文章分成连续的阶段。</span></div></div>
          <div class="editor-grid editor-grid--two">
            <el-form-item label="专栏标题" prop="title"><el-input v-model="form.title" maxlength="80" show-word-limit placeholder="例如：产品思维实践手册" /></el-form-item>
            <el-form-item label="URL 标识" prop="slug"><el-input v-model="form.slug" maxlength="120" placeholder="product-thinking-handbook" /></el-form-item>
          </div>
          <el-form-item label="封面图地址" prop="cover"><el-input v-model="form.cover" placeholder="填写图片 URL，推荐 16:9 横图" /></el-form-item>
          <div class="editor-grid editor-grid--three">
            <el-form-item label="内容分类"><el-input v-model="form.category" placeholder="技术专题" /></el-form-item>
            <el-form-item label="项目状态"><el-select v-model="form.status" class="full-width"><el-option v-for="item in projectStatuses" :key="item" :label="item" :value="item" /></el-select></el-form-item>
            <el-form-item label="发布状态"><el-select v-model="form.publicationStatus" class="full-width"><el-option v-for="item in publicationStatuses" :key="item.value" :label="item.label" :value="item.value" /></el-select></el-form-item>
          </div>
          <div class="editor-grid editor-grid--two">
            <el-form-item label="作者名称"><el-input v-model="form.authorName" placeholder="留空使用当前管理员" /></el-form-item>
            <el-form-item label="完成进度"><el-slider v-model="form.progress" :max="100" show-input /></el-form-item>
          </div>
          <el-form-item label="专栏简介" prop="summary"><el-input v-model="form.summary" type="textarea" :rows="3" maxlength="240" show-word-limit placeholder="在卡片和详情页中显示的一句话介绍" /></el-form-item>
          <el-form-item label="专栏说明"><el-input v-model="form.description" type="textarea" :rows="5" maxlength="2000" show-word-limit placeholder="描述专栏的阅读价值、适合人群和内容边界" /></el-form-item>
          <div class="editor-inline-options"><el-checkbox v-model="form.featured">设为精选专栏</el-checkbox><el-input-tag v-model="form.tags" draggable placeholder="输入标签后回车" /></div>
        </section>

        <section class="editor-section">
          <div class="editor-section-heading"><div><strong>专栏目录</strong><span>按阶段组织文章，读者会沿着这里连续阅读。</span></div><el-button type="primary" plain :icon="Plus" @click="addStage">新增阶段</el-button></div>
          <div class="stage-editor-list">
            <el-card v-for="(stage, index) in form.stages" :key="stage.key" shadow="never" class="stage-editor-card">
              <template #header><div class="stage-editor-heading"><span>阶段 {{ String(index + 1).padStart(2, '0') }}</span><el-button link type="danger" @click="removeStage(index)">删除阶段</el-button></div></template>
              <div class="editor-grid editor-grid--two"><el-form-item label="阶段标题"><el-input v-model="stage.title" placeholder="例如：从问题出发" /></el-form-item><el-form-item label="阶段说明"><el-input v-model="stage.description" placeholder="一句话说明这一阶段解决什么问题" /></el-form-item></div>
              <el-form-item label="包含文章"><el-select v-model="stage.articleIds" multiple filterable collapse-tags :max-collapse-tags="3" class="full-width" placeholder="搜索并选择已发布文章"><el-option v-for="article in articleOptions" :key="article.id" :label="article.title" :value="String(article.id)" /></el-select></el-form-item>
            </el-card>
            <el-empty v-if="!form.stages.length" description="还没有阶段，点击右上角新增阶段" :image-size="80" />
          </div>
        </section>
      </el-form>

      <aside class="project-preview-panel">
        <div class="preview-heading"><span>读者看到的卡片</span><small>实时预览</small></div>
        <article class="project-preview-card">
          <div class="preview-cover" :style="previewCoverStyle"><span v-if="!form.cover">项目专栏</span></div>
          <div class="preview-body"><div class="preview-meta"><span>{{ form.category || '技术专题' }}</span><b>{{ articleTotal }} 篇文章</b></div><h2>{{ form.title || '专栏标题' }}</h2><p>{{ form.summary || '专栏简介会显示在这里。' }}</p><div class="preview-author"><span>{{ form.authorName || '当前作者' }}</span><i />{{ form.status || '规划中' }}</div></div>
        </article>
        <div class="preview-note"><strong>发布前检查</strong><span>至少添加一个阶段并绑定文章，发布后才会出现在博客前台。</span></div>
      </aside>
    </div>
    <template #footer><div class="drawer-footer"><el-button @click="editorOpen = false">取消</el-button><el-button type="primary" :loading="saving" @click="submit">保存专栏</el-button></div></template>
  </el-drawer>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Collection, Plus } from '@element-plus/icons-vue'
import AdminListPage from '@/components/admin/AdminListPage.vue'
import AdminDataTable from '@/components/admin/AdminDataTable.vue'
import AdminRowAction from '@/components/admin/AdminRowAction.vue'
import AdminRowActions from '@/components/admin/AdminRowActions.vue'
import { useAdminList } from '@/composables/useAdminList'
import { useRbacStore } from '@/store/rbac'
import { getArticleList } from '@/api/article'
import { deleteProject, getProjectDetail, getProjectList, saveProject } from '@/api/project'

defineOptions({ name: 'ProjectList' })

const columns = [
  { key: 'content', label: '专栏内容', minWidth: '360' },
  { key: 'progress', label: '进度', width: '150' },
  { key: 'publicationStatus', label: '发布状态', width: '110' },
  { key: 'updatedAt', label: '更新时间', width: '130' },
  { key: 'actions', label: '操作', width: '100', fixed: 'right', utility: true },
]
const publicationStatuses = [
  { value: 'draft', label: '草稿' },
  { value: 'published', label: '已发布' },
  { value: 'archived', label: '已归档' },
]
const projectStatuses = ['规划中', '进行中', '已完成']
const rbac = useRbacStore()
const can = action => rbac.hasPermission(`blog:project:${action}`)
const projects = ref([])
const filters = reactive({ keyword: '', status: '' })
const appliedFilters = reactive({ ...filters })
const pagination = reactive({ page: 1, size: 10, total: 0 })
const { loading, loadError, loadList } = useAdminList({
  fetcher: getProjectList,
  rows: projects,
  pagination,
  params: () => ({ page: pagination.page, pageSize: pagination.size, keyword: appliedFilters.keyword.trim() || undefined, status: appliedFilters.status || undefined }),
  selectRows: data => Array.isArray(data.items) ? data.items : [],
  errorMessage: '专栏加载失败，请重试',
})
const search = () => { Object.assign(appliedFilters, filters); pagination.page = 1; loadList() }
const reset = () => { Object.assign(filters, { keyword: '', status: '' }); search() }
const formatDate = value => value ? new Date(value).toLocaleDateString('zh-CN').replaceAll('/', '-') : '—'
const publicationLabel = value => publicationStatuses.find(item => item.value === value)?.label || '草稿'
const publicationTag = value => ({ published: 'success', archived: 'info', draft: 'warning' })[value] || 'warning'

const editorOpen = ref(false)
const editing = ref(false)
const saving = ref(false)
const formRef = ref()
const articleOptions = ref([])
let stageKey = 0
const emptyForm = () => ({ id: '', title: '', slug: '', cover: '', summary: '', description: '', category: '技术专题', status: '规划中', progress: 0, tags: [], featured: false, publicationStatus: 'draft', authorName: '', stages: [] })
const form = reactive(emptyForm())
const rules = {
  title: [{ required: true, message: '请输入专栏标题', trigger: 'blur' }],
  slug: [{ required: true, message: '请输入 URL 标识', trigger: 'blur' }, { pattern: /^[a-zA-Z0-9][a-zA-Z0-9._~-]*$/, message: '只能使用字母、数字、点、下划线、连字符和波浪线', trigger: 'blur' }],
  summary: [{ required: true, message: '请输入专栏简介', trigger: 'blur' }],
}
const articleTotal = computed(() => form.stages.reduce((count, stage) => count + stage.articleIds.length, 0))
const previewCoverStyle = computed(() => form.cover ? { backgroundImage: `url(${JSON.stringify(form.cover)})` } : {})
const stage = value => ({ key: ++stageKey, title: value?.title || '', description: value?.description || '', articleIds: (value?.articles || []).map(article => String(article.id)) })
const resetForm = () => Object.assign(form, emptyForm())
const addStage = () => form.stages.push(stage())
const removeStage = index => form.stages.splice(index, 1)
const loadArticleOptions = async () => {
  try {
    const response = await getArticleList({ page: 1, pageSize: 100, status: 1 }, { silentError: true })
    articleOptions.value = response.data?.items || []
  } catch { articleOptions.value = [] }
}
const openCreate = async () => {
  resetForm(); addStage(); editing.value = false; editorOpen.value = true; await loadArticleOptions()
}
const openEdit = async row => {
  try {
    const response = await getProjectDetail(row.id, { silentError: true })
    resetForm()
    Object.assign(form, response.data, { id: String(response.data.id), tags: response.data.tags || [], stages: (response.data.stages || []).map(stage) })
    editing.value = true; editorOpen.value = true; await loadArticleOptions()
  } catch (error) { ElMessage.error(error.message || '专栏详情加载失败') }
}
const submit = async () => {
  if (!formRef.value) return
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return
  saving.value = true
  try { await saveProject(form); ElMessage.success('专栏已保存'); editorOpen.value = false; loadList() } catch (error) { ElMessage.error(error.message || '专栏保存失败') } finally { saving.value = false }
}
const remove = async row => {
  try {
    await ElMessageBox.confirm(`删除“${row.title}”后，阶段和文章关系也会一并移除，确定继续吗？`, '删除项目专栏', { type: 'warning', confirmButtonText: '确认删除', cancelButtonText: '取消' })
    await deleteProject(row.id); ElMessage.success('专栏已删除'); loadList()
  } catch (error) { if (error !== 'cancel' && error !== 'close') ElMessage.error(error.message || '删除失败') }
}
onMounted(() => { loadList(); loadArticleOptions() })
</script>

<style lang="scss" scoped>
.project-cell { display: flex; align-items: center; gap: 12px; min-width: 0; }
.project-cover { width: 78px; height: 52px; flex: 0 0 auto; border-radius: 6px; background: linear-gradient(135deg, #dcecff, #eff6ff 48%, #d8e8fb); }
.project-cover--empty { display: grid; place-items: center; color: #5c9de8; font-size: 22px; }
.project-copy { min-width: 0; }
.project-title { display: block; max-width: 100%; border: 0; padding: 0; overflow: hidden; background: transparent; color: #1f2937; font-weight: 600; text-align: left; text-overflow: ellipsis; white-space: nowrap; cursor: pointer; }
.project-title:hover { color: #409eff; }
.project-copy p, .project-copy small { display: block; margin: 4px 0 0; overflow: hidden; color: #909399; font-size: 12px; text-overflow: ellipsis; white-space: nowrap; }
.project-copy small { color: #b1b5bd; }
.progress-cell { display: flex; align-items: center; gap: 9px; }
.progress-cell :deep(.el-progress) { width: 82px; }
.progress-cell span { color: #606266; font-size: 12px; }
.project-editor-layout { display: grid; grid-template-columns: minmax(0, 1fr) 270px; gap: 24px; }
.project-editor-form { min-width: 0; }
.editor-section { border: 1px solid #ebeef5; border-radius: 10px; padding: 20px; margin-bottom: 16px; }
.editor-section-heading { display: flex; align-items: center; justify-content: space-between; gap: 16px; margin-bottom: 20px; }
.editor-section-heading strong { display: block; color: #1f2937; font-size: 16px; }
.editor-section-heading span { display: block; margin-top: 4px; color: #909399; font-size: 12px; }
.editor-grid { display: grid; gap: 0 16px; }
.editor-grid--two { grid-template-columns: repeat(2, minmax(0, 1fr)); }
.editor-grid--three { grid-template-columns: repeat(3, minmax(0, 1fr)); }
.full-width { width: 100%; }
.editor-inline-options { display: flex; align-items: center; gap: 20px; }
.editor-inline-options :deep(.el-input-tag) { flex: 1; }
.stage-editor-list { display: grid; gap: 12px; }
.stage-editor-card { border-color: #e7edf4; }
.stage-editor-heading { display: flex; align-items: center; justify-content: space-between; color: #405b72; font-size: 13px; font-weight: 600; }
.project-preview-panel { position: sticky; top: 0; align-self: start; border: 1px solid #e6edf5; border-radius: 10px; background: #f7fbff; padding: 16px; }
.preview-heading { display: flex; align-items: baseline; justify-content: space-between; margin-bottom: 14px; color: #27394a; font-size: 14px; font-weight: 650; }
.preview-heading small { color: #8aa2b8; font-size: 11px; font-weight: 400; }
.project-preview-card { overflow: hidden; border: 1px solid #e1eaf2; border-radius: 10px; background: #fff; box-shadow: 0 8px 24px rgb(45 93 133 / 8%); }
.preview-cover { display: grid; place-items: center; height: 130px; background: linear-gradient(135deg, #d9eafe, #f2f8ff 54%, #c9e2ff); background-position: center; background-size: cover; color: #5791c7; font-size: 13px; }
.preview-body { padding: 16px; }
.preview-meta, .preview-author { display: flex; align-items: center; gap: 8px; color: #7b91a5; font-size: 11px; }
.preview-meta b { margin-left: auto; color: #5187b8; font-weight: 500; }
.preview-body h2 { margin: 12px 0 8px; color: #27394a; font-size: 18px; line-height: 1.35; }
.preview-body p { display: -webkit-box; min-height: 38px; margin: 0 0 16px; overflow: hidden; color: #71869a; font-size: 12px; line-height: 1.6; -webkit-box-orient: vertical; -webkit-line-clamp: 2; }
.preview-author i { width: 3px; height: 3px; border-radius: 50%; background: #79b5e9; }
.preview-note { display: grid; gap: 6px; margin-top: 18px; border-radius: 8px; background: #edf6ff; padding: 12px; color: #66839d; font-size: 11px; line-height: 1.6; }
.preview-note strong { color: #3975ae; font-size: 12px; }
.drawer-footer { display: flex; justify-content: flex-end; gap: 10px; }
@media (max-width: 780px) { .project-editor-layout { grid-template-columns: 1fr; } .project-preview-panel { position: static; order: -1; } .editor-grid--three { grid-template-columns: 1fr; } }
@media (max-width: 560px) { .editor-grid--two { grid-template-columns: 1fr; } .editor-inline-options { align-items: stretch; flex-direction: column; gap: 10px; } }
</style>
