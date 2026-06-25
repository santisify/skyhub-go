<template>
  <div class="home-page">
    <!-- Static Banner -->
    <div class="home-banner">
      <div class="banner-content">
        <h1>探索天空的无限可能</h1>
        <p>分享航拍精彩瞬间，交流飞行技术心得</p>
        <button class="banner-btn" @click="$router.push('/create-post')">开始发帖</button>
      </div>
    </div>

    <!-- Categories -->
    <section class="section">
      <h2 class="section-title">论坛板块</h2>
      <div class="category-grid">
        <div class="category-item" v-for="cat in categories" :key="cat.id" @click="$router.push(`/forum/${cat.id}`)">
          <div class="cat-icon">
            <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
              <path d="M12 2L2 7l10 5 10-5-10-5z"/><path d="M2 17l10 5 10-5"/><path d="M2 12l10 5 10-5"/>
            </svg>
          </div>
          <div class="cat-name">{{ cat.name }}</div>
          <div class="cat-desc">{{ cat.description }}</div>
          <div class="cat-count">{{ cat.post_count || 0 }} 帖子</div>
        </div>
      </div>
    </section>

    <!-- Hot Models -->
    <section class="section" v-if="hotModels.length">
      <div class="section-header-row">
        <h2 class="section-title">热门机型</h2>
        <button class="link-more" @click="$router.push('/dr-models')">查看全部 →</button>
      </div>
      <div class="model-grid">
        <div class="model-mini" v-for="m in hotModels" :key="m.id" @click="$router.push(`/dr-models/${m.id}`)">
          <div class="model-brand">{{ m.brand }}</div>
          <div class="model-name">{{ m.name }}</div>
          <div class="model-meta">{{ m.category }} · {{ m.grade }}</div>
          <div class="model-price">{{ m.price ? '¥' + Number(m.price).toLocaleString() : '' }}</div>
        </div>
      </div>
    </section>

    <!-- Hot + Notices -->
    <div class="home-dual">
      <section class="section flex-1">
        <h2 class="section-title">热门帖子</h2>
        <div class="list-wrap">
          <div class="list-item" v-for="post in hotPosts" :key="post.id" @click="$router.push(`/post/${post.id}`)">
            <span class="item-title">{{ post.title }}</span>
            <span class="item-meta">{{ post.view_count }} 浏览</span>
          </div>
          <div class="empty-inline" v-if="!hotPosts.length">暂无热门帖子</div>
        </div>
      </section>
      <section class="section side-section">
        <h2 class="section-title">最新公告</h2>
        <div class="list-wrap">
          <div class="list-item" v-for="notice in notices" :key="notice.id">
            <span class="notice-type-tag" :class="'type-' + notice.type">{{ notice.type === 1 ? '公告' : notice.type === 2 ? '新规' : '安全' }}</span>
            <span class="item-title">{{ notice.title }}</span>
            <span class="item-meta">{{ formatTime(notice.created_at) }}</span>
          </div>
          <div class="empty-inline" v-if="!notices.length">暂无公告</div>
        </div>
      </section>
    </div>

    <!-- Latest Posts -->
    <section class="section">
      <div class="section-header-row">
        <h2 class="section-title">最新帖子</h2>
        <button class="link-more" @click="$router.push('/search')">查看更多 →</button>
      </div>
      <div class="post-grid">
        <PostCard v-for="post in latestPosts" :key="post.id" :post="post" />
      </div>
    </section>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getCategories } from '@/api/category'
import { getPosts, getHotPosts } from '@/api/post'
import { getNotices } from '@/api/notice'
import { getHotDroneModels } from '@/api/droneModel'
import { formatTime } from '@/utils/format'
import PostCard from '@/components/PostCard.vue'

const categories = ref([])
const hotPosts = ref([])
const latestPosts = ref([])
const notices = ref([])
const hotModels = ref([])

onMounted(async () => {
  const [catRes, hotRes, latestRes, noticeRes, modelsRes] = await Promise.all([
    getCategories(), getHotPosts({ limit: 8 }), getPosts({ page: 1, page_size: 8 }), getNotices({ page: 1, page_size: 5 }), getHotDroneModels({ limit: 6 })
  ])
  categories.value = catRes.data || []
  hotPosts.value = hotRes.data || []
  latestPosts.value = latestRes.data?.list || []
  notices.value = noticeRes.data?.list || []
  hotModels.value = modelsRes.data || []
})
</script>

