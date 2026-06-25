<template>
  <div class="search-page">
    <div class="search-box">
      <div class="search-input-wrap">
        <svg class="search-icon" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
        <input v-model="keyword" class="search-input" placeholder="搜索帖子、机型、飞行技巧..." @keyup.enter="handleSearch" />
        <button class="search-btn" @click="handleSearch">搜索</button>
      </div>
    </div>
    <div class="search-results" v-if="posts.length">
      <div class="result-header">搜索结果 · {{ total }} 条</div>
      <div class="post-grid">
        <PostCard v-for="post in posts" :key="post.id" :post="post" />
      </div>
    </div>
    <div class="empty-state" v-if="!posts.length && searched">未找到相关内容</div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { searchPosts } from '@/api/post'
import PostCard from '@/components/PostCard.vue'

const keyword = ref('')
const posts = ref([])
const total = ref(0)
const searched = ref(false)

async function handleSearch() {
  if (!keyword.value.trim()) return
  searched.value = true
  const res = await searchPosts({ keyword: keyword.value, page: 1, page_size: 20 })
  posts.value = res.data?.list || []
  total.value = res.data?.total || 0
}
</script>

<style scoped lang="scss">
.search-box { margin-bottom: 32px; }
.search-input-wrap {
  max-width: 600px;
  margin: 0 auto;
  display: flex;
  align-items: center;
  background: #fff;
  border-radius: $radius-round;
  padding: 0 6px 0 16px;
  border: 1px solid $border-color;
  transition: border-color $transition;
  &:focus-within { border-color: $primary-color; }
}
.search-icon { color: $text-disabled; flex-shrink: 0; }
.search-input {
  flex: 1;
  padding: 12px;
  border: none;
  outline: none;
  font-size: 14px;
  background: transparent;
  color: $text-primary;
  &::placeholder { color: $text-disabled; }
}
.search-btn {
  padding: 8px 20px;
  background: $primary-color;
  color: #fff;
  border: none;
  border-radius: $radius-round;
  font-size: 13px;
  cursor: pointer;
  transition: background $transition;
  &:hover { background: $primary-dark; }
}
.result-header {
  font-size: 14px;
  color: $text-muted;
  margin-bottom: 16px;
}
.post-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(270px, 1fr));
  gap: 16px;
}
.empty-state { text-align: center; padding: 60px 0; color: $text-disabled; font-size: 14px; }
</style>
