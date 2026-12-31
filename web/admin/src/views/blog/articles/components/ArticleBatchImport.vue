<template>
  <el-dialog
    v-model="open"
    title="批量导入文章"
    width="760px"
    class="article-import-dialog"
    append-to-body
    align-center
    :close-on-click-modal="false"
    :close-on-press-escape="!busy"
    :show-close="!busy"
    @closed="emit('close')"
  >
    <input ref="picker" type="file" accept=".zip,application/zip" aria-label="选择 ZIP 压缩包" hidden
      @change="choose($event.target.files)" />
    <section class="batch" aria-label="ZIP 导入">
      <template v-if="!rows.length">
        <button class="drop" :class="{ dragging }" type="button" :disabled="busy"
          @dragover.prevent="dragging = true" @dragleave="dragging = false"
          @drop.prevent="choose($event.dataTransfer.files)" @click="picker.click()">
          <el-icon :class="{ 'is-loading': busy }" :size="34"><Loading v-if="busy" /><UploadFilled v-else /></el-icon>
          <strong>{{ busy ? '正在检查压缩包…' : '拖入 ZIP 或点击选择文件' }}</strong>
          <span>最多 100 篇 · 压缩包 50 MiB 以内 · 解压后不超过 100 MiB</span>
        </button>
        <p v-if="error" role="alert" class="problem">{{ error }}</p>
        <ul class="tips">
          <li>支持含子目录的 UTF-8 编码 .md 和 .markdown 文件，可直接导入本站导出的 ZIP。</li>
          <li>开头的一级标题会用作文章标题，其余文件使用文件名。每篇最多 2 MB、50 万字。</li>
          <li>请保留图片和附件的相对路径。确认导入后才会上传所选文章引用的资源。</li>
        </ul>
        <p class="hint">每篇单独存为新草稿，同名文章也会新增。现有文章和当前编辑内容保持不变。</p>
      </template>
      <template v-else>
        <div class="file">
          <el-icon :size="21"><FolderOpened /></el-icon>
          <strong :title="filename">{{ filename }}</strong>
          <span>{{ rows.length }} 篇</span>
          <el-button v-if="!busy && !started" link type="primary" @click="picker.click()">更换文件</el-button>
        </div>
        <p v-if="error" role="alert" class="problem">{{ error }}</p>
        <div class="settings" v-if="!started && candidates.length">
          <el-select v-model="categoryID" aria-label="统一分类" filterable clearable placeholder="统一分类（可选）">
            <el-option v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
          </el-select>
          <el-select v-model="tagIDs" aria-label="统一标签" multiple :multiple-limit="100" filterable clearable
            collapse-tags collapse-tags-tooltip placeholder="统一标签（可选）">
            <el-option v-for="t in tags" :key="t.id" :label="t.name" :value="t.id" />
          </el-select>
        </div>
        <div class="bar" aria-live="polite">
          <template v-if="!started">
            <el-checkbox :disabled="!candidates.length" :model-value="!!selected.length && selected.length === candidates.length"
              :indeterminate="selected.length > 0 && selected.length < candidates.length" @change="toggleAll">
              全选 {{ selected.length }}/{{ candidates.length }}
            </el-checkbox>
            <span>{{ resources.size }} 个图片或附件</span>
            <span v-if="skipped">{{ skipped }} 篇无法导入</span>
          </template>
          <span v-else-if="busy" class="progress"><el-icon class="is-loading"><Loading /></el-icon>{{ progress }}</span>
          <template v-else>
            <strong class="done">已存入草稿箱 {{ saved }} 篇</strong>
            <span v-if="failed" class="problem">失败 {{ failed }} 篇</span>
            <span v-if="rows.length > selected.length">已跳过 {{ rows.length - selected.length }} 篇</span>
          </template>
        </div>
        <ul class="files" aria-label="待导入文章">
          <li v-for="row in rows" :key="row.path" class="entry">
            <el-checkbox v-if="!started" v-model="row.selected" :disabled="row.state === 'invalid'"
              :aria-label="'选择 ' + row.path" />
            <el-icon v-else :size="18" :class="row.state">
              <CircleCheckFilled v-if="row.state === 'done'" /><WarningFilled v-else-if="row.state === 'failed'" />
              <Document v-else />
            </el-icon>
            <div class="detail">
              <el-input v-if="row.selected && !started" v-model="row.title" :aria-label="'标题 ' + row.path" />
              <strong v-else>{{ row.title || row.path }}</strong>
              <small v-if="row.title !== undefined">{{ row.path }}</small>
              <small v-if="row.error" class="problem">{{ row.error }}</small>
              <small v-if="row.selected && invalidTitle(row)" class="problem">标题应为 1 至 200 字</small>
              <small v-if="row.links?.missing.length" class="missing">找不到 {{ row.links.missing.length }} 个资源，将保留原链接 · {{ row.links.missing.slice(0, 2).join('、') }}</small>
              <details v-if="row.content && !started">
                <summary>预览正文{{ row.links.paths.length ? ' · 含 ' + row.links.paths.length + ' 个资源' : '' }}</summary>
                <pre>{{ row.content.slice(0, 600) }}{{ row.content.length > 600 ? '…' : '' }}</pre>
              </details>
            </div>
            <span class="result" :class="row.state">{{ row.selected ? labels[row.state] : '跳过' }}</span>
          </li>
        </ul>
        <p class="hint" v-if="!started">确认后只会新增草稿，同名文章也会新增。{{ ignored ? '已忽略 ' + ignored + ' 个其他文件。' : '' }}</p>
        <p class="hint" v-else-if="failed && !busy">重试只提交失败项，已成功的文章会保留。</p>
      </template>
    </section>
    <template #footer>
      <div class="buttons">
        <el-button :disabled="busy" @click="open = false">{{ started ? '完成' : '取消' }}</el-button>
        <el-button v-if="canViewDrafts && saved" :disabled="busy" :type="failed ? 'default' : 'primary'"
          @click="viewDrafts">查看草稿箱</el-button>
        <el-button v-if="rows.length && (!started || failed || busy)" type="primary"
          :loading="busy" :disabled="!selected.length || selected.some(invalidTitle)" @click="submit">
          {{ busy ? '正在导入' : started ? '重试失败项' : '导入 ' + selected.length + ' 篇草稿' }}
        </el-button>
      </div>
    </template>
  </el-dialog>