<style scoped lang="scss">
.home-banner {
  background: linear-gradient(135deg, $primary-color 0%, #0958d9 100%);
  border-radius: $radius-lg;
  padding: 48px 40px;
  margin-bottom: 40px;
  position: relative;
  overflow: hidden;
  &::after {
    content: '';
    position: absolute;
    top: -50%;
    right: -10%;
    width: 400px;
    height: 400px;
    background: radial-gradient(circle, rgba(255,255,255,0.1) 0%, transparent 70%);
    border-radius: 50%;
  }
}
.banner-content {
  position: relative;
  z-index: 1;
  h1 { font-size: 32px; color: #fff; font-weight: 600; margin-bottom: 10px; letter-spacing: -0.5px; }
  p { color: rgba(255,255,255,0.8); font-size: 16px; margin-bottom: 24px; }
}
.banner-btn {
  padding: 10px 24px;
  background: #fff;
  color: $primary-color;
  border: none;
  border-radius: $radius-round;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all $transition;
  &:hover { transform: translateY(-1px); box-shadow: 0 4px 12px rgba(0,0,0,0.15); }
}

.section { margin-bottom: 36px; }
.section-title {
  font-size: 18px;
  font-weight: 700;
  color: $text-primary;
  margin-bottom: 16px;
  letter-spacing: -0.01em;
}
.section-header-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
  .section-title { margin-bottom: 0; }
}
.link-more {
  background: none;
  border: none;
  color: $text-muted;
  font-size: 13px;
  cursor: pointer;
  &:hover { color: $primary-color; }
}

.category-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(170px, 1fr));
  gap: 12px;
}
.category-item {
  background: #fff;
  border-radius: $radius-lg;
  padding: 20px;
  text-align: center;
  cursor: pointer;
  transition: all 0.2s;
  &:hover { transform: translateY(-2px); box-shadow: 0 8px 24px rgba(0,0,0,0.06); }
}
.cat-icon { color: $primary-color; margin-bottom: 10px; display: flex; justify-content: center; }
.cat-name { font-size: 14px; font-weight: 600; color: $text-primary; margin-bottom: 4px; }
.cat-desc { font-size: 12px; color: $text-muted; margin-bottom: 6px; display: -webkit-box; -webkit-line-clamp: 1; -webkit-box-orient: vertical; overflow: hidden; }
.cat-count { font-size: 12px; color: $text-disabled; }

.home-dual {
  display: flex;
  gap: 20px;
  margin-bottom: 36px;
}
.flex-1 { flex: 1; }
.side-section { width: 340px; flex: none; }

.list-wrap {
  background: #fff;
  border-radius: $radius-lg;
  overflow: hidden;
}
.list-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 16px;
  cursor: pointer;
  transition: background $transition;
  &:hover { background: $bg-hover; }
  &:not(:last-child) { border-bottom: 1px solid $border-light; }
}
.item-title {
  flex: 1;
  font-size: 14px;
  color: $text-primary;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.item-meta { font-size: 12px; color: $text-disabled; white-space: nowrap; }
.notice-type-tag {
  font-size: 11px;
  padding: 1px 6px;
  border-radius: $radius-xs;
  flex-shrink: 0;
  &.type-1 { background: $primary-bg; color: $primary-color; }
  &.type-2 { background: #fff7e6; color: $warning-color; }
  &.type-3 { background: #e6ffea; color: $success-color; }
}
.empty-inline { padding: 24px; text-align: center; color: $text-disabled; font-size: 13px; }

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
  background: #fff;
  border-radius: $radius-lg;
  padding: 16px;
  cursor: pointer;
  transition: all 0.2s;
  &:hover { transform: translateY(-2px); box-shadow: 0 8px 24px rgba(0,0,0,0.06); }
}
.model-mini .model-brand { font-size: 11px; color: $primary-color; font-weight: 500; margin-bottom: 4px; }
.model-mini .model-name { font-size: 14px; font-weight: 600; color: $text-primary; margin-bottom: 4px; }
.model-mini .model-meta { font-size: 12px; color: $text-muted; margin-bottom: 6px; }
.model-mini .model-price { font-size: 15px; font-weight: 700; color: $primary-color; }
</style>
