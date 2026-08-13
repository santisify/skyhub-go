<template>
  <div class="forum-page">
    <!-- Header -->
    <div class="forum-header">
      <div class="header-back">
        <router-link to="/" class="back-btn">
          <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><polyline points="15 18 9 12 15 6"/></svg>
          返回
        </router-link>
      </div>
      <div class="header-info">
        <div class="cat-icon-big">
          <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
            <path d="M12 2L2 7l10 5 10-5-10-5z"/><path d="M2 17l10 5 10-5"/><path d="M2 12l10 5 10-5"/>
          </svg>
        </div>
        <div>
          <h1>{{ category?.name || '板块' }}</h1>
          <p>{{ category?.description }}</p>
        </div>
      </div>
      <div class="header-stats">
        <span class="stat-item"><strong>{{ category?.post_count || 0 }}</strong> 帖子</span>
        <router-link to="/create-post" class="btn-create">
          <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
          发帖
        </router-link>
      </div>
    </div>

    <!-- Tabs -->
    <div class="forum-tabs">
      <button v-for="tab in tabs" :key="tab.value" class="tab-btn" :class="{ active: orderBy === tab.value }" @click="orderBy = tab.value; loadPosts()">
        {{ tab.label }}
      </button>
      <div class="tab-spacer"></div>
      <span class="tab-total">{{ formatCount(total) }} 条</span>
    </div>

    <!-- Post grid -->
    <div class="post-grid">
      <PostCard v-for="post in posts" :key="post.id" :post="post" />
    </div>
    <div class="empty-state" v-if="!loading && !posts.length">暂无帖子，快来发第一篇吧</div>
    <div class="loading-state" v-if="loading">
      <div class="skeleton-card" v-for="i in 6" :key="i"></div>
    </div>
    <el-pagination
      v-if="total > pageSize"
      :current-page="page"
      :page-size="pageSize"
      :total="total"
      layout="prev, pager, next"
      @current-change="handlePageChange"
      style="justify-content: center; margin-top: 24px;"
    />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { getCategory } from '@/api/category'
import { getPosts } from '@/api/post'
import PostCard from '@/components/PostCard.vue'
import { formatCount } from '@/utils/format'

const route = useRoute()
const categoryId = Number(route.params.id)
const category = ref(null)
const posts = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 12
const loading = ref(false)
const orderBy = ref('new')
const tabs = [{ label: '最新', value: 'new' }, { label: '最热', value: 'hot' }, { label: '精华', value: 'essence' }]

async function loadPosts() {
  loading.value = true
  try {
    const res = await getPosts({ category_id: categoryId, order_by: orderBy.value, page: page.value, page_size: pageSize })
    posts.value = res.data?.list || []
    total.value = res.data?.total || 0
  } catch (e) {
    posts.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

function handlePageChange(p) { page.value = p; loadPosts() }

onMounted(async () => {
  try {
    const res = await getCategory(categoryId)
    category.value = res.data
  } catch (e) { /* 分类不存在，继续加载帖子 */ }
  loadPosts()
})
</script>

<style scoped lang="scss">
.forum-header {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 24px;
  padding: 20px 24px;
  background: linear-gradient(135deg, #0a1628, #0d2137);
  border-radius: $r-lg;
  border: 1px solid rgba(45,106,79,0.15);
  box-shadow: 0 0 24px rgba(45,106,79,0.06);
}
.header-back { flex-shrink: 0; }
.back-btn {
  display: flex; align-items: center; gap: 4px;
  font-size: 13px; color: rgba(255,255,255,0.5); text-decoration: none;
  padding: 6px 10px; border-radius: $r-sm;
  transition: all $t-base;
  &:hover { background: rgba(255,255,255,0.06); color: rgba(255,255,255,0.8); }
}
.header-info { display: flex; align-items: center; gap: 14px; flex: 1; min-width: 0; }
.cat-icon-big {
  width: 48px; height: 48px;
  background: rgba(45,106,79,0.1);
  border: 1px solid rgba(45,106,79,0.2);
  border-radius: $r-md;
  display: flex; align-items: center; justify-content: center;
  color: $color-primary;
  flex-shrink: 0;
}
.header-info h1 { font-size: 20px; font-weight: 700; color: #fff; margin-bottom: 3px; letter-spacing: -0.01em; }
.header-info p { font-size: 13px; color: rgba(255,255,255,0.5); }
.header-stats { display: flex; align-items: center; gap: 16px; flex-shrink: 0; }
.stat-item { font-size: 13px; color: rgba(255,255,255,0.5); white-space: nowrap; strong { color: $color-primary; font-weight: 600; } }
.btn-create {
  display: inline-flex; align-items: center; gap: 5px;
  padding: 7px 16px;
  background: linear-gradient(135deg, $color-primary, $color-primary-dark);
  color: $color-surface-alt;
  border-radius: $r-full;
  font-size: 13px; font-weight: 700;
  text-decoration: none;
  transition: all $t-base;
  box-shadow: 0 0 12px rgba(45,106,79,0.25);
  &:hover { transform: translateY(-1px); box-shadow: 0 0 20px rgba(45,106,79,0.4); }
}

.forum-tabs {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-bottom: 24px;
  padding: 4px;
  background: $color-surface;
  border-radius: $r-md;
  border: 1px solid $color-border-light;
  box-shadow: $s-md;
}
.tab-btn {
  padding: 7px 16px;
  background: none;
  border: none;
  border-radius: $r-sm;
  font-size: 14px;
  color: $color-text-muted;
  cursor: pointer;
  transition: all $t-base;
  font-weight: 500;
  &:hover { background: $color-surface-alt; color: $color-text; }
  &.active { background: linear-gradient(135deg, $color-primary, $color-primary-dark); color: $color-surface-alt; font-weight: 700; box-shadow: 0 0 12px rgba(45,106,79,0.25); }
}
.tab-spacer { flex: 1; }
.tab-total { font-size: 12px; color: $color-text-disabled; padding-right: 8px; }

.post-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(270px, 1fr));
  gap: 16px;
}
.empty-state { text-align: center; padding: 60px 0; color: $color-text-disabled; font-size: 14px; }

.loading-state {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(270px, 1fr));
  gap: 16px;
}
.skeleton-card {
  height: 200px;
  background: linear-gradient(90deg, $color-surface-alt 25%, $color-bg 50%, $color-surface-alt 75%);
  background-size: 200% 100%;
  animation: shimmer 1.5s infinite;
  border-radius: $r-lg;
}
@keyframes shimmer {
  0% { background-position: 200% 0; }
  100% { background-position: -200% 0; }
}

@media (max-width: 768px) {
  .forum-header { flex-wrap: wrap; }
  .header-stats { width: 100%; justify-content: space-between; }
}
</style>
