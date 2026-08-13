<template>
  <div class="notices-page">
    <div class="notices-header">
      <router-link to="/" class="back-btn">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><polyline points="15 18 9 12 15 6"/></svg>
        返回
      </router-link>
      <h1>公告</h1>
    </div>

    <div class="notices-list" v-if="notices.length">
      <div class="notice-card" v-for="notice in notices" :key="notice.id" @click="$router.push(`/post/${notice.id}`)">
        <div class="notice-type" :class="'type-' + notice.type">
          {{ notice.type === 1 ? '公告' : notice.type === 2 ? '新规' : '安全' }}
        </div>
        <div class="notice-content">
          <span class="notice-title">{{ notice.title }}</span>
          <span class="notice-time">{{ formatTime(notice.created_at) }}</span>
        </div>
      </div>
    </div>
    <div class="empty-state" v-else-if="!loading">暂无公告</div>
    <div class="loading-state" v-if="loading">
      <div class="skeleton" v-for="i in 3" :key="i"></div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getNotices } from '@/api/notice'
import { formatTime } from '@/utils/format'

const notices = ref([])
const loading = ref(true)

onMounted(async () => {
  try {
    const res = await getNotices({ page: 1, page_size: 20 })
    notices.value = res.data?.list || []
  } catch (e) {
    notices.value = []
  } finally {
    loading.value = false
  }
})
</script>

<style scoped lang="scss">
.notices-page { padding-top: 8px; }
.notices-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 24px;
  padding: 16px 20px;
  background: linear-gradient(135deg, #0a1628, #0d2137);
  border-radius: $radius-lg;
  border: 1px solid rgba(0, 212, 255, 0.15);
  box-shadow: 0 0 24px rgba(0, 212, 255, 0.06);
}
.back-btn {
  display: flex; align-items: center; gap: 4px;
  font-size: 13px; color: rgba(255,255,255,0.5); text-decoration: none;
  padding: 6px 10px; border-radius: $radius-sm;
  transition: all $transition;
  &:hover { background: rgba(255,255,255,0.06); color: rgba(255,255,255,0.8); }
}
.notices-header h1 { font-size: 18px; font-weight: 700; color: #fff; margin: 0; }

.notices-list { display: flex; flex-direction: column; gap: 12px; }
.notice-card {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 16px 20px;
  background: $bg-card;
  border-radius: $radius-lg;
  border: 1px solid $border-light;
  cursor: pointer;
  transition: all $transition;
  &:hover { transform: translateX(4px); box-shadow: $shadow-hover; border-color: transparent; }
}
.notice-type {
  font-size: 11px;
  padding: 3px 8px;
  border-radius: $radius-xs;
  font-weight: 600;
  flex-shrink: 0;
  &.type-1 { background: $primary-bg; color: $primary-color; }
  &.type-2 { background: $warning-bg; color: $warning-color; }
  &.type-3 { background: $success-bg; color: $success-color; }
}
.notice-content { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 4px; }
.notice-title { font-size: 14px; font-weight: 500; color: $text-primary; }
.notice-time { font-size: 12px; color: $text-disabled; }

.empty-state { text-align: center; padding: 60px 0; color: $text-disabled; font-size: 14px; }
.loading-state { display: flex; flex-direction: column; gap: 12px; }
.skeleton {
  height: 60px;
  background: linear-gradient(90deg, $bg-hover 25%, $bg-page 50%, $bg-hover 75%);
  background-size: 200% 100%;
  animation: shimmer 1.5s infinite;
  border-radius: $radius-lg;
}
@keyframes shimmer {
  0% { background-position: 200% 0; }
  100% { background-position: -200% 0; }
}
</style>
