<template>
  <div class="notices-page">
    <!-- Header -->
    <div class="page-header">
      <div class="header-back">
        <router-link to="/" class="back-btn">
          <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><polyline points="15 18 9 12 15 6"/></svg>
          返回
        </router-link>
      </div>
      <h1>公告通知</h1>
    </div>

    <!-- Notice list -->
    <div class="notice-list">
      <div class="notice-item" v-for="notice in notices" :key="notice.id">
        <div class="notice-header">
          <div class="notice-meta">
            <span class="notice-type-tag" :class="'type-' + notice.type">{{ notice.type === 1 ? '官方公告' : notice.type === 2 ? '新规通知' : '安全提醒' }}</span>
            <span class="notice-time">
              <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>
              {{ formatTime(notice.created_at) }}
            </span>
          </div>
          <span class="notice-author">{{ notice.user?.nickname }}</span>
        </div>
        <h3>{{ notice.title }}</h3>
        <div class="notice-content" v-html="notice.content"></div>
      </div>
    </div>
    <div class="empty-state" v-if="!notices.length">暂无公告</div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getNotices } from '@/api/notice'
import { formatTime } from '@/utils/format'

const notices = ref([])
onMounted(async () => { const res = await getNotices({ page: 1, page_size: 20 }); notices.value = res.data?.list || [] })
</script>

<style scoped lang="scss">
.notices-page { max-width: 800px; }

.page-header {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 24px;
}
.header-back { flex-shrink: 0; }
.back-btn {
  display: flex; align-items: center; gap: 4px;
  font-size: 13px; color: $text-muted; text-decoration: none;
  padding: 6px 10px; border-radius: $radius-sm;
  transition: all $transition;
  &:hover { background: $bg-hover; color: $text-primary; }
}
.page-header h1 { font-size: 22px; font-weight: 700; color: $text-primary; letter-spacing: -0.01em; }

.notice-list { display: flex; flex-direction: column; gap: 14px; }
.notice-item {
  background: $bg-card;
  border-radius: $radius-lg;
  padding: 24px;
  border: 1px solid $border-light;
  transition: box-shadow $transition;
  &:hover { box-shadow: $shadow-hover; }
}
.notice-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px; }
.notice-meta { display: flex; align-items: center; gap: 10px; }
.notice-type-tag {
  font-size: 11px; padding: 2px 8px; border-radius: $radius-xs; font-weight: 600;
  &.type-1 { background: $primary-bg; color: $primary-color; }
  &.type-2 { background: $accent-bg; color: $warning-color; }
  &.type-3 { background: #e6ffea; color: $success-color; }
}
.notice-time { font-size: 12px; color: $text-disabled; display: flex; align-items: center; gap: 4px; }
.notice-author { font-size: 12px; color: $text-muted; }
.notice-item h3 { font-size: 17px; font-weight: 600; color: $text-primary; margin-bottom: 12px; letter-spacing: -0.01em; }
.notice-content { color: $text-secondary; font-size: 14px; line-height: 1.85; white-space: pre-wrap; }
.empty-state { text-align: center; padding: 60px 0; color: $text-disabled; font-size: 14px; }
</style>
