<template>
  <div class="home-page">
    <!-- Banner -->
    <div class="home-banner">
      <div class="banner-bg-shapes"></div>
      <div class="banner-content">
        <div class="banner-badge">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/></svg>
          无人机爱好者社区
        </div>
        <h1>探索天空的无限可能</h1>
        <p>分享航拍精彩瞬间，交流飞行技术心得，结识志同道合的飞友</p>
        <div class="banner-actions">
          <button class="banner-btn-primary" @click="$router.push('/create-post')">
            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
            开始发帖
          </button>
          <button class="banner-btn-secondary" @click="$router.push('/dr-models')">浏览机型库</button>
        </div>
        <div class="banner-stats">
          <span><strong>{{ stats.totalPosts || 0 }}</strong> 帖子</span>
          <span><strong>{{ stats.totalUsers || 0 }}</strong> 用户</span>
          <span><strong>{{ stats.totalComments || 0 }}</strong> 评论</span>
        </div>
      </div>
    </div>

    <!-- Categories -->
    <section class="section">
      <div class="section-header">
        <h2 class="section-title">论坛板块</h2>
        <router-link to="/search" class="link-more">查看全部 →</router-link>
      </div>
      <div class="category-grid">
        <router-link class="category-item" v-for="cat in categories" :key="cat.id" :to="`/forum/${cat.id}`">
          <div class="cat-icon-wrap">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
              <path d="M12 2L2 7l10 5 10-5-10-5z"/><path d="M2 17l10 5 10-5"/><path d="M2 12l10 5 10-5"/>
            </svg>
          </div>
          <div class="cat-name">{{ cat.name }}</div>
          <div class="cat-desc">{{ cat.description }}</div>
          <div class="cat-count">{{ formatCount(cat.post_count) }} 帖子</div>
        </router-link>
      </div>
    </section>

    <!-- Two column: Hot posts + Notices + Hot models -->
    <div class="home-grid">
      <!-- Hot Posts -->
      <section class="card">
        <div class="section-header">
          <h2 class="section-title">热门帖子</h2>
          <router-link to="/search" class="link-more">更多 →</router-link>
        </div>
        <div class="list-wrap">
          <div class="list-item" v-for="(post, index) in hotPosts" :key="post.id" @click="$router.push(`/post/${post.id}`)">
            <span class="item-index" :class="'rank-' + (index + 1)">#{{ index + 1 }}</span>
            <span class="item-title">{{ post.title }}</span>
            <span class="item-meta">
              <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>
              {{ formatCount(post.view_count) }}
            </span>
          </div>
          <div class="empty-inline" v-if="!hotPosts.length">暂无热门帖子</div>
        </div>
      </section>

      <!-- Notices -->
      <section class="card side-card">
        <div class="section-header">
          <h2 class="section-title">最新公告</h2>
          <router-link to="/notices" class="link-more">更多 →</router-link>
        </div>
        <div class="list-wrap">
          <div class="list-item" v-for="notice in notices" :key="notice.id" @click="$router.push(`/notices`)">
            <span class="notice-type-tag" :class="'type-' + notice.type">{{ notice.type === 1 ? '公告' : notice.type === 2 ? '新规' : '安全' }}</span>
            <span class="item-title">{{ notice.title }}</span>
            <span class="item-meta">{{ formatTime(notice.created_at) }}</span>
          </div>
          <div class="empty-inline" v-if="!notices.length">暂无公告</div>
        </div>
      </section>
    </div>

    <!-- Hot Models -->
    <section class="section" v-if="hotModels.length">
      <div class="section-header">
        <h2 class="section-title">热门机型</h2>
        <router-link to="/dr-models" class="link-more">查看全部 →</router-link>
      </div>
      <div class="model-grid">
        <router-link class="model-mini" v-for="(m, index) in hotModels" :key="m.id" :to="`/dr-models/${m.id}`">
          <div class="model-rank" :class="'rank-' + (index + 1)">#{{ index + 1 }}</div>
          <div class="model-brand">{{ m.brand }}</div>
          <div class="model-name">{{ m.name }}</div>
          <div class="model-meta">{{ m.category }} · {{ m.grade }}</div>
          <div class="model-price">{{ m.price ? '¥' + Number(m.price).toLocaleString() : '未定价' }}</div>
        </router-link>
      </div>
    </section>

    <!-- Latest Posts -->
    <section class="section">
      <div class="section-header">
        <h2 class="section-title">最新帖子</h2>
        <router-link to="/search" class="link-more">查看更多 →</router-link>
      </div>
      <div class="post-grid">
        <PostCard v-for="post in latestPosts" :key="post.id" :post="post" />
      </div>
      <div class="empty-inline" v-if="!latestPosts.length">暂无帖子</div>
    </section>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getCategories } from '@/api/category'
