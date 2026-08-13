<template>
  <div class="dr-models-page">
    <div class="page-header">
      <h1>机型资料库</h1>
      <div class="header-actions">
        <button class="compare-btn" :class="{ active: comparing }" @click="comparing = !comparing">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="2" y="3" width="20" height="14" rx="2"/><line x1="8" y1="21" x2="16" y2="21"/><line x1="12" y1="17" x2="12" y2="21"/></svg>
          对比
        </button>
      </div>
    </div>

    <!-- Filters -->
    <div class="filter-bar">
      <div class="filter-tabs">
        <button class="filter-tab" :class="{ active: filter === '' }" @click="filter = ''; loadModels()">全部</button>
        <button class="filter-tab" v-for="brand in brands" :key="brand" :class="{ active: filter === brand }" @click="filter = brand; loadModels()">{{ brand }}</button>
      </div>
      <div class="sort-select">
        <select v-model="sortBy" @change="loadModels()">
          <option value="popular">热门排序</option>
          <option value="newest">最新上架</option>
          <option value="price_asc">价格从低到高</option>
          <option value="price_desc">价格从高到低</option>
        </select>
      </div>
    </div>

    <!-- Models grid -->
    <div class="models-grid" v-if="!loading && models.length">
      <div class="model-card" v-for="model in models" :key="model.id">
        <div class="model-rank-badge" v-if="model.rank">
          <span class="rank-number">#{{ model.rank }}</span>
          <span class="rank-label">热门</span>
        </div>
        <router-link :to="`/dr-models/${model.id}`" class="model-link">
          <div class="model-image" :style="model.image ? `background-image:url(${model.image})` : ''">
            <div class="model-placeholder" v-if="!model.image">
              <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M12 2L2 7l10 5 10-5-10-5z"/><path d="M2 17l10 5 10-5"/><path d="M2 12l10 5 10-5"/></svg>
            </div>
          </div>
          <div class="model-info">
            <span class="model-brand">{{ model.brand }}</span>
            <span class="model-name">{{ model.name }}</span>
            <span class="model-category">{{ model.category }}</span>
            <div class="model-tags">
              <span class="model-tag" v-if="model.grade">{{ model.grade }}</span>
              <span class="model-tag model-tag-price" v-if="model.price">¥{{ Number(model.price).toLocaleString() }}</span>
            </div>
          </div>
        </router-link>
        <div class="model-actions" v-if="comparing">
          <button class="compare-check" :class="{ active: compareList.includes(model.id) }" @click.stop="toggleCompare(model.id)">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><polyline points="20 6 9 17 4 12"/></svg>
          </button>
        </div>
      </div>
    </div>

    <div class="empty-state" v-if="!loading && !models.length">暂无机型数据</div>
    <div class="loading-state" v-if="loading">
      <div class="skeleton-card" v-for="i in 6" :key="i"></div>
    </div>

    <el-pagination
      v-if="total > pageSize"
      :current-page="page"
      :page-size="pageSize"
      :total="total"
      layout="prev, pager, next"
      @current-change="handlePage"
      style="justify-content: center; margin-top: 24px;"
    />

    <ModelCompare v-model:visible="compareVisible" :models="compareModels" @close="compareVisible = false" />
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { getDroneModels, getDroneBrands } from '@/api/droneModel'
import ModelCompare from '@/components/ModelCompare.vue'

const models = ref([])
const brands = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 12
const loading = ref(true)
const filter = ref('')
const sortBy = ref('popular')
const compareList = ref([])
const compareVisible = ref(false)
const comparing = ref(false)

const compareModels = computed(() => models.value.filter(m => compareList.value.includes(m.id)))

