<template>
  <div>
    <button class="add-btn" @click="showAdd">新增板块</button>
    <el-table :data="categories" style="margin-top:16px">
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="name" label="板块名称" />
      <el-table-column prop="description" label="描述" show-overflow-tooltip />
      <el-table-column prop="post_count" label="帖子数" width="80" />
      <el-table-column label="操作" width="140">
        <template #default="{ row }">
          <el-button size="small" @click="handleEdit(row)" link>编辑</el-button>
          <el-popconfirm title="确定删除？" @confirm="handleDelete(row.id)">
            <template #reference><el-button size="small" type="danger" link>删除</el-button></template>
          </el-popconfirm>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑板块' : '新增板块'" width="400">
      <el-form label-width="80px">
        <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="描述"><el-input v-model="form.description" /></el-form-item>
        <el-form-item label="图标"><el-input v-model="form.icon" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getCategories } from '@/api/category'
import { createCategory, updateCategory, deleteCategory } from '@/api/admin'

const categories = ref([])
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref(null)
const form = reactive({ name: '', description: '', icon: '' })

async function loadCategories() { const res = await getCategories(); categories.value = res.data || [] }
function showAdd() { isEdit.value = false; form.name = ''; form.description = ''; form.icon = ''; dialogVisible.value = true }
function handleEdit(row) { isEdit.value = true; editId.value = row.id; form.name = row.name; form.description = row.description; form.icon = row.icon; dialogVisible.value = true }
async function handleSubmit() {
  const fd = new FormData()
  fd.append('name', form.name); fd.append('description', form.description); fd.append('icon', form.icon)
  if (isEdit.value) await updateCategory(editId.value, fd); else await createCategory(fd)
  ElMessage.success('操作成功'); dialogVisible.value = false; loadCategories()
}
async function handleDelete(id) { await deleteCategory(id); ElMessage.success('删除成功'); loadCategories() }
onMounted(loadCategories)
</script>

<style scoped lang="scss">
.add-btn {
  padding: 9px 20px;
  background: $primary-color;
  color: #fff;
  border: none;
  border-radius: $radius-sm;
  font-size: 14px;
  cursor: pointer;
  transition: background $transition;
  &:hover { background: $primary-dark; }
}
</style>
