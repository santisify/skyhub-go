<template>
  <div class="dr-model-detail">
    <div class="back-row">
      <router-link to="/dr-models" class="back-btn">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="15 18 9 12 15 6"/></svg>
        返回机型库
      </router-link>
    </div>

    <div class="detail-card" v-if="model">
      <div class="detail-hero" :style="model.image ? `background-image:url(${model.image})` : ''">
        <div class="hero-placeholder" v-if="!model.image">
          <svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M12 2L2 7l10 5 10-5-10-5z"/><path d="M2 17l10 5 10-5"/><path d="M2 12l10 5 10-5"/></svg>
        </div>
        <div class="hero-overlay"></div>
        <div class="hero-info">
          <span class="hero-brand">{{ model.brand }}</span>
          <h1>{{ model.name }}</h1>
          <div class="hero-meta">
            <span class="meta-item"><svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="2" y="3" width="20" height="14" rx="2"/><line x1="8" y1="21" x2="16" y2="21"/><line x1="12" y1="17" x2="12" y2="21"/></svg>{{ model.category }}</span>
            <span class="meta-item" v-if="model.grade"><svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/></svg>{{ model.grade }}</span>
            <span class="meta-item price" v-if="model.price">¥{{ Number(model.price).toLocaleString() }}</span>
          </div>
        </div>
      </div>

      <div class="detail-body">
        <div class="detail-specs">
          <h3>规格参数</h3>
          <div class="specs-grid">
            <div class="spec-item" v-if="model.weight"><span class="spec-label">重量</span><span class="spec-value">{{ model.weight }}</span></div>
            <div class="spec-item" v-if="model.max_flight_time"><span class="spec-label">飞行时间</span><span class="spec-value">{{ model.max_flight_time }}</span></div>
            <div class="spec-item" v-if="model.max_range"><span class="spec-label">控制距离</span><span class="spec-value">{{ model.max_range }}</span></div>
            <div class="spec-item" v-if="model.max_altitude"><span class="spec-label">最大高度</span><span class="spec-value">{{ model.max_altitude }}</span></div>
            <div class="spec-item" v-if="model.camera"><span class="spec-label">相机</span><span class="spec-value">{{ model.camera }}</span></div>
            <div class="spec-item" v-if="model.features"><span class="spec-label">特点</span><span class="spec-value">{{ model.features }}</span></div>
          </div>
        </div>

        <div class="detail-desc" v-if="model.description">
          <h3>简介</h3>
          <p>{{ model.description }}</p>
        </div>

        <div class="detail-users" v-if="modelUsers.length">
          <h3>持有者 ({{ modelUsers.length }})</h3>
          <div class="users-list">
            <div class="user-chip" v-for="u in modelUsers" :key="u.id">
              <div class="chip-avatar">
                <img v-if="u.avatar" :src="u.avatar" />
                <div v-else>{{ u.nickname?.charAt(0) }}</div>
              </div>
              <span>{{ u.nickname }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div class="loading-state" v-if="loading">
      <div class="skeleton-hero"></div>
      <div class="skeleton-block"></div>
      <div class="skeleton-block"></div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { getDroneModel, getModelUsers } from '@/api/droneModel'

const route = useRoute()
const modelId = route.params.id
const model = ref(null)
const modelUsers = ref([])
const loading = ref(true)

onMounted(async () => {
  try {
    const [modelRes, usersRes] = await Promise.all([
      getDroneModel(modelId),
      getModelUsers(modelId).catch(() => ({ data: [] }))
    ])
    model.value = modelRes.data
    modelUsers.value = usersRes.data || []
  } catch (e) {
    // error handled
  } finally {
    loading.value = false
  }
})
</script>

<style scoped lang="scss">
.dr-model-detail { padding-top: 8px; }
.back-row { margin-bottom: 16px; }
.back-btn {
  display: inline-flex; align-items: center; gap: 4px;
  font-size: 13px; color: $color-text-muted; text-decoration: none;
  padding: 6px 10px; border-radius: $r-sm;
  transition: all $t-base;
  &:hover { background: $color-surface-alt; color: $color-text; }
}
.detail-card {
  background: $color-surface;
  border-radius: $r-lg;
  overflow: hidden;
  border: 1px solid $color-border-light;
  box-shadow: $s-md;
}
.detail-hero {
  height: 280px;
  background-size: cover;
  background-position: center;
  position: relative;
  background: linear-gradient(135deg, $color-surface-alt, $color-surface-alt);
}
.hero-placeholder {
  position: absolute; inset: 0;
  display: flex; align-items: center; justify-content: center;
  color: rgba(45,106,79,0.2);
}
.hero-overlay {
  position: absolute; inset: 0;
  background: linear-gradient(to top, rgba(10, 22, 40, 0.9) 0%, transparent 60%);
}
.hero-info {
  position: absolute; bottom: 0; left: 0; right: 0;
  padding: 24px;
}
.hero-brand {
  font-size: 12px;
  color: $color-primary;
  font-weight: 500;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}
.hero-info h1 {
  font-size: 28px;
  font-weight: 800;
  color: #fff;
  margin: 4px 0 12px;
  letter-spacing: -0.5px;
}
.hero-meta {
  display: flex;
  gap: 16px;
  flex-wrap: wrap;
}
.meta-item {
  display: flex; align-items: center; gap: 4px;
  font-size: 13px; color: rgba(255,255,255,0.7);
  &.price { color: $color-warning; font-weight: 700; font-size: 16px; }
}

.detail-body { padding: 24px; }
.detail-body h3 {
  font-size: 16px;
  font-weight: 700;
  color: $color-text;
  margin-bottom: 14px;
  padding-bottom: 8px;
  border-bottom: 2px solid $color-primary-bg;
}
.specs-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: 12px;
  margin-bottom: 24px;
}
.spec-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 12px;
  background: $color-bg;
  border-radius: $r-md;
  border-left: 3px solid $color-primary;
}
.spec-label { font-size: 11px; color: $color-text-muted; text-transform: uppercase; letter-spacing: 0.05em; }
.spec-value { font-size: 14px; color: $color-text; font-weight: 500; }

.detail-desc p {
  font-size: 14px;
  color: $color-text-secondary;
  line-height: 1.8;
  margin-bottom: 24px;
}

.users-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.user-chip {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px 4px 4px;
  background: $color-bg;
  border-radius: $r-full;
  font-size: 13px;
  color: $color-text-secondary;
}
.chip-avatar {
  width: 22px; height: 22px;
  border-radius: $r-full;
  overflow: hidden;
  img { width: 100%; height: 100%; object-fit: cover; }
  div { width: 100%; height: 100%; background: linear-gradient(135deg, $color-primary, ); color: #fff; display: flex; align-items: center; justify-content: center; font-size: 10px; font-weight: 600; }
}

.loading-state { display: flex; flex-direction: column; gap: 16px; }
.skeleton-hero { height: 280px; background: linear-gradient(90deg, $color-surface-alt 25%, $color-bg 50%, $color-surface-alt 75%); background-size: 200% 100%; animation: shimmer 1.5s infinite; border-radius: $r-lg; }
.skeleton-block { height: 60px; background: linear-gradient(90deg, $color-surface-alt 25%, $color-bg 50%, $color-surface-alt 75%); background-size: 200% 100%; animation: shimmer 1.5s infinite; border-radius: $r-md; }
@keyframes shimmer { 0% { background-position: 200% 0; } 100% { background-position: -200% 0; } }
</style>
