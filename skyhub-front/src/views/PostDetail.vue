<template>
  <div class="post-detail" v-if="post">
    <article class="post-main">
      <!-- Tags -->
      <div class="post-tags" v-if="post.category?.name || post.drone_model || post.is_top || post.is_essence">
        <span class="tag tag-category" v-if="post.category?.name">{{ post.category?.name }}</span>
        <span class="tag tag-model" v-if="post.drone_model">{{ post.drone_model }}</span>
        <span class="tag tag-top" v-if="post.is_top">置顶</span>
        <span class="tag tag-essence" v-if="post.is_essence">精华</span>
      </div>

      <!-- Title -->
      <h1>{{ post.title }}</h1>

      <!-- Meta -->
      <div class="post-meta">
        <div class="author-info" @click.stop>
          <div class="author-avatar">
            <img v-if="post.user?.avatar" :src="post.user.avatar" loading="lazy" />
            <div v-else class="avatar-fallback">{{ post.user?.nickname?.charAt(0) }}</div>
          </div>
          <div class="author-meta">
            <span class="author-name">{{ post.user?.nickname }}</span>
            <span class="author-time">{{ formatTime(post.created_at) }}</span>
          </div>
        </div>
        <div class="meta-stats">
          <span><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg> {{ formatCount(post.view_count) }}</span>
          <span><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/></svg> {{ post.comment_count || 0 }}</span>
          <span><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"/></svg> {{ post.like_count || 0 }}</span>
        </div>
      </div>

      <!-- Cover image -->
      <div class="post-cover" v-if="post.cover_image">
        <img :src="post.cover_image" :alt="post.title" loading="lazy" />
      </div>

      <!-- Content -->
      <div class="post-content" v-html="post.content"></div>

      <!-- Media -->
      <div class="post-media" v-if="post.media?.length">
        <div class="media-grid">
          <template v-for="(media, idx) in post.media" :key="media.id">
            <div class="media-item image" v-if="media.type === 'image'" @click="openPreview(idx)">
              <img :src="media.url" loading="lazy" />
            </div>
            <div class="media-item video" v-else>
              <video :src="media.url" controls preload="metadata"></video>
            </div>
          </template>
        </div>
      </div>

      <!-- Tags -->
      <div class="post-tags-bottom" v-if="post.tags">
        <span class="tag tag-tag" v-for="t in post.tags.split(',').filter(Boolean)" :key="t">#{{ t }}</span>
      </div>

      <!-- Actions -->
      <div class="post-actions">
        <button class="action-btn" :class="{ active: isLiked }" @click="handleLike" :disabled="!userStore.isLoggedIn">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" :stroke="isLiked ? '$color-primary' : 'currentColor'" stroke-width="2"><path d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"/></svg>
          {{ isLiked ? '已赞' : '点赞' }} ({{ post.like_count || 0 }})
        </button>
        <button class="action-btn" :class="{ active: isFavorited }" @click="handleFavorite" :disabled="!userStore.isLoggedIn">
          <svg width="16" height="16" viewBox="0 0 24 24" :fill="isFavorited ? '$color-accent' : 'none'" :stroke="isFavorited ? '$color-accent' : 'currentColor'" stroke-width="2"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/></svg>
          {{ isFavorited ? '已收藏' : '收藏' }}
        </button>
        <button class="action-btn" v-if="post.user?.id === userStore.userInfo?.id || userStore.userInfo?.role >= 2" @click="$router.push(`/edit-post/${post.id}`)">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"/><path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"/></svg>
          编辑
        </button>
      </div>
    </article>

    <!-- Comments -->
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
import { formatTime, formatCount } from '@/utils/format'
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

async function loadPost() {
  try {
    const res = await getPost(postId)
    post.value = res.data
    isLiked.value = false
    isFavorited.value = false
  } catch (e) {
    ElMessage.error('帖子不存在或加载失败')
  }
}

function openPreview(index) {
  const images = post.value.media?.filter(m => m.type === 'image').map(m => m.url) || []
  previewRef.value?.open(images, index)
}

async function handleLike() {
  if (!userStore.isLoggedIn) { ElMessage.warning('请先登录'); return }
  if (isLiked.value) {
    await unlikePost(postId)
    isLiked.value = false
    post.value.like_count = Math.max(0, (post.value.like_count || 0) - 1)
  } else {
    await likePost(postId)
    isLiked.value = true
    post.value.like_count = (post.value.like_count || 0) + 1
    ElMessage.success('点赞成功')
  }
}