import { getPosts, getHotPosts } from '@/api/post'
import { getNotices } from '@/api/notice'
import { getHotDroneModels } from '@/api/droneModel'
import { getStats } from '@/api/admin'
import { formatTime, formatCount } from '@/utils/format'
import PostCard from '@/components/PostCard.vue'

const categories = ref([])
const hotPosts = ref([])
const latestPosts = ref([])
const notices = ref([])
const hotModels = ref([])
const stats = ref({ totalPosts: 0, totalUsers: 0, totalComments: 0 })

onMounted(async () => {
  try {
    const [catRes, hotRes, latestRes, noticeRes, modelsRes, statsRes] = await Promise.all([
      getCategories(),
      getHotPosts({ limit: 8 }),
      getPosts({ page: 1, page_size: 8 }),
      getNotices({ page: 1, page_size: 5 }),
      getHotDroneModels({ limit: 6 }),
      getStats().catch(() => ({ data: {} }))
    ])
    categories.value = catRes.data || []
    hotPosts.value = hotRes.data || []
    latestPosts.value = latestRes.data?.list || []
    notices.value = noticeRes.data?.list || []
    hotModels.value = modelsRes.data || []
    stats.value = statsRes.data || {}
  } catch (e) {
    // silent fail for homepage
  }
})
</script>

<style scoped lang="scss">
.home-banner {
  background: linear-gradient(135deg, #0a1628 0%, #0d2137 40%, #0a2a4a 70%, #061a2e 100%);
  border-radius: $r-lg;
  padding: 52px 48px;
  margin-bottom: 40px;
  position: relative;
  overflow: hidden;
  border: 1px solid rgba(45,106,79,0.15);
  box-shadow: 0 0 40px rgba(45,106,79,0.08);
}
.banner-bg-shapes {
  position: absolute;
  inset: 0;
  background:
    radial-gradient(ellipse 60% 80% at 80% 20%, rgba(45,106,79,0.12) 0%, transparent 60%),
    radial-gradient(ellipse 40% 60% at 10% 90%, rgba(183,110,121,0.08) 0%, transparent 50%);
  pointer-events: none;
}
.banner-content {
  position: relative;
  z-index: 1;
  max-width: 560px;
}
.banner-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 12px;
  background: rgba(45,106,79,0.12);
  border: 1px solid rgba(45,106,79,0.2);
  border-radius: $r-full;
  color: $color-primary;
  font-size: 12px;
  font-weight: 500;
  margin-bottom: 18px;
  backdrop-filter: blur(4px);
}
.banner-content h1 {
  font-size: 34px;
  color: #fff;
  font-weight: 800;
  margin-bottom: 12px;
  letter-spacing: -0.5px;
  line-height: 1.2;
}
.banner-content > p {
  color: rgba(255,255,255,0.65);
  font-size: 15px;
  margin-bottom: 28px;
  line-height: 1.6;
}
.banner-actions {
  display: flex;
  gap: 12px;
  margin-bottom: 28px;
}
.banner-btn-primary {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 10px 22px;
  background: linear-gradient(135deg, $color-primary, $color-primary-dark);
  color: $color-surface-alt;
  border: none;
  border-radius: $r-full;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
  transition: all $t-base;
  box-shadow: 0 0 20px rgba(45,106,79,0.3);
  &:hover { transform: translateY(-1px); box-shadow: 0 0 30px rgba(45,106,79,0.5); }
}
.banner-btn-secondary {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 10px 22px;
  background: rgba(255,255,255,0.08);
  color: rgba(255,255,255,0.85);
  border: 1px solid rgba(255,255,255,0.15);
  border-radius: $r-full;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all $t-base;
  backdrop-filter: blur(4px);
  &:hover { background: rgba(255,255,255,0.14); color: #fff; }
}
.banner-stats {
  display: flex;
  gap: 24px;
  color: rgba(255,255,255,0.5);
  font-size: 13px;
  strong { color: $color-primary; font-size: 18px; font-weight: 700; margin-right: 4px; }
}

.section { margin-bottom: 36px; }
.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}
.section-title {
  font-size: 18px;
  font-weight: 700;
  color: $color-text;
  letter-spacing: -0.01em;
}
.link-more {
  background: none;
  border: none;
  color: $color-text-muted;
  font-size: 13px;
  cursor: pointer;
  transition: color $t-base;
  &:hover { color: $color-primary; }
}

