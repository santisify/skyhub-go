<template>
  <div>
    <el-table :data="users">
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="username" label="用户名" />
      <el-table-column prop="nickname" label="昵称" />
      <el-table-column label="角色">
        <template #default="{ row }">
          <el-tag :type="row.role === 3 ? 'danger' : row.role === 2 ? 'warning' : 'info'" size="small">
            {{ row.role === 3 ? '管理员' : row.role === 2 ? '版主' : '用户' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="状态">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : 'danger'" size="small">{{ row.status === 1 ? '正常' : '封禁' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="post_count" label="帖子数" width="80" />
      <el-table-column label="操作" width="200">
        <template #default="{ row }">
          <el-button size="small" @click="handleBan(row)" link>{{ row.status === 1 ? '封禁' : '解封' }}</el-button>
          <el-button size="small" type="warning" @click="handleRole(row)" link>{{ row.role === 2 ? '取消版主' : '设为版主' }}</el-button>
        </template>
      </el-table-column>
    </el-table>
    <el-pagination v-if="total > 20" :current-page="page" :total="total" :page-size="20" layout="prev, pager, next" @current-change="p => { page = p; loadUsers() }" style="margin-top:16px;justify-content:center" />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getUsers, banUser, updateUserRole } from '@/api/admin'
import { ElMessage } from 'element-plus'

const users = ref([])
const total = ref(0)
const page = ref(1)

async function loadUsers() {
  const res = await getUsers({ page: page.value, page_size: 20 })
  users.value = res.data?.list || []
  total.value = res.data?.total || 0
}
async function handleBan(user) {
  await banUser(user.id, { ban: user.status === 1 ? 'true' : 'false' })
  ElMessage.success('操作成功')
  loadUsers()
}
async function handleRole(user) {
  await updateUserRole(user.id, { role: user.role === 2 ? 1 : 2 })
  ElMessage.success('操作成功')
  loadUsers()
}
onMounted(loadUsers)
</script>
