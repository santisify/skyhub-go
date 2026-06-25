<template>
  <div>
    <button class="add-btn" @click="showAdd">发布公告</button>
    <el-table :data="notices" style="margin-top:16px">
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="title" label="标题" show-overflow-tooltip />
      <el-table-column label="类型" width="100">
        <template #default="{ row }">
          <el-tag :type="row.type === 1 ? 'primary' : row.type === 2 ? 'warning' : 'success'" size="small">
            {{ row.type === 1 ? '公告' : row.type === 2 ? '新规' : '安全' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="140">
        <template #default="{ row }">
          <el-button size="small" @click="handleEdit(row)" link>编辑</el-button>
          <el-popconfirm title="确定删除？" @confirm="handleDelete(row.id)">
            <template #reference><el-button size="small" type="danger" link>删除</el-button></template>
          </el-popconfirm>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑公告' : '发布公告'" width="600">
      <el-form label-width="80px">
        <el-form-item label="标题"><el-input v-model="form.title" /></el-form-item>
        <el-form-item label="类型">
          <el-select v-model="form.type">
            <el-option :value="1" label="官方公告" />
            <el-option :value="2" label="新规通知" />
            <el-option :value="3" label="安全提醒" />
          </el-select>
        </el-form-item>
        <el-form-item label="内容"><el-input v-model="form.content" type="textarea" :rows="6" resize="none" /></el-form-item>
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
import { getNotices } from '@/api/notice'
import { createNotice, updateNotice, deleteNotice } from '@/api/admin'

const notices = ref([])
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref(null)
const form = reactive({ title: '', content: '', type: 1 })

async function loadNotices() { const res = await getNotices({ page: 1, page_size: 50 }); notices.value = res.data?.list || [] }
function showAdd() { isEdit.value = false; form.title = ''; form.content = ''; form.type = 1; dialogVisible.value = true }
function handleEdit(row) { isEdit.value = true; editId.value = row.id; form.title = row.title; form.content = row.content; form.type = row.type; dialogVisible.value = true }
async function handleSubmit() {
  if (isEdit.value) await updateNotice(editId.value, form); else await createNotice(form)
  ElMessage.success('操作成功'); dialogVisible.value = false; loadNotices()
}
async function handleDelete(id) { await deleteNotice(id); ElMessage.success('删除成功'); loadNotices() }
onMounted(loadNotices)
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
