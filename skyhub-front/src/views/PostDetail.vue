<template>
  <div class="post-detail" v-if="post">
    <article class="post-main">
      <div class="post-header">
        <div class="post-tags" v-if="post.category?.name || post.drone_model || post.is_top || post.is_essence">
          <span class="tag tag-category" v-if="post.category?.name">{{ post.category?.name }}</span>
          <span class="tag tag-model" v-if="post.drone_model">{{ post.drone_model }}</span>
          <span class="tag tag-top" v-if="post.is_top">置顶</span>
          <span class="tag tag-essence" v-if="post.is_essence">精华</span>
        </div>
        <h1>{{ post.title }}</h1>
        <div class="post-meta">
          <div class="author-info">
            <div class="author-avatar">
              <img v-if="post.user?.avatar" :src="post.user.avatar" />
              <div v-else class="avatar-fallback">{{ post.user?.nickname?.charAt(0) }}</div>
            </div>
            <span class="author-name">{{ post.user?.nickname }}</span>
          </div>
          <div class="meta-stats">
            <span><svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg> {{ post.view_count }}</span>
            <span><svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg> {{ formatTime(post.created_at) }}</span>
          </div>
        </div>
      </div>

      <div class="post-content" v-html="post.content"></div>

      <div class="post-media" v-if="post.media?.length">
        <div class="media-grid">
          <template v-for="(media, idx) in post.media" :key="media.id">
            <div class="media-item image" v-if="media.type === 'image'" @click="openPreview(idx)">
              <img :src="media.url" />
            </div>
            <div class="media-item video" v-else>
              <video :src="media.url" controls preload="metadata"></video>
            </div>
          </template>
        </div>
      </div>

      <div class="post-actions">
        <button class="action-btn" :class="{ active: isLiked }" @click="handleLike">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" :stroke="isLiked ? '#1677ff' : 'currentColor'" stroke-width="2"><path d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"/></svg>
          {{ isLiked ? '已赞' : '点赞' }} ({{ post.like_count || 0 }})
        </button>
        <button class="action-btn" :class="{ active: isFavorited }" @click="handleFavorite">
          <svg width="16" height="16" viewBox="0 0 24 24" :fill="isFavorited ? '#ff7d00' : 'none'" :stroke="isFavorited ? '#ff7d00' : 'currentColor'" stroke-width="2"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/></svg>
          {{ isFavorited ? '已收藏' : '收藏' }}
        </button>
      </div>
    </article>

    <div class="comment-wrapper">
      <CommentList ref="commentRef" :post-id="postId" />
    </div>

    <ImagePreview ref="previewRef" />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useUserStore } from '@/pinia/user'
import { ElMessage } from 'element-plus'
import { getPost, likePost, unlikePost, favoritePost, unfavoritePost } from '@/api/post'
import { formatTime } from '@/utils/format'
import CommentList from '@/components/CommentList.vue'
import ImagePreview from '@/components/ImagePreview.vue'

const route = useRoute()
const userStore = useUserStore()
const postId = route.params.id
const post = ref(null)
const isLiked = ref(false)
const isFavorited = ref(false)
const commentRef = ref()
const previewRef = ref()

async function loadPost() { const res = await getPost(postId); post.value = res.data }
function openPreview(index) {
  const images = post.value.media?.filter(m => m.type === 'image').map(m => m.url) || []
  previewRef.value?.open(images, index)
}
async function handleLike() {
  if (!userStore.isLoggedIn) { window.location.href = '/login'; return }
  if (isLiked.value) { await unlikePost(postId); isLiked.value = false; post.value.like_count-- }
  else { await likePost(postId); isLiked.value = true; post.value.like_count++ }
}
async function handleFavorite() {
  if (!userStore.isLoggedIn) { window.location.href = '/login'; return }
  if (isFavorited.value) { await unfavoritePost(postId); isFavorited.value = false }
  else { await favoritePost(postId); isFavorited.value = true; ElMessage.success('收藏成功') }
}
onMounted(loadPost)
</script>

<style scoped lang="scss">
.post-main {
  background: #fff;
  border-radius: $radius-lg;
  padding: 32px;
  margin-bottom: 20px;
}
.post-header { margin-bottom: 24px; }
.post-tags { display: flex; gap: 6px; margin-bottom: 14px; }
.tag { font-size: 11px; padding: 2px 8px; border-radius: $radius-xs; font-weight: 400; }
.tag-category { background: $bg-hover; color: $text-muted; }
.tag-model { background: $primary-bg; color: $primary-color; }
.tag-top { background: #fff7e6; color: $warning-color; }
.tag-essence { background: #e6ffea; color: $success-color; }

h1 { font-size: 26px; font-weight: 700; color: $text-primary; margin-bottom: 16px; line-height: 1.4; letter-spacing: -0.02em; }
.post-meta { display: flex; align-items: center; justify-content: space-between; }
.author-info { display: flex; align-items: center; gap: 10px; }
.author-avatar {
  width: 36px; height: 36px; border-radius: $radius-round; overflow: hidden;
  img { width: 100%; height: 100%; object-fit: cover; }
  .avatar-fallback { width: 100%; height: 100%; background: $primary-bg; color: $primary-color; display: flex; align-items: center; justify-content: center; font-size: 14px; font-weight: 500; }
}
.author-name { font-size: 14px; font-weight: 500; color: $text-primary; }
.meta-stats {
  display: flex;
  gap: 16px;
  color: $text-muted;
  font-size: 13px;
  span { display: flex; align-items: center; gap: 4px; }
}

.post-content {
  color: $text-primary;
  font-size: 15px;
  line-height: 1.8;
  margin-bottom: 24px;
  word-break: break-word;
  letter-spacing: 0.02em;
}
.media-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 10px;
  margin-bottom: 24px;
}
.media-item {
  border-radius: $radius-sm;
  overflow: hidden;
  cursor: pointer;
  &.image img { width: 100%; height: 200px; object-fit: cover; }
  &.video video { width: 100%; height: 200px; }
}
.post-actions {
  display: flex;
  gap: 12px;
  padding-top: 20px;
}
.action-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 8px 18px;
  background: $bg-page;
  border: none;
  border-radius: $radius-round;
  font-size: 13px;
  color: $text-muted;
  cursor: pointer;
  transition: all $transition;
  &:hover { background: $bg-hover; color: $text-primary; }
  &.active { background: $primary-bg; color: $primary-color; }
}
.comment-wrapper {
  background: #fff;
  border-radius: $radius-lg;
  padding: 24px 32px;
}
</style>