async function handleFavorite() {
  if (!userStore.isLoggedIn) { ElMessage.warning('请先登录'); return }
  if (isFavorited.value) {
    await unfavoritePost(postId)
    isFavorited.value = false
    ElMessage.success('已取消收藏')
  } else {
    await favoritePost(postId)
    isFavorited.value = true
    ElMessage.success('收藏成功')
  }
}

onMounted(loadPost)
</script>

<style scoped lang="scss">
.post-main {
  background: $color-surface;
  border-radius: $r-lg;
  padding: 32px 36px;
  margin-bottom: 20px;
  border: 1px solid $color-border-light;
  box-shadow: $s-md;
}
.post-tags { display: flex; gap: 6px; margin-bottom: 14px; flex-wrap: wrap; }
.tag { font-size: 11px; padding: 2px 8px; border-radius: $r-md; font-weight: 500; }
.tag-category { background: $color-surface-alt; color: $color-text-muted; }
.tag-model { background: $color-primary-bg; color: $color-primary; }
.tag-top { background: $color-warning-bg; color: $color-warning; }
.tag-essence { background: rgba(255, 215, 0, 0.1); color: #b8860b; }
.tag-tag { background: $color-surface-alt; color: $color-text-muted; margin-right: 4px; }

h1 {
  font-size: 26px;
  font-weight: 800;
  color: $color-text;
  margin-bottom: 18px;
  line-height: 1.35;
  letter-spacing: -0.02em;
}

.post-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-bottom: 18px;
  border-bottom: 1px solid $color-border-light;
  margin-bottom: 20px;
}
.author-info {
  display: flex;
  align-items: center;
  gap: 10px;
  cursor: pointer;
  padding: 4px 8px;
  border-radius: $r-sm;
  transition: background $t-base;
  &:hover { background: $color-surface-alt; }
}
.author-avatar {
  width: 36px; height: 36px;
  border-radius: $r-full;
  overflow: hidden;
  flex-shrink: 0;
  img { width: 100%; height: 100%; object-fit: cover; }
  .avatar-fallback {
    width: 100%; height: 100%;
    background: linear-gradient(135deg, $color-primary, );
    color: #fff;
    display: flex; align-items: center; justify-content: center;
    font-size: 14px; font-weight: 600;
  }
}
.author-meta { display: flex; flex-direction: column; gap: 2px; }
.author-name { font-size: 14px; font-weight: 600; color: $color-text; }
.author-time { font-size: 12px; color: $color-text-disabled; }
.meta-stats {
  display: flex;
  gap: 14px;
  color: $color-text-muted;
  font-size: 13px;
  span { display: flex; align-items: center; gap: 4px; }
}

.post-cover {
  margin-bottom: 20px;
  border-radius: $r-md;
  overflow: hidden;
  img { width: 100%; height: auto; max-height: 480px; object-fit: cover; }
}

.post-content {
  color: $color-text-secondary;
  font-size: 15px;
  line-height: 1.85;
  margin-bottom: 24px;
  word-break: break-word;
  letter-spacing: 0.01em;
  img { border-radius: $r-md; margin: 12px 0; }
}
.post-media { margin-bottom: 24px; }
.media-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 10px;
}
.media-item {
  border-radius: $r-md;
  overflow: hidden;
  cursor: pointer;
  transition: transform $t-base;
  &:hover { transform: scale(1.02); }
  &.image img { width: 100%; height: 200px; object-fit: cover; display: block; }
  &.video video { width: 100%; height: 200px; display: block; }
}

.post-tags-bottom {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
  margin-bottom: 20px;
  padding-bottom: 20px;
  border-bottom: 1px solid $color-border-light;
}

.post-actions {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}
.action-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 8px 18px;
  background: $color-bg;
  border: 1px solid $color-border;
  border-radius: $r-full;
  font-size: 13px;
  color: $color-text-secondary;
  cursor: pointer;
  transition: all $t-base;
  &:hover:not(:disabled) { background: $color-primary-bg; color: $color-primary; border-color: $color-primary; }
  &:active:not(:disabled) { transform: scale(0.97); }
  &:disabled { opacity: 0.5; cursor: not-allowed; }
  &.active { background: $color-primary-bg; color: $color-primary; border-color: $color-primary; box-shadow: 0 0 12px rgba(45,106,79,0.15); }
}

.comment-wrapper {
  background: $color-surface;
  border-radius: $r-lg;
  padding: 24px 28px;
  border: 1px solid $color-border-light;
  box-shadow: $s-md;
}
</style>
