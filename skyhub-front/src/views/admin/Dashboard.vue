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
  background: $color-surface;
  border-radius: $r-lg;
  padding: 20px 24px;
  border: 1px solid $color-border-light;
  text-align: center;
  transition: box-shadow $t-base;
  &:hover { box-shadow: $s-hover; }
}
.stat-value { font-size: 32px; font-weight: 800; color: $color-primary; letter-spacing: -0.02em; }
.stat-label { font-size: 13px; color: $color-text-muted; margin-top: 4px; }

.dashboard-grid {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: 16px;
}
.card {
  background: $color-surface;
  border-radius: $r-lg;
  padding: 20px;
  border: 1px solid $color-border-light;
}
.card-title {
  font-size: 14px;
  font-weight: 600;
  color: $color-text;
  margin-bottom: 18px;
  padding-bottom: 12px;
  border-bottom: 1px solid $color-border-light;
}
.bar-chart {
  display: flex;
  align-items: flex-end;
  gap: 10px;
  height: 160px;
  padding: 8px 0;
}
.bar-item { display: flex; flex-direction: column; align-items: center; flex: 1; }
.bar {
  background: linear-gradient(180deg, $color-primary, $color-primary-light);
  border-radius: 4px 4px 0 0;
  min-height: 4px;
  width: 100%;
  opacity: 0.85;
  transition: opacity $t-base, transform $t-base;
  &:hover { opacity: 1; transform: scaleY(1.03); transform-origin: bottom; }
}
.bar-label { font-size: 11px; color: $color-text-disabled; margin-top: 6px; }
.bar-value { font-size: 11px; color: $color-text-muted; margin-bottom: 4px; }
.cat-stats { display: flex; flex-direction: column; gap: 12px; }
.cat-item { display: flex; align-items: center; gap: 10px; }
.cat-name { width: 70px; font-size: 13px; color: $color-text-secondary; white-space: nowrap; }
.cat-bar-wrap { flex: 1; height: 6px; background: $color-bg; border-radius: 3px; overflow: hidden; }
.cat-bar { height: 100%; background: linear-gradient(90deg, $color-primary, $color-primary-light); border-radius: 3px; transition: width 0.5s ease; }
.cat-count { font-size: 12px; color: $color-text-muted; width: 30px; text-align: right; }
</style>
