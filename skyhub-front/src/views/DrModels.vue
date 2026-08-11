<template>
  <div class="dr-models-page">
    <!-- Header -->
    <div class="page-header">
      <div class="header-left">
        <h1>机型资料库</h1>
        <p>探索主流无人机参数配置，找到最适合你的飞行伙伴</p>
      </div>
      <button class="compare-btn" @click="showCompare = true" :disabled="compareList.length < 2">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M16 3h5v5"/><path d="M8 3H3v5"/><path d="M12 22v-8.3a4 4 0 0 0-1.172-2.872L3 3"/><path d="m15 9 6-6"/></svg>
        对比 ({{ compareList.length }})
      </button>
    </div>

    <!-- Hot Models -->
    <section class="section" v-if="hotModels.length">
      <h2 class="section-title">热门机型</h2>
      <div class="hot-grid">
        <router-link class="hot-card" v-for="m in hotModels" :key="m.id" :to="`/dr-models/${m.id}`">
          <div class="hot-rank">#{{ hotModels.indexOf(m) + 1 }}</div>
          <div class="hot-info">
            <div class="hot-name">{{ m.name }}</div>
            <div class="hot-meta">{{ m.brand }} · {{ m.category }}</div>
          </div>
          <div class="hot-stats">
            <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/></svg>
            <span>{{ m.user_count || 0 }}人持有</span>
          </div>
        </router-link>
      </div>
    </section>

    <!-- Filter -->
    <ModelFilter v-model="filter" :brands="brands" />

    <!-- Model Grid -->
    <div class="model-grid">
      <div class="model-card" v-for="m in models" :key="m.id">
        <div class="card-top">
          <div class="card-brand-tag">{{ m.brand }}</div>
          <button class="compare-toggle" :class="{ selected: compareList.includes(m.id) }" @click.stop="toggleCompare(m.id)" :title="compareList.includes(m.id) ? '取消对比' : '加入对比'" aria-label="加入对比">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M16 3h5v5"/><path d="M8 3H3v5"/><path d="M12 22v-8.3a4 4 0 0 0-1.172-2.872L3 3"/><path d="m15 9 6-6"/></svg>
          </button>
        </div>
        <div class="card-body" @click="$router.push(`/dr-models/${m.id}`)">
          <h3 class="card-name">{{ m.name }}</h3>
          <div class="card-tags">
            <span class="tag">{{ m.category }}</span>
            <span class="tag">{{ m.grade }}</span>
          </div>
          <div class="card-price">{{ formatPrice(m.price) }}</div>
          <div class="card-specs">
            <div class="spec"><span class="spec-val">{{ m.max_flight_time || '-' }}</span><span class="spec-label">续航(分)</span></div>
            <div class="spec"><span class="spec-val">{{ m.weight || '-' }}</span><span class="spec-label">重量(g)</span></div>
            <div class="spec"><span class="spec-val">{{ m.max_speed || '-' }}</span><span class="spec-label">速度(km/h)</span></div>
          </div>
          <div class="card-features">
            <span v-if="m.gps" class="feat yes">GPS</span>
            <span v-if="m.obstacle_avoid" class="feat yes">避障</span>
            <span v-if="m.foldable" class="feat yes">折叠</span>
            <span v-if="m.waterproof" class="feat yes">防水</span>
          </div>
        </div>
      </div>
    </div>

    <div class="empty-state" v-if="!loading && !models.length">暂无符合条件的机型</div>
    <el-pagination
      v-if="total > pageSize"
      :current-page="page"
      :page-size="pageSize"
      :total="total"
      layout="prev, pager, next"
      @current-change="handlePage"
      style="justify-content:center;margin-top:24px;"
    />

    <!-- Compare Dialog -->
    <ModelCompare v-model="showCompare" :model-ids="compareList" @clear="compareList = []" />
  </div>
</template>

<script setup>
import { ref, reactive, watch, onMounted } from 'vue'
import { getDroneModels, getHotDroneModels, getDroneBrands } from '@/api/droneModel'
import ModelFilter from '@/components/ModelFilter.vue'
import ModelCompare from '@/components/ModelCompare.vue'

const models = ref([])
const hotModels = ref([])
const brands = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 12
const loading = ref(false)
const showCompare = ref(false)
const compareList = ref([])
let filter = reactive({ brand: '', category: '', grade: '', priceRange: '' })

function formatPrice(p) {
  if (!p) return '未定价'
  return '¥' + Number(p).toLocaleString()
}

function toggleCompare(id) {
  const idx = compareList.value.indexOf(id)
  if (idx >= 0) compareList.value.splice(idx, 1)
  else if (compareList.value.length < 4) compareList.value.push(id)
}

