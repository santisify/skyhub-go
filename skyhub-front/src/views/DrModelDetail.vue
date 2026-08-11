<template>
  <div class="model-detail-page" v-if="model">
    <div class="detail-header">
      <button class="back-btn" @click="$router.back()">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="19" y1="12" x2="5" y2="12"/><polyline points="12 19 5 12 12 5"/></svg>
        返回
      </button>
      <div class="header-main">
        <div class="header-info">
          <div class="brand-tag">{{ model.brand }}</div>
          <h1>{{ model.name }}</h1>
          <div class="header-meta">
            <span class="tag">{{ model.category }}</span>
            <span class="tag">{{ model.grade }}</span>
            <span class="price">{{ formatPrice(model.price) }}</span>
          </div>
        </div>
        <div class="header-actions">
          <button class="action-btn primary" @click="handleAddDrone">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
            我有这台
          </button>
        </div>
      </div>
    </div>

    <!-- Specs Grid -->
    <div class="specs-grid">
      <div class="spec-card" v-for="s in specItems" :key="s.label">
        <div class="spec-icon" v-html="s.icon"></div>
        <div class="spec-value">{{ s.value }}</div>
        <div class="spec-label">{{ s.label }}</div>
      </div>
    </div>

    <!-- Features -->
    <div class="feature-row" v-if="model.gps || model.obstacle_avoid || model.foldable || model.waterproof">
      <div class="feature-item" v-if="model.gps">
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><circle cx="12" cy="12" r="3"/></svg>
        GPS定位
      </div>
      <div class="feature-item" v-if="model.obstacle_avoid">
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/></svg>
        避障系统
      </div>
      <div class="feature-item" v-if="model.foldable">
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="3" width="7" height="7"/><rect x="14" y="3" width="7" height="7"/><rect x="3" y="14" width="7" height="7"/><rect x="14" y="14" width="7" height="7"/></svg>
        可折叠
      </div>
      <div class="feature-item" v-if="model.waterproof">
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 2.69l5.66 5.66a8 8 0 1 1-11.31 0z"/></svg>
        防水
      </div>
    </div>

    <!-- Camera & Sensor -->
    <div class="info-section" v-if="model.camera || model.sensor">
      <h2>相机与传感器</h2>
      <div class="info-grid">
        <div class="info-item" v-if="model.camera">
          <span class="info-label">相机</span>
          <span class="info-value">{{ model.camera }}</span>
        </div>
        <div class="info-item" v-if="model.sensor">
          <span class="info-label">传感器</span>
          <span class="info-value">{{ model.sensor }}</span>
        </div>
      </div>
    </div>

    <!-- Description -->
    <div class="info-section" v-if="model.description">
      <h2>详细描述</h2>
      <p class="desc-text">{{ model.description }}</p>
    </div>

    <!-- Tags -->
    <div class="info-section" v-if="model.tags">
      <h2>标签</h2>
      <div class="tag-list">
        <span class="tag" v-for="t in model.tags.split(',')" :key="t">{{ t.trim() }}</span>
      </div>
    </div>

    <!-- Holders -->
    <div class="info-section" v-if="holders.length">
      <h2>持有用户 ({{ model.user_count || 0 }})</h2>
      <div class="holder-list">
        <div class="holder-item" v-for="h in holders" :key="h.id">
          <div class="holder-avatar">
            <img v-if="h.user?.avatar" :src="h.user.avatar" />
            <div v-else class="avatar-fallback">{{ h.user?.nickname?.charAt(0) || '?' }}</div>
          </div>
          <div class="holder-info">
            <span class="holder-name">{{ h.user?.nickname || '匿名' }}</span>
            <span class="holder-meta" v-if="h.notes">{{ h.notes }}</span>
          </div>
          <span v-if="h.is_primary" class="primary-badge">主力机</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage, ElMessageBox, ElMessage as ElMsg } from 'element-plus'
import { getDroneModel, getModelUsers, addUserDrone } from '@/api/droneModel'

const route = useRoute()
const model = ref(null)
const holders = ref([])

function formatPrice(p) {
  if (!p) return '未定价'
  return '¥' + Number(p).toLocaleString()
}

