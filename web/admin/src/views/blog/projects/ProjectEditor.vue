<template>
  <main ref="studio" class="project-editor" aria-label="项目专栏编辑">
    <header class="toolbar">
      <div class="identity">
        <el-button
          v-if="listPage.name !== 'Forbidden'"
          :icon="Back"
          text
          aria-label="返回专栏列表"
          title="返回专栏列表"
          @click="router.push(listPage)"
        />
        <div>
          <h1>{{ form.title || (form.id ? '项目专栏' : '新建项目专栏') }}</h1>
          <div v-if="ready" class="status" role="status">
            <strong :class="form.publicationStatus">{{ publicationLabel }}</strong>
            <span>{{ stateText }}</span>
          </div>
        </div>
      </div>
      <div v-if="ready && !readonly" class="actions">
        <template v-if="form.publicationStatus === 'published'">
          <el-button :disabled="busy" @click="submit('draft')">撤回至草稿</el-button>
          <el-button type="primary" :disabled="busy" :icon="Check" @click="submit('published')"
            >更新专栏</el-button
          >
        </template>
        <template v-else>
          <el-button :disabled="busy" @click="submit('draft')">{{
            form.publicationStatus === 'archived' ? '恢复为草稿' : '保存草稿'
          }}</el-button>
          <el-button type="primary" :disabled="busy" :icon="Promotion" @click="submit('published')"
            >发布专栏</el-button
          >
        </template>
        <el-dropdown trigger="click" :disabled="busy" @command="submit">
          <el-button :icon="MoreFilled" :disabled="busy" aria-label="更多专栏操作" />
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="archived">{{
                form.publicationStatus === 'archived' ? '保存归档修改' : '归档专栏'
              }}</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
    </header>
    <div v-if="loading" class="empty"><el-skeleton :rows="8" animated /></div>
    <el-empty v-else-if="loadError" :description="loadError">
      <el-button type="primary" @click="load">重新加载</el-button>
    </el-empty>
    <template v-else-if="ready">
      <nav aria-label="专栏工作区">
        <button
          v-for="item in tabs"
          :key="item.value"
          type="button"
          :aria-pressed="tab === item.value"
          @click="selectTab(item.value)"
        >
          <el-icon><component :is="item.icon" /></el-icon>{{ item.label }}
        </button>
        <span v-if="chapters.length > publishedCount"
          >{{ chapters.length - publishedCount }} 篇未公开文章仅后台可见</span
        >
      </nav>
      <el-alert v-if="error" :title="error" type="error" show-icon @close="error = ''">
        <el-button v-if="conflict && form.id" link type="primary" @click="reload">重新加载服务器版本</el-button>
      </el-alert>
      <div class="workspace" ref="workspace">
        <ProjectSettings
          ref="info"
          v-show="tab === 'info'"
          v-model="form"
          v-model:uploading="uploading"
          :visible-count="publishedCount"
          :unavailable="unavailable"
          :readonly="readonly || saving"
          @directory="selectTab('directory')"
        />
        <ProjectDirectory
          ref="directory"
          v-show="tab === 'directory'"
          v-model="form.stages"
          :readonly="readonly"
          :inert="saving || undefined"
          :active="tab === 'directory'"
        />
        <ProjectPreview v-if="tab === 'preview'" :form="form" :visible-count="publishedCount" />
      </div>
    </template>
  </main>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate, useRouter, useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Back, Check, EditPen, MoreFilled, Promotion, Tickets, View } from '@element-plus/icons-vue'
import { getProjectDetail, saveProject } from '@/api/project'
import { useRbacStore } from '@/store/rbac'
import { createLatestRequest } from '@/utils/latest-request'
import { projectForm, projectPayload, publicationStatuses } from './editor.js'
import ProjectDirectory from './ProjectDirectory.vue'
import ProjectPreview from './ProjectPreview.vue'
import ProjectSettings from './ProjectSettings.vue'