.category-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: 12px;
}
.category-item {
  background: $color-surface;
  border: 1px solid $color-border-light;
  border-radius: $r-lg;
  padding: 20px 18px;
  text-align: center;
  text-decoration: none;
  cursor: pointer;
  transition: all $t-base;
  &:hover { transform: translateY(-2px); box-shadow: $s-hover; border-color: transparent; }
}
.cat-icon-wrap {
  width: 44px; height: 44px;
  margin: 0 auto 10px;
  background: $color-primary-bg;
  border-radius: $r-md;
  display: flex; align-items: center; justify-content: center;
  color: $color-primary;
}
.cat-name { font-size: 14px; font-weight: 600; color: $color-text; margin-bottom: 4px; }
.cat-desc { font-size: 12px; color: $color-text-muted; margin-bottom: 8px; display: -webkit-box; -webkit-line-clamp: 1; -webkit-box-orient: vertical; overflow: hidden; }
.cat-count { font-size: 12px; color: $color-text-disabled; }

.home-grid {
  display: grid;
  grid-template-columns: 1fr 320px;
  gap: 16px;
  margin-bottom: 36px;
}
.card {
  background: $color-surface;
  border-radius: $r-lg;
  padding: 20px;
  border: 1px solid $color-border-light;
}
.side-card { height: fit-content; }

.list-wrap { display: flex; flex-direction: column; }
.list-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 8px;
  cursor: pointer;
  transition: background $t-base;
  border-radius: $r-sm;
  &:hover { background: $color-surface-alt; }
  &:not(:last-child) { border-bottom: 1px solid $color-border-light; }
}
.item-index {
  font-size: 13px;
  font-weight: 700;
  color: $color-text-disabled;
  width: 22px;
  flex-shrink: 0;
  &.rank-1 { color: $color-primary; }
  &.rank-2 { color: $color-primary; }
  &.rank-3 { color: $color-secondary; }
}
.item-title {
  flex: 1;
  font-size: 14px;
  color: $color-text;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.item-meta { font-size: 12px; color: $color-text-disabled; white-space: nowrap; display: flex; align-items: center; gap: 3px; }
.notice-type-tag {
  font-size: 11px;
  padding: 1px 6px;
  border-radius: $r-md;
  font-weight: 500;
  flex-shrink: 0;
  &.type-1 { background: $color-primary-bg; color: $color-primary; }
  &.type-2 { background: $color-warning-bg; color: $color-warning; }
  &.type-3 { background: $color-success-bg; color: $color-success; }
}
.empty-inline { padding: 24px; text-align: center; color: $color-text-disabled; font-size: 13px; }

.post-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(270px, 1fr));
  gap: 16px;
}

.model-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: 12px;
}
.model-mini {
  background: $color-surface;
  border: 1px solid $color-border-light;
  border-radius: $r-lg;
  padding: 14px;
  text-decoration: none;
  cursor: pointer;
  transition: all $t-base;
  position: relative;
  &:hover { transform: translateY(-2px); box-shadow: $s-hover; border-color: transparent; }
}
.model-rank {
  position: absolute;
  top: 10px; right: 10px;
  font-size: 11px;
  font-weight: 700;
  padding: 1px 6px;
  border-radius: $r-md;
  &.rank-1 { color: $color-primary; background: $color-primary-bg; }
  &.rank-2 { color: $color-primary; background: $color-primary-bg; }
  &.rank-3 { color: $color-secondary; background: $color-accent-bg; }
  &:not(.rank-1):not(.rank-2):not(.rank-3) { color: $color-text-disabled; background: $color-surface-alt; }
}
.model-mini .model-brand { font-size: 11px; color: $color-primary; font-weight: 500; margin-bottom: 4px; }
.model-mini .model-name { font-size: 14px; font-weight: 600; color: $color-text; margin-bottom: 4px; }
.model-mini .model-meta { font-size: 12px; color: $color-text-muted; margin-bottom: 6px; }
.model-mini .model-price { font-size: 15px; font-weight: 700; color: $color-warning; }

@media (max-width: 900px) {
  .home-grid { grid-template-columns: 1fr; }
  .home-banner { padding: 36px 24px; }
  .banner-content h1 { font-size: 26px; }
}
</style>
