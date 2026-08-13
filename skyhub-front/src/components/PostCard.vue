<template>
  <div class="post-card" @click="$router.push(`/post/${post.id}`)">
    <div class="card-cover" v-if="post.cover_image">
      <img :src="post.cover_image" :alt="post.title" loading="lazy" />
      <div class="play-icon" v-if="hasVideo">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="white"><polygon points="5 3 19 12 5 21 5 3"/></svg>
      </div>
      <div class="card-badge" v-if="post.is_essence">
        <svg width="10" height="10" viewBox="0 0 24 24" fill="currentColor"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/></svg>
        精华
      </div>
      <div class="card-badge card-badge-top" v-if="post.is_top && !post.is_essence">
        <svg width="10" height="10" viewBox="0 0 24 24" fill="currentColor"><polyline points="18 15 12 9 6 15"/></svg>
        置顶
      </div>
    </div>
    <div class="card-body">
      <div class="card-tags" v-if="post.category?.name || post.drone_model || post.is_top">
        <span class="tag tag-category" v-if="post.category?.name">{{ post.category?.name }}</span>
        <span class="tag tag-model" v-if="post.drone_model">{{ post.drone_model }}</span>
        <span class="tag tag-top" v-if="post.is_top">置顶</span>
      </div>
      <h3 class="card-title">{{ post.title }}</h3>
      <div class="card-footer">
        <div class="card-author">
          <div class="avatar-tiny" v-if="post.user?.avatar">
            <img :src="post.user.avatar" loading="lazy" />
          </div>
          <div class="avatar-tiny avatar-placeholder" v-else>{{ post.user?.nickname?.charAt(0) || 'U' }}</div>
          <span class="author-name">{{ post.user?.nickname }}</span>
          <span class="author-time">{{ formatTime(post.created_at) }}</span>
        </div>
        <div class="card-stats">
          <span class="stat"><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>{{ formatCount(post.view_count) }}</span>
          <span class="stat"><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/></svg>{{ post.comment_count || 0 }}</span>
          <span class="stat"><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"/></svg>{{ formatCount(post.like_count || 0) }}</span>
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
  background: $bg-card;
  border-radius: $radius-lg;
  overflow: hidden;
  cursor: pointer;
  border: 1px solid $border-light;
  transition: transform $transition, box-shadow $transition, border-color $transition;
  &:hover {
    transform: translateY(-3px);
    box-shadow: $shadow-hover;
    border-color: transparent;
  }
}
.card-cover {
  position: relative;
  height: 170px;
  overflow: hidden;
  background: $bg-dark;
  img { width: 100%; height: 100%; object-fit: cover; transition: transform 0.35s cubic-bezier(0.4, 0, 0.2, 1); }
}
.post-card:hover .card-cover img { transform: scale(1.05); }
.play-icon {
  position: absolute;
  top: 50%; left: 50%;
  transform: translate(-50%, -50%);
  width: 42px; height: 42px;
  border-radius: $radius-round;
  background: rgba(0, 212, 255, 0.3);
  backdrop-filter: blur(6px);
  display: flex; align-items: center; justify-content: center;
  opacity: 0.9;
  transition: opacity $transition;
  border: 1px solid rgba(0, 212, 255, 0.4);
}
.post-card:hover .play-icon { opacity: 1; }
.card-badge {
  position: absolute;
  top: 10px; left: 10px;
  display: flex; align-items: center; gap: 4px;
  padding: 3px 8px;
  background: rgba(0, 0, 0, 0.55);
  backdrop-filter: blur(6px);
  color: #ffd700;
  font-size: 11px; font-weight: 600;
  border-radius: $radius-round;
  border: 1px solid rgba(255, 215, 0, 0.2);
}
.card-badge-top {
  color: $warning-color;
  border-color: rgba(245, 158, 11, 0.2);
}

.card-body { padding: 14px 16px 14px; }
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
  letter-spacing: -0.01em;
  transition: color $transition;
}
.post-card:hover .card-title { color: $primary-color; }

.card-tags { display: flex; gap: 5px; margin-bottom: 8px; flex-wrap: wrap; }
.tag {
  font-size: 11px;
  padding: 2px 7px;
  border-radius: $radius-xs;
  font-weight: 500;
}
.tag-category { background: $bg-hover; color: $text-muted; }
.tag-model { background: $primary-bg; color: $primary-color; }
.tag-top { background: $warning-bg; color: $warning-color; }
.tag-essence { background: rgba(255, 215, 0, 0.1); color: #b8860b; }

.card-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-top: 10px;
  border-top: 1px solid $border-light;
}
.card-author {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: $text-muted;
  min-width: 0;
}
.author-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 80px;
  font-weight: 500;
}
.author-time { color: $text-disabled; flex-shrink: 0; }
.avatar-tiny {
  width: 20px; height: 20px;
  border-radius: $radius-round;
  overflow: hidden;
  flex-shrink: 0;
  img { width: 100%; height: 100%; object-fit: cover; }
}
.avatar-placeholder {
  background: linear-gradient(135deg, $primary-color, $neon-purple);
  color: #fff;
  display: flex; align-items: center; justify-content: center;
  font-size: 10px; font-weight: 600;
}
.card-stats {
  display: flex;
  gap: 10px;
  flex-shrink: 0;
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