defineOptions({ name: 'ProjectEditor', workspaceKey: 'project-studio' })
const router = useRouter()
const route = useRoute()
const rbac = useRbacStore()
const tabs = [
  { label: '阶段目录', value: 'directory', icon: Tickets },
  { label: '专栏设置', value: 'info', icon: EditPen },
  { label: '读者预览', value: 'preview', icon: View },
]
const form = ref(projectForm())
const initial = ref('')
const tab = ref('info')
const info = ref()
const directory = ref()
const workspace = ref()
const studio = ref()
const loading = ref(false)
const loadError = ref('')
const saving = ref(false)
const uploading = ref(false)
const error = ref('')
const conflict = ref(false)
const listPage = router.page('blog/projects/index')
const ready = computed(() => !loading.value && !loadError.value && !!initial.value)
const readonly = computed(() => !rbac.hasPermission(form.value.id ? 'blog:project:update' : 'blog:project:create'))
const busy = computed(() => saving.value || uploading.value)
const dirty = computed(() => ready.value && !readonly.value && initial.value !== JSON.stringify(form.value))
const chapters = computed(() => form.value.stages.flatMap((stage) => stage.articles))
const publishedCount = computed(() => chapters.value.filter((article) => article.published).length)
const unavailable = computed(() => chapters.value.filter((article) => article.unavailable).length)
const publicationLabel = computed(
  () => publicationStatuses.find((state) => state.value === form.value.publicationStatus)?.label,
)
const stateText = computed(() => {
  if (readonly.value) return '只读'
  if (uploading.value) return '封面上传中…'
  if (saving.value) return '正在保存…'
  if (dirty.value) return '有未保存的修改'
  return form.value.id ? '已保存' : '尚未保存'
})
defineExpose({ workspaceId: computed(() => form.value.id) })

function selectTab(value) {
  tab.value = value
  workspace.value?.scrollTo({ top: 0 })
}
function apply(data, saved = false) {
  const next = projectForm(data)
  if (saved) {
    // The editor sends distinct sort orders, so the returned stages retain the submitted order.
    next.stages.forEach((stage, index) => {
      if (form.value.stages[index]) stage.key = form.value.stages[index].key
    })
  }
  form.value = next
  initial.value = JSON.stringify(form.value)
  error.value = ''
  conflict.value = false
}
const detail = createLatestRequest()
function load() {
  if (route.meta.componentPath === 'blog/projects/create/index') {
    apply({})
    return
  }
  const id = String(route.params.id || '')
  if (!/^[1-9]\d*$/.test(id)) {
    loadError.value = '专栏地址无效，请返回列表重新选择。'
    return
  }
  detail.run((signal) => getProjectDetail(id, { signal, silentError: true }), {
    start() {
      loading.value = true
      loadError.value = ''
    },
    success({ data }) {
      if (String(data?.id) !== id) throw new Error('专栏信息不完整')
      apply(data)
      tab.value = readonly.value ? 'preview' : 'directory'
    },
    failure(e) {
      loadError.value = e.message || '专栏加载失败'
    },
    finish() {
      loading.value = false
    },
  })
}

async function confirmLeave(to) {
  if (to.path === '/login' || to.path === '/403' || !sessionStorage.getItem('token')) return true
  if (busy.value) {
    ElMessage.warning('操作进行中，请稍后离开')
    return false
  }
  if (!dirty.value) return true
  return ElMessageBox.confirm('当前改动尚未保存，确定放弃吗？', '放弃编辑', {
    confirmButtonText: '放弃改动',
    cancelButtonText: '继续编辑',
    type: 'warning',
  }).then(
    () => true,
    () => false,
  )
}
async function reload() {
  if (await confirmLeave(route)) load()
}
onBeforeRouteLeave(confirmLeave)
onBeforeRouteUpdate((to) => (to.params.id === route.params.id ? true : confirmLeave(to)))

function beforeUnload(event) {
  if (dirty.value || busy.value) {
    event.preventDefault()
    event.returnValue = ''
  }
}
function shortcut(event) {
  if (studio.value?.closest('[inert]') || !(event.ctrlKey || event.metaKey) || event.key.toLowerCase() !== 's')
    return
  event.preventDefault()
  if (!document.querySelector('.el-overlay-message-box')) submit(form.value.publicationStatus)
}
onMounted(() => {
  load()
  window.addEventListener('beforeunload', beforeUnload)
  window.addEventListener('keydown', shortcut)
})
onBeforeUnmount(() => {
  detail.cancel()
  window.removeEventListener('beforeunload', beforeUnload)
  window.removeEventListener('keydown', shortcut)
})

async function validate() {
  if (!(await info.value.validate())) {
    selectTab('info')
    info.value.focusError()
    return false
  }
  const index = form.value.stages.findIndex(
    (stage) => !stage.title.trim() || stage.articles.some((a) => a.unavailable),
  )
  if (index < 0) return true
  const stage = form.value.stages[index]
  selectTab('directory')
  error.value =
    `第 ${index + 1} 阶段` + (stage.title.trim() ? '含失效文章，请先解除关联' : '缺少标题，请填写或删除该阶段')
  directory.value.focusStage(stage.key)
  return false
}

