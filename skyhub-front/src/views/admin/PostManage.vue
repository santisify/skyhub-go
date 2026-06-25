<template>
  <div>
    <el-table :data="posts">
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="title" label="标题" show-overflow-tooltip />
      <el-table-column label="作者" width="120">
        <template #default="{ row }">{{ row.user?.nickname }}</template>
      </el-table-column>
      <el-table-column label="板块" width="100">
        <template #default="{ row }">{{ row.category?.name }}</template>
      </el-table-column>
      <el-table-column prop="view_count" label="浏览" width="80" />
      <el-table-column label="状态" width="120">
        <template #default="{ row }">
          <el-tag size="small" v-if="row.is_top" type="warning" style="margin-right:4px">置顶</el-tag>
          <el-tag size="small" v-if="row.is_essence" type="success">精华</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="240">
        <template #default="{ row }">
          <el-button size="small" @click="handleTop(row)" link>{{ row.is_top ? '取消置顶' : '置顶' }}</el-button>
          <el-button size="small" type="warning" @click="handleEssence(row)" link>{{ row.is_essence ? '取消加精' : '加精' }}</el-button>
          <el-popconfirm title="确定删除？" @confirm="handleDelete(row.id)">
            <template #reference><el-button size="small" type="danger" link>删除</el-button></template>
          </el-popconfirm>
        </template>
      </el-table-column>
    </el-table>
    <el-pagination v-if="total > 20" :current-page="page" :total="total" :page-size="20" layout="prev, pager, next" @current-change="p => { page = p; loadPosts() }" style="margin-top:16px;justify-content:center" />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getPosts } from '@/api/post'
import { modTopPost, modEssencePost, modDeletePost } from '@/api/admin'

const posts = ref([])
const total = ref(0)
const page = ref(1)

async function loadPosts() {
  const res = await getPosts({ page: page.value, page_size: 20 })
  posts.value = res.data?.list || []
  total.value = res.data?.total || 0
}
async function handleTop(row) {
  await modTopPost(row.id, { is_top: row.is_top ? 'false' : 'true' })
  ElMessage.success('操作成功')
  loadPosts()
}
async function handleEssence(row) {
  await modEssencePost(row.id, { is_essence: row.is_essence ? 'false' : 'true' })
  ElMessage.success('操作成功')
  loadPosts()
}
async function handleDelete(id) {
  await modDeletePost(id)
  ElMessage.success('删除成功')
  loadPosts()
}
onMounted(loadPosts)
</script>
