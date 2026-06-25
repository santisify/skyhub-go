<template>
  <div class="forum-page">
    <div class="forum-header">
      <h1>{{ category?.name || '板块' }}</h1>
      <p>{{ category?.description }}</p>
    </div>
    <div class="forum-tabs">
      <button v-for="tab in tabs" :key="tab.value" class="tab-btn" :class="{ active: orderBy === tab.value }" @click="orderBy = tab.value; loadPosts()">
        {{ tab.label }}
      </button>
    </div>
    <div class="post-grid">
      <PostCard v-for="post in posts" :key="post.id" :post="post" />
    </div>
    <div class="empty-state" v-if="!posts.length">暂无帖子</div>
    <el-pagination v-if="total > pageSize" :current-page="page" :page-size="pageSize" :total="total" layout="prev, pager, next" @current-change="handlePageChange" style="justify-content: center; margin-top: 24px;" />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { getCategory } from '@/api/category'
import { getPosts } from '@/api/post'
import PostCard from '@/components/PostCard.vue'

const route = useRoute()
const categoryId = Number(route.params.id)
const category = ref(null)
const posts = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 12
const orderBy = ref('new')
const tabs = [{ label: '最新', value: 'new' }, { label: '最热', value: 'hot' }, { label: '精华', value: 'essence' }]

async function loadPosts() {
  const res = await getPosts({ category_id: categoryId, order_by: orderBy.value, page: page.value, page_size: pageSize })
  posts.value = res.data?.list || []
  total.value = res.data?.total || 0
}
function handlePageChange(p) { page.value = p; loadPosts() }

onMounted(async () => {
  const res = await getCategory(categoryId)
  category.value = res.data
  loadPosts()
})
</script>

<style scoped lang="scss">
.forum-header {
  margin-bottom: 24px;
  h1 { font-size: 26px; font-weight: 700; color: $text-primary; margin-bottom: 6px; letter-spacing: -0.02em; }
  p { color: $text-muted; font-size: 14px; }
}
.forum-tabs {
  display: flex;
  gap: 4px;
  margin-bottom: 24px;
}
.tab-btn {
  padding: 7px 18px;
  background: none;
  border: none;
  border-radius: $radius-round;
  font-size: 14px;
  color: $text-muted;
  cursor: pointer;
  transition: all $transition;
  &:hover { background: $bg-hover; color: $text-primary; }
  &.active { background: $text-primary; color: #fff; font-weight: 500; }
}
.post-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(270px, 1fr));
  gap: 16px;
}
.empty-state { text-align: center; padding: 60px 0; color: $text-disabled; font-size: 14px; }
</style>