async function loadModels() {
  loading.value = true
  const params = { page: page.value, page_size: pageSize, order_by: 'popular' }
  if (filter.brand) params.brand = filter.brand
  if (filter.category) params.category = filter.category
  if (filter.grade) params.grade = filter.grade
  if (filter.priceRange) {
    const [min, max] = filter.priceRange.split('-')
    params.min_price = min
    params.max_price = max
  }
  const res = await getDroneModels(params)
  models.value = res.data?.list || []
  total.value = res.data?.total || 0
  loading.value = false
}

function handlePage(p) { page.value = p; loadModels() }

watch(filter, () => { page.value = 1; loadModels() }, { deep: true })

onMounted(async () => {
  const [brandsRes, hotRes] = await Promise.all([getDroneBrands(), getHotDroneModels({ limit: 6 })])
  brands.value = brandsRes.data || []
  hotModels.value = hotRes.data || []
  loadModels()
})
</script>

<style scoped lang="scss">
.page-header {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  margin-bottom: 28px;
}
.header-left h1 { font-size: 26px; font-weight: 800; color: $text-primary; margin-bottom: 4px; letter-spacing: -0.02em; }
.header-left p { color: $text-muted; font-size: 14px; }

.compare-btn {
  display: flex; align-items: center; gap: 6px;
  padding: 8px 16px;
  background: $bg-card;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  font-size: 13px; font-weight: 500; color: $text-secondary;
  cursor: pointer;
  transition: all $transition;
  white-space: nowrap;
  &:hover:not(:disabled) { border-color: $primary-color; color: $primary-color; }
  &:disabled { opacity: 0.4; cursor: not-allowed; }
}

.section { margin-bottom: 28px; }
.section-title {
  font-size: 18px;
  font-weight: 700;
  color: $text-primary;
  margin-bottom: 14px;
}

.hot-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 10px;
}
.hot-card {
  display: flex; align-items: center; gap: 14px;
  background: $bg-card;
  border: 1px solid $border-light;
  border-radius: $radius;
  padding: 14px 18px;
  text-decoration: none;
  transition: all $transition;
  &:hover { transform: translateY(-1px); box-shadow: $shadow-hover; border-color: transparent; }
}
.hot-rank {
  font-size: 18px; font-weight: 800;
  color: $primary-color;
  min-width: 32px;
}
.hot-info { flex: 1; min-width: 0; }
.hot-name { font-size: 14px; font-weight: 600; color: $text-primary; }
.hot-meta { font-size: 12px; color: $text-muted; margin-top: 2px; }
.hot-stats { font-size: 12px; color: $text-disabled; display: flex; align-items: center; gap: 4px; white-space: nowrap; }

.model-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 14px;
}
.model-card {
  background: $bg-card;
  border: 1px solid $border-light;
  border-radius: $radius-lg;
  overflow: hidden;
  transition: all $transition;
  position: relative;
  &:hover { transform: translateY(-2px); box-shadow: $shadow-hover; border-color: transparent; }
}
.card-top {
  display: flex; align-items: center; justify-content: space-between;
  padding: 14px 16px 0;
}
.card-brand-tag {
  font-size: 11px; padding: 2px 8px;
  background: $primary-bg; color: $primary-color;
  border-radius: $radius-round; font-weight: 600;
}
.compare-toggle {
  width: 28px; height: 28px;
  display: flex; align-items: center; justify-content: center;
  background: none; border: 1px solid $border-color;
  border-radius: $radius-xs; color: $text-disabled;
  cursor: pointer; transition: all $transition;
  &:hover { border-color: $primary-color; color: $primary-color; }
  &.selected { background: $primary-color; border-color: $primary-color; color: #fff; }
}
.card-body { padding: 10px 16px 16px; cursor: pointer; }
.card-name { font-size: 16px; font-weight: 700; color: $text-primary; margin-bottom: 6px; }
.card-tags { display: flex; gap: 4px; margin-bottom: 8px; }
.tag { font-size: 11px; padding: 1px 6px; background: $bg-hover; color: $text-muted; border-radius: $radius-xs; }
.card-price { font-size: 18px; font-weight: 700; color: $accent-color; margin-bottom: 12px; }
.card-specs { display: flex; gap: 16px; margin-bottom: 10px; }
.spec { display: flex; flex-direction: column; align-items: center; }
.spec-val { font-size: 14px; font-weight: 600; color: $text-primary; }
.spec-label { font-size: 11px; color: $text-disabled; }
.card-features { display: flex; gap: 4px; flex-wrap: wrap; }
.feat { font-size: 11px; padding: 1px 6px; border-radius: $radius-xs; &.yes { background: #e6ffea; color: $success-color; } }
.empty-state { text-align: center; padding: 60px 0; color: $text-disabled; font-size: 14px; }

@media (max-width: 768px) {
  .page-header { flex-direction: column; align-items: flex-start; gap: 12px; }
  .hot-grid { grid-template-columns: 1fr; }
  .model-grid { grid-template-columns: repeat(auto-fill, minmax(160px, 1fr)); gap: 10px; }
}
</style>
