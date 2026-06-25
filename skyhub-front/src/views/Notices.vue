<template>
  <div class="notices-page">
    <h1>公告通知</h1>
    <div class="notice-list">
      <div class="notice-item" v-for="notice in notices" :key="notice.id">
        <div class="notice-header">
          <span class="notice-type-tag" :class="'type-' + notice.type">{{ notice.type === 1 ? '官方公告' : notice.type === 2 ? '新规通知' : '安全提醒' }}</span>
          <span class="notice-time">{{ formatTime(notice.created_at) }}</span>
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
h1 { font-size: 24px; font-weight: 600; color: $text-primary; margin-bottom: 24px; }
.notice-list { display: flex; flex-direction: column; gap: 12px; }
.notice-item {
  background: #fff;
  border-radius: $radius-lg;
  padding: 24px;
}
.notice-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 10px; }
.notice-type-tag {
  font-size: 11px;
  padding: 2px 8px;
  border-radius: $radius-xs;
  &.type-1 { background: $primary-bg; color: $primary-color; }
  &.type-2 { background: #fff7e6; color: $warning-color; }
  &.type-3 { background: #e6ffea; color: $success-color; }
}
.notice-time { font-size: 12px; color: $text-disabled; }
h3 { font-size: 16px; font-weight: 600; color: $text-primary; margin-bottom: 10px; }
.notice-content { color: $text-secondary; font-size: 14px; line-height: 1.8; white-space: pre-wrap; }
.empty-state { text-align: center; padding: 60px 0; color: $text-disabled; font-size: 14px; }
</style>
