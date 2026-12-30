<template>
  <div class="settings-grid">
    <section>
      <h2>专栏信息</h2>
      <el-form ref="info" label-position="top" :model="form" :rules="rules" :disabled="readonly" @submit.prevent>
        <div class="field-grid">
          <el-form-item label="专栏标题" prop="title">
            <el-input v-model="form.title" maxlength="200" placeholder="输入专栏名称" />
          </el-form-item>
          <el-form-item label="访问路径" prop="slug">
            <el-input v-model="form.slug" maxlength="200" placeholder="my-project">
              <template #prepend>/projects/</template>
            </el-input>
          </el-form-item>
        </div>
        <el-form-item label="专栏简介" prop="summary">
          <el-input
            v-model="form.summary"
            type="textarea"
            :rows="2"
            maxlength="240"
            show-word-limit
            placeholder="一句话介绍这个项目和读者可以学到的内容"
          />
        </el-form-item>
        <div class="field-grid thirds">
          <el-form-item label="项目分类" prop="category">
            <el-select
              v-model="form.category"
              filterable
              allow-create
              default-first-option
              placeholder="输入或选择分类"
            >
              <el-option v-for="name in categories" :key="name" :value="name" :label="name" />
            </el-select>
          </el-form-item>
          <el-form-item label="项目状态">
            <el-select v-model="form.status">
              <el-option v-for="status in projectStatuses" :key="status" :label="status" :value="status" />
            </el-select>
          </el-form-item>
          <el-form-item label="作者署名">
            <el-input v-model="form.authorName" maxlength="100" placeholder="留空不显示署名" clearable />
          </el-form-item>
        </div>
        <div class="field-grid">
          <el-form-item label="技术标签" prop="tags">
            <el-input-tag v-model="form.tags" :max="32" maxlength="50" draggable placeholder="输入标签后回车" />
          </el-form-item>
          <el-form-item label="项目进度">
            <el-slider
              v-model="form.progress"
              :max="100"
              show-input
              :show-input-controls="false"
              :format-tooltip="(value) => value + '%'"
              aria-label="项目进度百分比"
            />
          </el-form-item>
        </div>
        <el-form-item label="专栏说明">
          <el-input
            v-model="form.description"
            type="textarea"
            :rows="3"
            maxlength="2000"
            show-word-limit
            placeholder="项目背景、目标和成果，可分段填写"
          />
        </el-form-item>
        <el-form-item label="封面图" prop="cover">
          <div class="cover">
            <el-input
              v-model="form.cover"
              :disabled="uploading"
              clearable
              maxlength="2048"
              placeholder="站内路径或 HTTP(S) 地址"
            />
            <template v-if="canUpload">
              <input
                ref="fileInput"
                hidden
                type="file"
                accept=".jpg,.jpeg,.png,.gif,.webp,.ico"
                @change="uploadCover"
              />
              <el-button :icon="Upload" :loading="uploading" @click="fileInput.click()">上传封面</el-button>
            </template>
          </div>
          <span v-if="canUpload" class="notice">上传后图片即存入公共文件库，取消编辑也会保留。</span>
        </el-form-item>
        <div class="field-grid">
          <el-form-item label="在线演示" prop="demoUrl">
            <el-input v-model="form.demoUrl" maxlength="2048" placeholder="https://" clearable />
          </el-form-item>
          <el-form-item label="代码仓库" prop="repoUrl">
            <el-input v-model="form.repoUrl" maxlength="2048" placeholder="https://" clearable />
          </el-form-item>
        </div>
        <div class="ordering">
          <el-checkbox v-model="form.featured">设为精选</el-checkbox>
          <label
            >排序值
            <el-input-number
              v-model="form.sortOrder"
              :min="0"
              :max="2147483647"
              :precision="0"
              controls-position="right"
            />
          </label>
          <span>精选优先，同组内数字越小越靠前。</span>
        </div>
      </el-form>
    </section>
    <aside>
      <h2>专栏预览</h2>
      <div class="entry">
        <el-image v-if="coverAddress(form.cover)" fit="cover" :src="coverAddress(form.cover)" alt="">
          <template #error><div class="invalid-cover">图片加载失败，请检查地址</div></template>
        </el-image>
        <div class="entry-body">
          <span>{{ form.featured ? '精选 · ' : '' }}{{ form.category }} · {{ form.status }}</span>
          <h3>{{ form.title || '专栏标题' }}</h3>
          <p>{{ form.summary || '填写一句简介，帮助读者了解这个项目。' }}</p>
          <el-progress :percentage="form.progress" color="#ae573a" :stroke-width="4" />
        </div>
      </div>
      <div class="summary">
        <strong>目录检查</strong>
        <p>{{ form.stages.length }} 个阶段 · {{ visibleCount }} 篇可公开文章</p>
        <p v-if="!visibleCount" class="warning">目录中还没有已发布文章。</p>
        <p v-if="unavailable" class="warning">请先移除 {{ unavailable }} 条失效关联。</p>
        <el-button v-if="!readonly" @click="$emit('directory')">编排目录 →</el-button>
      </div>
    </aside>
  </div>
</template>

<script setup>
import { computed, nextTick, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Upload } from '@element-plus/icons-vue'
import { uploadImage } from '@/api/upload'
import { useRbacStore } from '@/store/rbac'
import { externalAddress } from '@/utils/external-address.mjs'
import { coverAddress, projectStatuses } from './editor.js'

const form = defineModel({ type: Object, required: true })
const uploading = defineModel('uploading', { type: Boolean, required: true })
const props = defineProps({ readonly: Boolean, visibleCount: Number, unavailable: Number })
defineEmits(['directory'])
const info = ref()
const categories = computed(() => [
  ...new Set(['开源工具', '实战教程', '产品实践', '技术专题', form.value.category]),
])
const fileInput = ref()
const rbac = useRbacStore()
const canUpload = computed(
  () => !props.readonly && (rbac.hasPermission('file:storage:edit') || rbac.hasPermission('website:storage:edit')),
)

