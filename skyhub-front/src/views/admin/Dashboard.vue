<template>
  <div class="dashboard">
    <div class="stat-grid">
      <div class="stat-card" v-for="item in statCards" :key="item.label">
        <div class="stat-value">{{ item.value }}</div>
        <div class="stat-label">{{ item.label }}</div>
      </div>
    </div>

    <div class="dashboard-grid">
      <div class="card chart-card">
        <div class="card-title">近7天发帖趋势</div>
        <div class="bar-chart">
          <div class="bar-item" v-for="item in trend" :key="item.date">
            <div class="bar" :style="{ height: (item.count / maxCount * 140) + 'px' }"></div>
            <div class="bar-label">{{ item.date?.slice(5) }}</div>
            <div class="bar-value">{{ item.count }}</div>
          </div>
        </div>
      </div>
      <div class="card cat-card">
        <div class="card-title">板块统计</div>
        <div class="cat-stats">
          <div class="cat-item" v-for="cat in stats.categories" :key="cat.id">
            <span class="cat-name">{{ cat.name }}</span>
            <div class="cat-bar-wrap">
              <div class="cat-bar" :style="{ width: (cat.post_count / maxCatCount * 100) + '%' }"></div>
            </div>
            <span class="cat-count">{{ cat.post_count || 0 }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { getStats } from '@/api/admin'

const stats = ref({})
const statCards = computed(() => [
  { label: '用户总数', value: stats.value.user_count || 0 },
  { label: '帖子总数', value: stats.value.post_count || 0 },
  { label: '评论总数', value: stats.value.comment_count || 0 },
  { label: '今日发帖', value: stats.value.today_posts || 0 }
])
const trend = computed(() => stats.value.post_trend || [])
const maxCount = computed(() => Math.max(...trend.value.map(i => i.count), 1))
const maxCatCount = computed(() => Math.max(...(stats.value.categories || []).map(i => i.post_count || 0), 1))

onMounted(async () => { const res = await getStats(); stats.value = res.data || {} })
</script>

<style scoped lang="scss">
.stat-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
  margin-bottom: 24px;
}
.stat-card {
  background: #fff;
  border-radius: $radius-lg;
  padding: 20px;
  text-align: center;
}
.stat-value { font-size: 28px; font-weight: 600; color: $primary-color; }
.stat-label { font-size: 13px; color: $text-muted; margin-top: 4px; }

.dashboard-grid {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: 16px;
}
.card {
  background: #fff;
  border-radius: $radius-lg;
  padding: 20px;
}
.card-title {
  font-size: 14px;
  font-weight: 600;
  color: $text-primary;
  margin-bottom: 16px;
}
.bar-chart {
  display: flex;
  align-items: flex-end;
  gap: 12px;
  height: 180px;
  padding: 8px 0;
}
.bar-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  flex: 1;
}
.bar {
  background: $primary-color;
  border-radius: 4px 4px 0 0;
  min-height: 4px;
  width: 100%;
  opacity: 0.8;
  transition: opacity $transition;
  &:hover { opacity: 1; }
}
.bar-label { font-size: 11px; color: $text-disabled; margin-top: 6px; }
.bar-value { font-size: 11px; color: $text-muted; }
.cat-stats { display: flex; flex-direction: column; gap: 12px; }
.cat-item { display: flex; align-items: center; gap: 12px; }
.cat-name { width: 70px; font-size: 13px; color: $text-secondary; white-space: nowrap; }
.cat-bar-wrap { flex: 1; height: 6px; background: $bg-page; border-radius: 3px; overflow: hidden; }
.cat-bar { height: 100%; background: $primary-color; border-radius: 3px; }
.cat-count { font-size: 12px; color: $text-muted; width: 30px; text-align: right; }
</style>