async function confirmPublication(target) {
  const wasPublic = form.value.publicationStatus === 'published'
  const publish = target === 'published'
  const archive = target === 'archived' && form.value.publicationStatus !== 'archived'
  if (!archive && publish === wasPublic && (!publish || publishedCount.value)) return
  const message = !publish
    ? '当前改动会一起保存。专栏将不再公开，原文的发布状态不受影响。'
    : publishedCount.value
      ? `读者将看到 ${publishedCount.value} 篇已发布文章，未公开文章会自动隐藏。`
      : '当前目录没有已发布文章。读者只能看到专栏介绍和阶段信息。'
  const title = archive ? '归档专栏' : publish ? '发布专栏' : '撤回至草稿'
  await ElMessageBox.confirm(message, title, {
    type: 'warning',
    confirmButtonText: title,
    cancelButtonText: '继续编辑',
  })
}

async function submit(target) {
  if (!ready.value || busy.value || readonly.value) return
  error.value = ''
  conflict.value = false
  if (!(await validate()) || busy.value) return
  saving.value = true
  const creating = !form.value.id
  try {
    await confirmPublication(target)
    const { data } = await saveProject({ ...projectPayload(form.value), publicationStatus: target })
    apply(data, true)
    ElMessage.success(target === 'published' ? '专栏已发布' : target === 'archived' ? '专栏已归档' : '草稿已保存')
    if (creating) {
      const editor = router.page('blog/projects/editor/index', { params: { id: data.id } })
      saving.value = false
      if (editor.name !== 'Forbidden') await router.replace(editor)
      else if (listPage.name !== 'Forbidden') await router.replace(listPage)
    }
  } catch (e) {
    if (e !== 'cancel' && e !== 'close') {
      conflict.value = e.response?.status === 409
      error.value = e.message || '专栏保存失败，请重试'
    }
  } finally {
    saving.value = false
  }
}
</script>

<style scoped lang="scss">
.project-editor {
  --line: #e2e8f0;
  --gutter: clamp(16px, 2vw, 32px);
  height: 100%;
  display: flex;
  flex-direction: column;
  color: #243850;
  background: #f4f6fa;
}
.toolbar,
.identity,
.actions,
nav,
nav button,
.status {
  display: flex;
  align-items: center;
  gap: 10px;
}
.toolbar,
nav {
  background: #fff;
  flex: none;
  padding-inline: var(--gutter);
}
.toolbar {
  justify-content: space-between;
  padding-block: 18px 10px;
}
.identity,
.identity > div {
  min-width: 0;
}
.identity .el-button {
  font-size: 18px;
  padding-inline: 8px;
  margin-left: -8px;
}
h1 {
  font-size: 19px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.status {
  margin-top: 6px;
  font-size: 12px;
  color: #6c798b;
}
.status strong {
  display: flex;
  align-items: center;
  gap: 5px;
  font-weight: 500;
  color: #926119;
}
.status strong::before {
  content: '';
  width: 6px;
  height: 6px;
  background: currentColor;
  border-radius: 50%;
}
.status .published {
  color: #087357;
}
.status .archived {
  color: #6c798b;
}
.actions {
  flex: none;
}
.actions :deep(.el-button) {
  border-radius: 7px;
  margin: 0;
  height: 36px;
}
.actions :deep(.el-button--primary) {
  background: #336ee2;
  border-color: #336ee2;
}
.actions :deep(.el-button--primary:disabled) {
  opacity: 0.6;
}
nav {
  gap: 24px;
  border-bottom: 1px solid var(--line);
}
nav button {
  min-height: 44px;
  gap: 7px;
  border: 0;
  border-bottom: 2px solid transparent;
  background: none;
  font: inherit;
  color: #56677e;
  cursor: pointer;
}
nav button[aria-pressed='true'] {
  color: #245ec6;
  border-color: #3972ed;
  font-weight: 600;
}
nav span {
  margin-left: auto;
  font-size: 12px;
  color: #6a7383;
}
.workspace {
  flex: 1;
  min-height: 0;
  overflow: auto;
  padding: 22px var(--gutter) 38px;
}
.workspace > * {
  max-width: 1500px;
  margin-inline: auto;
}
.workspace > article {
  max-width: 1150px;
  background: #fff;
  padding: clamp(18px, 4vw, 56px);
  border-radius: 12px;
}
.empty {
  padding: 36px;
}
@media (max-width: 780px) {
  nav span {
    display: none;
  }
  .toolbar {
    align-items: stretch;
    flex-direction: column;
    padding-block: 12px 3px;
  }
  .actions {
    justify-content: flex-end;
  }
  .actions :deep(.el-button) {
    padding-inline: 12px;
  }
  .workspace {
    padding-top: 14px;
  }
  nav {
    gap: 16px;
  }
  nav button {
    font-size: 13px;
    gap: 4px;
  }
  h1 {
    font-size: 17px;
  }
}
</style>