const linkRule = {
  validator: (_, url) => !url.trim() || !!externalAddress(url.trim()),
  message: '请填写有效的 HTTP 或 HTTPS 地址',
  trigger: 'blur',
}
const rules = {
  title: [{ required: true, whitespace: true, message: '请输入专栏标题', trigger: 'blur' }],
  slug: [
    { required: true, message: '请输入访问路径', trigger: 'blur' },
    { pattern: /^[a-zA-Z0-9][a-zA-Z0-9._~-]*$/, message: '以字母或数字开头，可含 . _ ~ -', trigger: 'blur' },
  ],
  category: [{ required: true, whitespace: true, max: 50, message: '请输入 1 至 50 字的分类', trigger: 'change' }],
  tags: [
    {
      validator: (_, tags) => (tags || []).every((tag) => tag.trim() && tag.trim().length <= 50),
      message: '每个标签需 1 至 50 字',
    },
  ],
  cover: [
    {
      validator: (_, url) => !url.trim() || !!coverAddress(url),
      message: '请填写以 / 开头的站内路径或有效的 HTTP(S) 地址',
      trigger: 'blur',
    },
  ],
  demoUrl: [linkRule],
  repoUrl: [linkRule],
}

async function uploadCover(event) {
  const file = event.target.files?.[0]
  event.target.value = ''
  if (!file || !canUpload.value || uploading.value) return
  if (!/\.(jpe?g|png|gif|webp|ico)$/i.test(file.name) || !file.size || file.size > 20 * 1024 * 1024) {
    ElMessage.error('请选择 20 MB 以内的 JPG、PNG、GIF、WebP 或 ICO 图片')
    return
  }
  uploading.value = true
  try {
    const data = new FormData()
    data.append('file', file)
    const { data: result } = await uploadImage(data)
    if (!coverAddress(result?.url)) throw new Error('文件库未返回有效的封面地址')
    form.value.cover = result.url
    info.value.clearValidate('cover')
    ElMessage.success('封面已上传，保存专栏后生效')
  } catch (e) {
    if (e !== 'cancel' && e !== 'close' && !e.config) ElMessage.error(e.message || '封面上传失败')
  } finally {
    uploading.value = false
  }
}

function validate() {
  return info.value.validate().catch(() => false)
}
async function focusError() {
  await nextTick()
  const first = info.value.$el.querySelector('.is-error')
  first?.scrollIntoView({ block: 'center' })
  first?.querySelector('input, textarea')?.focus()
}
defineExpose({ validate, focusError })
</script>

<style scoped lang="scss">
.settings-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(270px, 30%);
  align-items: start;
  gap: 22px;
}
section,
aside {
  padding: clamp(16px, 2vw, 28px);
  border: 1px solid var(--line);
  border-radius: 12px;
  background: #fff;
  min-width: 0;
}
aside {
  position: sticky;
  top: 0;
  overflow-wrap: anywhere;
}
h2 {
  margin-bottom: 22px;
  font-size: 17px;
  color: #23374e;
}
.entry {
  border: 1px solid #ece6de;
  background: #fffdf9;
  border-radius: 8px;
  overflow: hidden;
}
.entry .el-image {
  width: 100%;
  aspect-ratio: 16/9;
  display: block;
}
.invalid-cover {
  height: 100%;
  display: grid;
  place-items: center;
  color: #8a533d;
  background: #f6f0e7;
}
.entry-body {
  padding: 18px;
}
.entry span {
  color: #845c42;
  font-size: 12px;
}
h3 {
  font:
    650 22px/1.45 Georgia,
    'Songti SC',
    'SimSun',
    serif;
  margin: 10px 0;
  color: #273134;
}
p {
  font-size: 13px;
  color: #5e6b7f;
  line-height: 1.75;
  margin: 7px 0;
}
.entry p {
  color: #706a63;
  margin-bottom: 18px;
}
.summary {
  margin-top: 24px;
}
.summary .el-button {
  margin-top: 8px;
}
.warning {
  color: #9d600f;
}
:deep(.el-form-item) {
  margin-bottom: 21px;
  min-width: 0;
}
:deep(.el-form-item__label) {
  font-size: 13px;
  color: #405168;
}
:deep(.el-input__wrapper),
:deep(.el-select__wrapper),
:deep(.el-input-tag) {
  min-height: 36px;
}
:deep(.el-input-group__prepend) {
  padding: 0 12px;
}
.el-slider {
  margin-left: 8px;
}
.field-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 22px;
}
.field-grid.thirds {
  grid-template-columns: repeat(3, minmax(0, 1fr));
}
.cover {
  display: flex;
  align-items: center;
  width: 100%;
  gap: 10px;
}
.cover .el-input {
  min-width: 0;
}
.ordering,
label {
  display: flex;
  align-items: center;
  gap: 12px;
}
.ordering {
  flex-wrap: wrap;
  background: #f5f8fb;
  border-radius: 7px;
  padding: 10px 16px;
  color: #405168;
  gap: 10px 22px;
}
.ordering span,
.notice {
  font-size: 12px;
  color: #626f80;
  line-height: 1.6;
  margin-top: 5px;
}
.ordering .el-input-number {
  width: 124px;
}
@media (max-width: 1190px) {
  .settings-grid {
    grid-template-columns: minmax(0, 1fr);
  }
  aside {
    position: static;
  }
}
@media (max-width: 650px) {
  .field-grid,
  .field-grid.thirds {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