const specItems = computed(() => {
  if (!model.value) return []
  const m = model.value
  return [
    { label: '续航时间', value: m.max_flight_time ? m.max_flight_time + ' 分钟' : '-', icon: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>' },
    { label: '起飞重量', value: m.weight ? m.weight + ' g' : '-', icon: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M12 3v18"/><path d="M8 8l4-5 4 5"/></svg>' },
    { label: '最大速度', value: m.max_speed ? m.max_speed + ' km/h' : '-', icon: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M13 2L3 14h9l-1 8 10-12h-9l1-8z"/></svg>' },
    { label: '遥控距离', value: m.max_range ? m.max_range + ' km' : '-', icon: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M22 12h-4l-3 9L9 3l-3 9H2"/></svg>' },
    { label: '最大高度', value: m.max_height ? m.max_height + ' m' : '-', icon: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M12 19V5"/><path d="M5 12l7-7 7 7"/></svg>' }
  ]
})

async function handleAddDrone() {
  try {
    await ElMessageBox.confirm(`确定要将 ${model.value.name} 添加到你的机型列表吗？`, '添加机型', { confirmButtonText: '确定', cancelButtonText: '取消', type: 'info' })
    await addUserDrone({ drone_model_id: model.value.id, is_primary: false })
    ElMessage.success('添加成功')
  } catch (e) { /* cancelled */ }
}

onMounted(async () => {
  const id = route.params.id
  try {
    const [modelRes, holdersRes] = await Promise.all([getDroneModel(id), getModelUsers(id, { page: 1, page_size: 20 })])
    model.value = modelRes.data
    holders.value = holdersRes.data?.list || []
  } catch (e) {
    ElMsg.error('机型加载失败')
  }
})
</script>

<style scoped lang="scss">
.detail-header { margin-bottom: 28px; }
.back-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  background: none;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  color: $text-muted;
  font-size: 13px;
  cursor: pointer;
  transition: all $transition;
  margin-bottom: 20px;
  &:hover { border-color: $text-muted; color: $text-primary; }
}
.header-main { display: flex; align-items: flex-start; justify-content: space-between; gap: 20px; }
.brand-tag {
  display: inline-block;
  font-size: 12px;
  padding: 2px 10px;
  background: $primary-bg;
  color: $primary-color;
  border-radius: $radius-round;
  font-weight: 500;
  margin-bottom: 8px;
}
.header-main h1 { font-size: 28px; font-weight: 700; color: $text-primary; margin-bottom: 8px; letter-spacing: -0.02em; }
.header-meta { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.tag {
  font-size: 12px;
  padding: 2px 8px;
  background: $bg-hover;
  color: $text-muted;
  border-radius: $radius-xs;
}
.price { font-size: 22px; font-weight: 700; color: $primary-color; }
.action-btn {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 9px 18px;
  border: none;
  border-radius: $radius-sm;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all $transition;
  white-space: nowrap;
  &.primary { background: $primary-color; color: #fff; &:hover { background: $primary-dark; } }
}

.specs-grid {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 12px;
  margin-bottom: 24px;
}
.spec-card {
  background: #fff;
  border-radius: $radius-lg;
  padding: 20px 16px;
  text-align: center;
}
.spec-icon { color: $primary-color; margin-bottom: 8px; display: flex; justify-content: center; }
.spec-value { font-size: 16px; font-weight: 700; color: $text-primary; margin-bottom: 4px; }
.spec-label { font-size: 12px; color: $text-muted; }

.feature-row {
  display: flex;
  gap: 12px;
  margin-bottom: 24px;
  flex-wrap: wrap;
}
.feature-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 10px 18px;
  background: #fff;
  border-radius: $radius;
  font-size: 14px;
  color: $text-secondary;
  font-weight: 500;
}

.info-section {
  background: #fff;
  border-radius: $radius-lg;
  padding: 24px;
  margin-bottom: 16px;
  h2 { font-size: 16px; font-weight: 600; color: $text-primary; margin-bottom: 14px; }
}
.info-grid { display: flex; flex-direction: column; gap: 10px; }
.info-item { display: flex; gap: 12px; }
.info-label { font-size: 13px; color: $text-muted; min-width: 60px; flex-shrink: 0; }
.info-value { font-size: 14px; color: $text-primary; }
.desc-text { font-size: 14px; color: $text-secondary; line-height: 1.8; }
.tag-list { display: flex; gap: 6px; flex-wrap: wrap; }

.holder-list { display: flex; flex-direction: column; gap: 10px; }
.holder-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 0;
  &:not(:last-child) { border-bottom: 1px solid $border-light; }
}
.holder-avatar {
  width: 36px; height: 36px; border-radius: $radius-round; overflow: hidden; flex-shrink: 0;
  img { width: 100%; height: 100%; object-fit: cover; }
}
.avatar-fallback {
  width: 100%; height: 100%;
  background: $primary-bg; color: $primary-color;
  display: flex; align-items: center; justify-content: center;
  font-size: 14px; font-weight: 600;
}
.holder-info { flex: 1; min-width: 0; }
.holder-name { font-size: 14px; font-weight: 500; color: $text-primary; }
.holder-meta { font-size: 12px; color: $text-muted; display: block; margin-top: 2px; }
.primary-badge {
  font-size: 11px;
  padding: 2px 8px;
  background: #fff7e6;
  color: $warning-color;
  border-radius: $radius-xs;
  font-weight: 500;
  flex-shrink: 0;
}

@media (max-width: 768px) {
  .specs-grid { grid-template-columns: repeat(3, 1fr); }
  .header-main { flex-direction: column; }
}
</style>
