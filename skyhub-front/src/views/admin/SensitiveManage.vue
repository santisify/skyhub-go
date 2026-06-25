<template>
  <div>
    <div class="add-bar">
      <el-input v-model="newWord" placeholder="输入敏感词" style="width:280px" />
      <el-select v-model="newType" style="width:120px">
        <el-option :value="1" label="违禁词" />
        <el-option :value="2" label="广告词" />
        <el-option :value="3" label="其他" />
      </el-select>
      <button class="add-btn" @click="handleAdd">添加</button>
    </div>
    <el-table :data="words" style="margin-top:16px">
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="word" label="敏感词" />
      <el-table-column label="类型" width="100">
        <template #default="{ row }">
          <el-tag :type="row.type === 1 ? 'danger' : row.type === 2 ? 'warning' : 'info'" size="small">
            {{ row.type === 1 ? '违禁词' : row.type === 2 ? '广告词' : '其他' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="100">
        <template #default="{ row }">
          <el-popconfirm title="确定删除？" @confirm="handleDelete(row.id)">
            <template #reference><el-button size="small" type="danger" link>删除</el-button></template>
          </el-popconfirm>
        </template>
      </el-table-column>
    </el-table>
    <el-pagination v-if="total > 20" :current-page="page" :total="total" :page-size="20" layout="prev, pager, next" @current-change="p => { page = p; loadWords() }" style="margin-top:16px;justify-content:center" />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getSensitiveWords, createSensitiveWord, deleteSensitiveWord } from '@/api/admin'

const words = ref([])
const total = ref(0)
const page = ref(1)
const newWord = ref('')
const newType = ref(1)

async function loadWords() {
  const res = await getSensitiveWords({ page: page.value, page_size: 20 })
  words.value = res.data?.list || []
  total.value = res.data?.total || 0
}
async function handleAdd() {
  if (!newWord.value.trim()) { ElMessage.warning('请输入敏感词'); return }
  await createSensitiveWord({ word: newWord.value, type: newType.value })
  ElMessage.success('添加成功')
  newWord.value = ''
  loadWords()
}
async function handleDelete(id) { await deleteSensitiveWord(id); ElMessage.success('删除成功'); loadWords() }
onMounted(loadWords)
</script>

<style scoped lang="scss">
.add-bar {
  display: flex;
  gap: 10px;
  align-items: center;
}
.add-btn {
  padding: 9px 20px;
  background: $primary-color;
  color: #fff;
  border: none;
  border-radius: $radius-sm;
  font-size: 14px;
  cursor: pointer;
  transition: background $transition;
  white-space: nowrap;
  &:hover { background: $primary-dark; }
}
</style>
