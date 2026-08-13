<template>
  <div class="search-page">
    <div class="search-box">
      <div class="search-input-wrap">
        <svg class="search-icon" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
        <input v-model="keyword" class="search-input" placeholder="搜索帖子、机型、飞行技巧..." @keyup.enter="handleSearch" />
        <button class="search-btn" @click="handleSearch" :disabled="loading">
          {{ loading ? '搜索中...' : '搜索' }}
        </button>
      </div>
      <!-- Trending tags -->
      <div class="trending-tags" v-if="trendingTags.length">
        <span class="trending-label">热门搜索：</span>
        <button class="trending-tag" v-for="tag in trendingTags.slice(0, 10)" :key="tag.tag" @click="searchTag(tag.tag)">{{ tag.tag }}</button>
      </div>
    </div>

    <!-- Results -->
    <div class="search-results" v-if="posts.length">
      <div class="result-header">
        <span>搜索「<strong>{{ keyword }}</strong>」，共 {{ total }} 条结果</span>
        <button class="clear-btn" @click="clear">清空</button>
      </div>
      <div class="post-grid">
        <PostCard v-for="post in posts" :key="post.id" :post="post" />
      </div>
      <el-pagination
        v-if="total > 20"
        :current-page="page"
        :page-size="20"
        :total="total"
        layout="prev, pager, next"
        @current-change="handlePage"
        style="justify-content:center;margin-top:24px;"
      />
    </div>

    <div class="empty-state" v-if="!posts.length && searched && !loading">未找到相关内容</div>
    <div class="empty-state" v-if="!searched && !loading">输入关键词开始搜索</div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { searchPosts, getTrendingTags } from '@/api/post'
import PostCard from '@/components/PostCard.vue'

const keyword = ref('')
const posts = ref([])
const total = ref(0)
const page = ref(1)
const searched = ref(false)
const loading = ref(false)
const trendingTags = ref([])

async function handleSearch() {
  if (!keyword.value.trim()) return
  loading.value = true
  searched.value = true
  page.value = 1
  try {
    const res = await searchPosts({ keyword: keyword.value, page: 1, page_size: 20 })
    posts.value = res.data?.list || []
    total.value = res.data?.total || 0
  } catch (e) {
    posts.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

function searchTag(tag) {
  keyword.value = tag
  handleSearch()
}

function clear() {
  keyword.value = ''
  posts.value = []
  total.value = 0
  searched.value = false
}

function handlePage(p) {
  page.value = p
  if (keyword.value.trim()) {
    loading.value = true
    searchPosts({ keyword: keyword.value, page: p, page_size: 20 })
      .then(res => { posts.value = res.data?.list || []; total.value = res.data?.total || 0 })
      .catch(() => { posts.value = []; total.value = 0 })
      .finally(() => { loading.value = false })
  }
}

onMounted(async () => {
  try {
    const res = await getTrendingTags({ limit: 15 })
    trendingTags.value = res.data || []
  } catch (e) { /* silent */ }
})
</script>

<style scoped lang="scss">
.search-page { padding-top: 8px; }
.search-box { margin-bottom: 28px; }
.search-input-wrap {
  max-width: 640px;
  margin: 0 auto 12px;
  display: flex;
  align-items: center;
  background: $bg-card;
  border-radius: $radius-round;
  padding: 4px 4px 4px 16px;
  border: 2px solid $border-color;
  transition: border-color $transition, box-shadow $transition;
  box-shadow: $shadow-sm;
  &:focus-within { border-color: $primary-color; box-shadow: 0 0 0 3px $primary-bg, $shadow-neon; }
}
.search-icon { color: $text-disabled; flex-shrink: 0; }
.search-input {
  flex: 1;
  padding: 10px 8px;
  border: none;
  outline: none;
  font-size: 15px;
  background: transparent;
  color: $text-primary;
  &::placeholder { color: $text-disabled; }
}
.search-btn {
  padding: 8px 20px;
  background: linear-gradient(135deg, $primary-color, $primary-dark);
  color: $bg-dark;
  border: none;
  border-radius: $radius-round;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
  transition: all $transition;
  white-space: nowrap;
  box-shadow: 0 0 12px rgba(0, 212, 255, 0.2);
  &:hover:not(:disabled) { box-shadow: 0 0 20px rgba(0, 212, 255, 0.4); transform: translateY(-1px); }
  &:disabled { opacity: 0.6; cursor: not-allowed; transform: none; }
}

.trending-tags {
  max-width: 640px;
  margin: 0 auto;
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.trending-label { font-size: 13px; color: $text-muted; }
.trending-tag {
  padding: 3px 10px;
  background: $bg-card;
  border: 1px solid $border-color;
  border-radius: $radius-round;
  font-size: 12px;
  color: $text-secondary;
  cursor: pointer;
  transition: all $transition;
  &:hover { border-color: $primary-color; color: $primary-color; background: $primary-bg; box-shadow: 0 0 8px rgba(0, 212, 255, 0.15); }
}

.result-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 14px;
  color: $text-muted;
  margin-bottom: 16px;
  strong { color: $text-primary; }
}
.clear-btn { font-size: 13px; color: $text-muted; cursor: pointer; text-decoration: underline; }
.clear-btn:hover { color: $primary-color; }

.post-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(270px, 1fr));
  gap: 16px;
}
.empty-state { text-align: center; padding: 60px 0; color: $text-disabled; font-size: 14px; }
</style>
