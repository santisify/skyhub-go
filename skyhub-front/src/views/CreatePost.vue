<template>
  <div class="create-post-page">
    <div class="page-header">
      <h1>{{ isEdit ? '编辑帖子' : '发布新帖' }}</h1>
    </div>
    <div class="form-card">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="0">
        <el-form-item prop="title">
          <el-input v-model="form.title" placeholder="帖子标题" maxlength="200" show-word-limit size="large" />
        </el-form-item>
        <div class="form-row">
          <el-form-item prop="category_id" class="form-col">
            <el-select v-model="form.category_id" placeholder="选择板块" style="width:100%">
              <el-option v-for="cat in categories" :key="cat.id" :label="cat.name" :value="cat.id" />
            </el-select>
          </el-form-item>
          <el-form-item prop="drone_model" class="form-col">
            <el-select v-model="form.drone_model" filterable remote :remote-method="handleDroneSearch" placeholder="选择机型（可搜索）" style="width:100%" :loading="droneLoading" clearable>
              <el-option v-for="d in droneOptions" :key="d.id" :label="`${d.brand} ${d.name}`" :value="`${d.brand} ${d.name}`" />
            </el-select>
          </el-form-item>
        </div>
        <div class="form-row">
          <el-form-item prop="tags" class="form-col">
            <el-input v-model="form.tags" placeholder="标签，逗号分隔" />
          </el-form-item>
          <el-form-item prop="cover_image" class="form-col">
            <el-input v-model="form.cover_image" placeholder="封面图URL（可选）" />
          </el-form-item>
        </div>
        <el-form-item prop="content">
          <el-input v-model="form.content" type="textarea" :rows="14" placeholder="分享你的飞行故事、航拍心得..." resize="none" />
        </el-form-item>
        <div class="form-actions">
          <button class="btn-publish" @click.prevent="handleSubmit" :disabled="submitting">
            {{ submitting ? '发布中...' : (isEdit ? '保存修改' : '发布帖子') }}
          </button>
          <button class="btn-cancel" @click="$router.back()">取消</button>
        </div>
      </el-form>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { ElMessage as ElMsg } from 'element-plus'
import { getCategories } from '@/api/category'
import { getPost, createPost, updatePost } from '@/api/post'
import { searchDroneModels as apiSearchDrones } from '@/api/droneModel'

const route = useRoute()
const router = useRouter()
const isEdit = computed(() => !!route.params.id)
const formRef = ref()
const submitting = ref(false)
const categories = ref([])
const droneOptions = ref([])
const droneLoading = ref(false)
const form = reactive({ title: '', content: '', category_id: null, drone_model: '', tags: '', cover_image: '' })
const rules = {
  title: [{ required: true, message: '请输入标题', trigger: 'blur' }],
  category_id: [{ required: true, message: '请选择板块', trigger: 'change' }],
  content: [{ required: true, message: '请输入内容', trigger: 'blur' }]
}

onMounted(async () => {
  try {
    const res = await getCategories()
    categories.value = res.data || []
    if (isEdit.value) {
      try {
        const postRes = await getPost(route.params.id)
        const p = postRes.data
        Object.assign(form, { title: p.title, content: p.content, category_id: p.category_id, drone_model: p.drone_model, tags: p.tags, cover_image: p.cover_image })
      } catch {
        ElMsg.error('帖子不存在')
        router.push('/')
      }
    }
  } catch (e) {
    ElMsg.error('加载失败')
  }
})

async function handleDroneSearch(query) {
  if (!query) { droneOptions.value = []; return }
  droneLoading.value = true
  try {
    const res = await apiSearchDrones({ keyword: query, page: 1, page_size: 20 })
    droneOptions.value = res.data?.list || []
  } finally { droneLoading.value = false }
}

async function handleSubmit() {
  await formRef.value?.validate()
  submitting.value = true
  try {
    if (isEdit.value) {
      await updatePost(route.params.id, form)
      ElMessage.success('修改成功')
      router.push(`/post/${route.params.id}`)
    } else {
      const res = await createPost(form)
      ElMessage.success('发布成功')
      router.push(`/post/${res.data.id}`)
    }
  } finally { submitting.value = false }
}
</script>

<style scoped lang="scss">
.page-header {
  margin-bottom: 20px;
  h1 { font-size: 24px; font-weight: 600; color: $text-primary; }
}
.form-card {
  background: #fff;
  border-radius: $radius-lg;
  padding: 32px;
}
.form-row {
  display: flex;
  gap: 16px;
}
.form-col { flex: 1; }
.form-actions {
  display: flex;
  gap: 12px;
  justify-content: flex-end;
  padding-top: 8px;
}
.btn-publish {
  padding: 10px 28px;
  background: $primary-color;
  color: #fff;
  border: none;
  border-radius: $radius-sm;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: background $transition;
  &:hover:not(:disabled) { background: $primary-dark; }
  &:disabled { opacity: 0.6; cursor: not-allowed; }
}
.btn-cancel {
  padding: 10px 20px;
  background: none;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  color: $text-muted;
  font-size: 14px;
  cursor: pointer;
  transition: all $transition;
  &:hover { border-color: $text-muted; color: $text-primary; }
}
</style>
