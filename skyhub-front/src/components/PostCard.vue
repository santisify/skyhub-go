<template>
  <div class="post-card" @click="$router.push(`/post/${post.id}`)">
    <div class="card-cover" v-if="post.cover_image">
      <img :src="post.cover_image" :alt="post.title" loading="lazy" />
      <div class="play-icon" v-if="hasVideo">
        <svg width="24" height="24" viewBox="0 0 24 24" fill="white"><polygon points="5 3 19 12 5 21 5 3"/></svg>
      </div>
    </div>
    <div class="card-body">
      <h3 class="card-title">{{ post.title }}</h3>
      <div class="card-tags" v-if="post.category?.name || post.drone_model || post.is_top || post.is_essence">
        <span class="tag tag-category" v-if="post.category?.name">{{ post.category?.name }}</span>
        <span class="tag tag-model" v-if="post.drone_model">{{ post.drone_model }}</span>
        <span class="tag tag-top" v-if="post.is_top">置顶</span>
        <span class="tag tag-essence" v-if="post.is_essence">精华</span>
      </div>
      <div class="card-footer">
        <div class="card-author">
          <div class="avatar-tiny" v-if="post.user?.avatar">
            <img :src="post.user.avatar" />
          </div>
          <div class="avatar-tiny avatar-placeholder" v-else>{{ post.user?.nickname?.charAt(0) || 'U' }}</div>
          <span>{{ post.user?.nickname }}</span>
        </div>
        <div class="card-stats">
          <span class="stat"><svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>{{ formatCount(post.view_count) }}</span>
          <span class="stat"><svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/></svg>{{ post.comment_count || 0 }}</span>
          <span class="stat"><svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"/></svg>{{ post.like_count || 0 }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { formatTime, formatCount } from '@/utils/format'

const props = defineProps({
  post: { type: Object, required: true }
})

const hasVideo = computed(() => props.post.media?.some(m => m.type === 'video'))
</script>

<style scoped lang="scss">
.post-card {
  background: #fff;
  border-radius: $radius-lg;
  overflow: hidden;
  cursor: pointer;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
  &:hover {
    transform: translateY(-2px);
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.06);
  }
}
.card-cover {
  position: relative;
  height: 180px;
  overflow: hidden;
  background: $bg-dark;
  img { width: 100%; height: 100%; object-fit: cover; transition: transform 0.3s ease; }
}
.post-card:hover .card-cover img { transform: scale(1.03); }
.play-icon {
  position: absolute;
  top: 50%; left: 50%;
  transform: translate(-50%, -50%);
  width: 44px; height: 44px;
  border-radius: $radius-round;
  background: rgba(0,0,0,0.35);
  backdrop-filter: blur(8px);
  display: flex; align-items: center; justify-content: center;
}
.card-body { padding: 14px 16px 16px; }
.card-title {
  font-size: 15px;
  font-weight: 600;
  color: $text-primary;
  line-height: 1.5;
  margin-bottom: 8px;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  letter-spacing: 0.01em;
}
.card-tags { display: flex; gap: 6px; margin-bottom: 12px; flex-wrap: wrap; }
.tag {
  font-size: 11px;
  padding: 2px 8px;
  border-radius: $radius-xs;
  font-weight: 400;
}
.tag-category { background: $bg-hover; color: $text-muted; }
.tag-model { background: $primary-bg; color: $primary-color; }
.tag-top { background: #fff7e6; color: $warning-color; }
.tag-essence { background: #e6ffea; color: $success-color; }
.card-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.card-author {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: $text-muted;
}
.avatar-tiny {
  width: 20px;
  height: 20px;
  border-radius: $radius-round;
  overflow: hidden;
  flex-shrink: 0;
  img { width: 100%; height: 100%; object-fit: cover; }
}
.avatar-placeholder {
  background: $primary-bg;
  color: $primary-color;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 10px;
  font-weight: 500;
}
.card-stats {
  display: flex;
  gap: 10px;
}
.stat {
  display: flex;
  align-items: center;
  gap: 3px;
  font-size: 12px;
  color: $text-disabled;
  svg { flex-shrink: 0; }
}
</style>