</template>
<script setup>
import { computed, ref, onMounted, onBeforeUnmount, onDeactivated } from 'vue'
import { onBeforeRouteLeave } from 'vue-router'
import { CircleCheckFilled, Document, FolderOpened, Loading, UploadFilled, WarningFilled } from '@element-plus/icons-vue'
import { importArticleDrafts, uploadArticleAsset } from '@/api/article'
import { readArticleZip } from '@/utils/article-zip'
import { prepareArticles, importArticles } from '@/utils/article-import'

defineProps({
  categories: Array,
  tags: Array,
  canViewDrafts: Boolean,
})
const emit = defineEmits(['close', 'imported', 'drafts'])
const labels = { ready: '待导入', waiting: '导入中', failed: '失败', done: '已导入' }
const open = ref(true)
const picker = ref()
const filename = ref('')
const error = ref('')
const busy = ref(false)
const dragging = ref(false)
const started = ref(false)
const ignored = ref(0)
const progress = ref('')
const rows = ref([])
const categoryID = ref('')
const tagIDs = ref([])
const candidates = computed(() => rows.value.filter(r => r.state !== 'invalid'))
const skipped = computed(() => rows.value.length - candidates.value.length)
const selected = computed(() => candidates.value.filter(r => r.selected))
const resources = computed(() => new Set(selected.value.flatMap(r => r.links.paths)))
const saved = computed(() => selected.value.filter(r => r.state === 'done').length)
const failed = computed(() => selected.value.filter(r => r.state === 'failed').length)
const invalidTitle = (row) => !row.title.trim() || Array.from(row.title.trim()).length > 200
const uploaded = new Map()
let assets
function toggleAll(checked) {
  for (const row of candidates.value) row.selected = checked
}
async function choose(files) {
  dragging.value = false
  if (busy.value || started.value || !files?.length) return
  const [file] = files
  const count = files.length
  picker.value.value = ''
  error.value = ''
  busy.value = true
  rows.value = []
  assets = undefined
  try {
    if (count !== 1) throw new Error('请一次选择一个 ZIP 压缩包')
    const archive = await readArticleZip(file)
    filename.value = file.name
    assets = archive.assets
    ignored.value = archive.ignored
    rows.value = prepareArticles(archive)
  } catch (e) {
    error.value = e.message || '无法读取压缩包，请重新选择'
  } finally {
    busy.value = false
  }
}
async function submit() {
  if (busy.value || !selected.value.length || selected.value.some(invalidTitle)) return
  const previous = saved.value
  started.value = busy.value = true
  try {
    await importArticles(selected.value, {
      assets, uploaded, categoryID: categoryID.value, tagIDs: tagIDs.value,
      progress: (value) => { progress.value = value },
      upload: async (path, bytes) => {
        const file = new File([bytes], path.split('/').at(-1))
        return (await uploadArticleAsset(file, null, { silentError: true })).data.url
      },
      save: async (items) => (await importArticleDrafts(items)).data.items,
    })
    if (saved.value > previous) emit('imported')
  } finally {
    busy.value = false
  }
}
function viewDrafts() {
  open.value = false
  emit('drafts')
}
function beforeUnload(event) {
  if (!busy.value) return
  event.preventDefault()
  event.returnValue = ''
}
onMounted(() => window.addEventListener('beforeunload', beforeUnload))
onBeforeUnmount(() => window.removeEventListener('beforeunload', beforeUnload))
onBeforeRouteLeave(to => !busy.value || to.path === '/login')
onDeactivated(() => { open.value = false })
</script>
<style scoped lang="scss">
.batch {
  display: flex;
  flex-direction: column;
  gap: 14px;
  color: #49576b;
  font-size: 13px;
}
.drop {
  display: grid;
  justify-items: center;
  gap: 10px;
  padding: 36px 16px;
  background: #f6f9ff;
  color: var(--el-color-primary);
  border: 1px dashed #a5c4f4;
  border-radius: 10px;
  cursor: pointer;
  font: inherit;
  &:hover, &.dragging { background: #eaf3ff; border-color: currentColor; }
  > * { pointer-events: none; }
  strong { font-size: 16px; }
  span { color: #596b83; }
}
.tips {
  padding-left: 20px;
  margin: 0;
  line-height: 2;
}
.hint, .bar, .entry { line-height: 1.6; }
.hint { color: #64748b; margin: 0; }
.file, .bar, .buttons, .entry {
  display: flex;
  gap: 12px;
  align-items: center;
}
.buttons {
  justify-content: flex-end;
  flex-wrap: wrap;
  .el-button { margin: 0; }
}
.bar { flex-wrap: wrap; gap: 4px 16px; }
.progress { display: flex; align-items: center; gap: 8px; overflow-wrap: anywhere; }
.file {
  padding: 12px 14px;
  background: #f3f7fd;
  border-radius: 8px;
  strong { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
}
.settings {
  display: grid;
  gap: 12px;
  grid-template-columns: 1fr 1fr;
  > * { min-width: 0; }
}
.files {
  max-height: clamp(145px, 42dvh, 440px);
  overflow: auto;
  margin: 0;
  padding: 0;
  border: 1px solid #e3e9f2;
  border-radius: 8px;
}
.entry {
  padding: 12px;
  align-items: flex-start;
  + .entry { border-top: 1px solid #ebeff5; }
  > .el-icon { margin-top: 3px; }
}
.detail {
  min-width: 0;
  flex: 1;
  overflow-wrap: anywhere;
  small, summary { display: block; margin-top: 4px; font-size: 12px; }
  small { color: #64748b; }
  summary { display: list-item; color: var(--el-color-primary); cursor: pointer; }
  pre { margin: 6px 0 0; white-space: pre-wrap; font: inherit; }
}
.result { font-size: 12px; line-height: 24px; color: #64748b; }
.done { color: #0b795b; }
.failed, .problem, .detail .problem { color: #bb3434; }
.detail .missing { color: #9c580b; }
@media (max-width: 550px) {
  .settings { grid-template-columns: 1fr; gap: 8px; }
  .entry { gap: 8px; padding: 10px; }
}
</style>
<style lang="scss">
.el-dialog.article-import-dialog {
  max-width: calc(100vw - 24px);
  border-radius: 12px;
  padding: 22px;
  @media (max-width: 550px) { padding: 14px; }
}
</style>
