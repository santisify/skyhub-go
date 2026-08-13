<template>
  <div class="create-post-page">
    <div class="page-header">
      <router-link to="/" class="back-btn">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="15 18 9 12 15 6"/></svg>
        返回
      </router-link>
      <h1>{{ isEdit ? '编辑帖子' : '发帖' }}</h1>
    </div>

    <div class="post-form-card">
      <el-form ref="formRef" :model="form" :rules="rules" label-position="top" class="post-form">
        <el-form-item label="标题" prop="title">
          <el-input v-model="form.title" placeholder="请输入帖子标题" maxlength="100" show-word-limit />
        </el-form-item>

        <el-form-item label="板块" prop="category_id">
          <el-select v-model="form.category_id" placeholder="选择板块" style="width:100%">
            <el-option v-for="cat in categories" :key="cat.id" :label="cat.name" :value="cat.id" />
          </el-select>
        </el-form-item>

        <el-form-item label="机型">
          <el-select v-model="form.drone_model" filterable placeholder="选择机型 (可选)" style="width:100%" clearable>
            <el-option v-for="m in droneModels" :key="m.id" :label="`${m.brand} ${m.name}`" :value="`${m.brand} ${m.name}`" />
          </el-select>
        </el-form-item>

        <el-form-item label="标签">
          <el-input v-model="form.tags" placeholder="多个标签用逗号分隔，如：航拍,新手,技巧" />
        </el-form-item>

        <el-form-item label="封面图">
          <UploadMedia v-model:url="form.cover_image" placeholder="选择封面图片" />
        </el-form-item>

        <el-form-item label="内容" prop="content">
          <el-input
            v-model="form.content"
            type="textarea"
            :rows="12"
            placeholder="请输入帖子内容..."
            maxlength="5000"
            show-word-limit
          />
        </el-form-item>

        <div class="form-actions">
          <button class="cancel-btn" @click="$router.back()">取消</button>
          <button class="submit-btn" @click="handleSubmit" :disabled="submitting">
            <svg v-if="submitting" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="spin"><path d="M21 12a9 9 0 1 1-6.219-8.56"/></svg>
            {{ submitting ? '提交中...' : (isEdit ? '保存修改' : '发布帖子') }}
          </button>
        </div>
      </el-form>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { getCategories } from '@/api/category'
import { getDroneModels } from '@/api/droneModel'
import { createPost, updatePost, getPost } from '@/api/post'
import UploadMedia from '@/components/UploadMedia.vue'

const route = useRoute()
const router = useRouter()
const isEdit = route.name === 'EditPost'
const formRef = ref(null)
const submitting = ref(false)
const categories = ref([])
const droneModels = ref([])

const form = reactive({
  title: '',
  category_id: null,
  drone_model: '',
  tags: '',
  cover_image: '',
  content: ''
})

const rules = {
  title: [{ required: true, message: '请输入标题', trigger: 'blur' }],
  category_id: [{ required: true, message: '请选择板块', trigger: 'change' }],
  content: [{ required: true, message: '请输入内容', trigger: 'blur' }]
}

onMounted(async () => {
  try {
    const [catRes, modelRes] = await Promise.all([
      getCategories(),
      getDroneModels({ page: 1, page_size: 100 })
    ])
    categories.value = catRes.data || []
    droneModels.value = modelRes.data?.list || []
  } catch (e) { /* silent */ }

  if (isEdit) {
    try {
      const res = await getPost(route.params.id)
      const p = res.data
      form.title = p.title
      form.category_id = p.category_id
      form.drone_model = p.drone_model
      form.tags = p.tags
      form.cover_image = p.cover_image
      form.content = p.content
    } catch (e) {
      ElMessage.error('加载帖子失败')
      router.push('/')
    }
  }
})

async function handleSubmit() {
  try {
    await formRef.value.validate()
  } catch { return }

  submitting.value = true
  try {
    const data = {
      title: form.title,
      category_id: form.category_id,
      drone_model: form.drone_model,
      tags: form.tags,
      cover_image: form.cover_image,
      content: form.content
    }
    if (isEdit) {
      await updatePost(route.params.id, data)
      ElMessage.success('修改成功')
    } else {
      await createPost(data)
      ElMessage.success('发帖成功')
    }
    router.push(`/post/${isEdit ? route.params.id : undefined}`)
  } catch (e) {
    ElMessage.error(e?.response?.data?.message || '操作失败，请重试')
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped lang="scss">
.create-post-page { padding-top: 8px; }
.page-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 24px;
  padding: 16px 20px;
  background: linear-gradient(135deg, #0a1628, #0d2137);
  border-radius: $radius-lg;
  border: 1px solid rgba(0, 212, 255, 0.15);
  box-shadow: 0 0 24px rgba(0, 212, 255, 0.06);
}
.back-btn {
  display: flex; align-items: center; gap: 4px;
  font-size: 13px; color: rgba(255,255,255,0.5); text-decoration: none;
  padding: 6px 10px; border-radius: $radius-sm;
  transition: all $transition;
  &:hover { background: rgba(255,255,255,0.06); color: rgba(255,255,255,0.8); }
}
.page-header h1 { font-size: 18px; font-weight: 700; color: #fff; margin: 0; }

.post-form-card {
  background: $bg-card;
  border-radius: $radius-lg;
  padding: 28px;
  border: 1px solid $border-light;
  box-shadow: $shadow-sm;
}
.post-form {
  .el-form-item { margin-bottom: 20px; }
  :deep(.el-form-item__label) {
    font-size: 13px;
    color: $text-muted;
    font-weight: 500;
    margin-bottom: 6px;
  }
}
.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  margin-top: 8px;
}
.cancel-btn {
  padding: 9px 24px;
  background: $bg-page;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  font-size: 14px;
  color: $text-secondary;
  cursor: pointer;
  transition: all $transition;
  &:hover { border-color: $text-muted; color: $text-primary; }
}
.submit-btn {
  padding: 9px 28px;
  background: linear-gradient(135deg, $primary-color, $primary-dark);
  color: $bg-dark;
  border: none;
  border-radius: $radius-sm;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
  transition: all $transition;
  box-shadow: 0 0 16px rgba(0, 212, 255, 0.25);
  display: flex; align-items: center; gap: 6px;
  &:hover:not(:disabled) { box-shadow: 0 0 24px rgba(0, 212, 255, 0.4); transform: translateY(-1px); }
  &:disabled { opacity: 0.6; cursor: not-allowed; transform: none; }
}
.spin { animation: spin 1s linear infinite; }
@keyframes spin { from { transform: rotate(0deg); } to { transform: rotate(360deg); } }
</style>