async function loadModels() {
  loading.value = true
  try {
    const params = { page: page.value, page_size: pageSize, sort: sortBy.value }
    if (filter.value) params.brand = filter.value
    const res = await getDroneModels(params)
    models.value = res.data?.list || []
    total.value = res.data?.total || 0
  } catch (e) {
    models.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

async function loadBrands() {
  try {
    const res = await getDroneBrands()
    brands.value = res.data || []
  } catch (e) { /* silent */ }
}

function handlePage(p) { page.value = p; loadModels() }
function toggleCompare(id) {
  const idx = compareList.value.indexOf(id)
  if (idx >= 0) compareList.value.splice(idx, 1)
  else compareList.value.push(id)
}
watch(comparing, (val) => { if (!val) compareList.value = [] })

onMounted(async () => {
  await Promise.all([loadModels(), loadBrands()])
})
</script>

<style scoped lang="scss">
.dr-models-page { padding-top: 8px; }
.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 24px;
}
.page-header h1 { font-size: 22px; font-weight: 800; color: $color-text; letter-spacing: -0.5px; }
.compare-btn {
  display: inline-flex; align-items: center; gap: 6px;
  padding: 7px 16px;
  background: $color-surface;
  border: 1px solid $color-border;
  border-radius: $r-full;
  font-size: 13px; font-weight: 500;
  color: $color-text-secondary;
  cursor: pointer;
  transition: all $t-base;
  &:hover { border-color: $color-primary; color: $color-primary; }
  &.active { background: $color-primary-bg; border-color: $color-primary; color: $color-primary; }
}

.filter-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;
  padding: 12px 16px;
  background: $color-surface;
  border-radius: $r-md;
  border: 1px solid $color-border-light;
  flex-wrap: wrap;
  gap: 12px;
}
.filter-tabs { display: flex; gap: 6px; flex-wrap: wrap; }
.filter-tab {
  padding: 5px 14px;
  background: none;
  border: 1px solid $color-border;
  border-radius: $r-full;
  font-size: 13px;
  color: $color-text-muted;
  cursor: pointer;
  transition: all $t-base;
  &:hover { border-color: $color-primary; color: $color-primary; }
  &.active { background: $color-primary; border-color: $color-primary; color: $color-surface-alt; font-weight: 600; }
}
.sort-select select {
  padding: 5px 10px;
  border: 1px solid $color-border;
  border-radius: $r-sm;
  font-size: 13px;
  color: $color-text-secondary;
  background: $color-surface;
  cursor: pointer;
  outline: none;
  &:focus { border-color: $color-primary; }
}

.models-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 16px;
}
.model-card {
  background: $color-surface;
  border-radius: $r-lg;
  overflow: hidden;
  border: 1px solid $color-border-light;
  transition: all $t-base;
  position: relative;
  &:hover { transform: translateY(-3px); box-shadow: $s-hover; border-color: transparent; }
}
.model-rank-badge {
  position: absolute;
  top: 10px; right: 10px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
  z-index: 2;
  .rank-number { font-size: 16px; font-weight: 800; color: $color-primary; text-shadow: 0 0 10px rgba(45,106,79,0.4); }
  .rank-label { font-size: 9px; padding: 1px 4px; background: $color-primary-bg; color: $color-primary; border-radius: $r-md; font-weight: 600; }
}
.model-link { text-decoration: none; display: block; }
.model-image {
  height: 140px;
  background: linear-gradient(135deg, $color-surface-alt, $color-surface-alt);
  background-size: cover;
  background-position: center;
  display: flex;
  align-items: center;
  justify-content: center;
}
.model-placeholder {
  color: rgba(45,106,79,0.3);
  display: flex;
  align-items: center;
  justify-content: center;
}
.model-info { padding: 12px 14px; }
.model-brand { font-size: 11px; color: $color-primary; font-weight: 500; display: block; margin-bottom: 2px; }
.model-name { font-size: 14px; font-weight: 600; color: $color-text; display: block; margin-bottom: 4px; }
.model-category { font-size: 12px; color: $color-text-muted; display: block; margin-bottom: 6px; }
.model-tags { display: flex; gap: 4px; flex-wrap: wrap; }
.model-tag {
  font-size: 11px;
  padding: 1px 6px;
  background: $color-surface-alt;
  color: $color-text-muted;
  border-radius: $r-md;
}
.model-tag-price { background: $color-accent-bg; color: $color-warning; font-weight: 600; }

.model-actions { padding: 0 14px 12px; }
.compare-check {
  width: 28px; height: 28px;
  border-radius: $r-full;
  border: 1px solid $color-border;
  background: $color-surface;
  color: $color-text-disabled;
  cursor: pointer;
  display: flex; align-items: center; justify-content: center;
  transition: all $t-base;
  &:hover { border-color: $color-primary; color: $color-primary; }
  &.active { background: $color-primary; border-color: $color-primary; color: $color-surface-alt; }
}

.empty-state { text-align: center; padding: 60px 0; color: $color-text-disabled; font-size: 14px; }
.loading-state { display: grid; grid-template-columns: repeat(auto-fill, minmax(200px, 1fr)); gap: 16px; }
.skeleton-card {
  height: 220px;
  background: linear-gradient(90deg, $color-surface-alt 25%, $color-bg 50%, $color-surface-alt 75%);
  background-size: 200% 100%;
  animation: shimmer 1.5s infinite;
  border-radius: $r-lg;
}
@keyframes shimmer { 0% { background-position: 200% 0; } 100% { background-position: -200% 0; } }

@media (max-width: 768px) {
  .models-grid { grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); }
}
</style>
