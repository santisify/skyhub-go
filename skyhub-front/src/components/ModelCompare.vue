<template>
  <el-dialog v-model="visible" title="机型对比" width="900" :before-close="handleClose">
    <div class="compare-content" v-if="models.length">
      <div class="compare-table">
        <div class="compare-row header-row">
          <div class="compare-cell label-cell"></div>
          <div class="compare-cell model-cell" v-for="m in models" :key="m.id">
            <div class="model-header">
              <span class="model-brand">{{ m.brand }}</span>
              <span class="model-name">{{ m.name }}</span>
            </div>
          </div>
        </div>
        <div class="compare-row" v-for="row in rows" :key="row.key">
          <div class="compare-cell label-cell">{{ row.label }}</div>
          <div class="compare-cell model-cell" v-for="m in models" :key="m.id">
            <span :class="highlightBest(row.key, m) ? 'best' : ''">{{ row.format ? row.format(m[row.key]) : (m[row.key] || '-') }}</span>
          </div>
        </div>
      </div>
    </div>
    <div class="empty-compare" v-else>请选择至少2个机型进行对比</div>
    <template #footer>
      <button class="clear-btn" @click="$emit('clear')">清空对比</button>
      <button class="close-btn" @click="visible = false">关闭</button>
    </template>
  </el-dialog>
</template>

<script setup>
import { ref, watch } from 'vue'
import { getDroneModel } from '@/api/droneModel'

const props = defineProps({
  modelValue: Boolean,
  modelIds: { type: Array, default: () => [] }
})
const emit = defineEmits(['update:modelValue', 'clear'])

const visible = ref(props.modelValue)
const models = ref([])

watch(() => props.modelValue, v => visible.value = v)
watch(visible, v => emit('update:modelValue', v))

watch(() => props.modelIds, async (ids) => {
  if (ids.length < 2) { models.value = []; return }
  try {
    const res = await Promise.all(ids.map(id => getDroneModel(id)))
    models.value = res.map(r => r.data)
  } catch (e) {
    models.value = []
  }
}, { immediate: true })

const rows = [
  { key: 'price', label: '参考价', format: v => v ? '¥' + Number(v).toLocaleString() : '-' },
  { key: 'category', label: '分类' },
  { key: 'grade', label: '等级' },
  { key: 'weight', label: '重量(g)' },
  { key: 'max_flight_time', label: '续航(分)' },
  { key: 'max_speed', label: '速度(km/h)' },
  { key: 'max_range', label: '遥控距离(km)' },
  { key: 'max_height', label: '最大高度(m)' },
  { key: 'camera', label: '相机' },
  { key: 'sensor', label: '传感器' },
  { key: 'gps', label: 'GPS', format: v => v ? '✓' : '✗' },
  { key: 'obstacle_avoid', label: '避障', format: v => v ? '✓' : '✗' },
  { key: 'foldable', label: '可折叠', format: v => v ? '✓' : '✗' },
  { key: 'waterproof', label: '防水', format: v => v ? '✓' : '✗' }
]

function highlightBest(key, current) {
  if (models.value.length < 2) return false
  const numericKeys = ['price', 'weight', 'max_flight_time', 'max_speed', 'max_range', 'max_height']
  if (!numericKeys.includes(key)) return false
  const vals = models.value.map(m => Number(m[key]) || 0).filter(v => v > 0)
  if (!vals.length) return false
  const best = key === 'price' ? Math.min(...vals) : Math.max(...vals)
  return Number(current[key]) === best
}

function handleClose() { visible.value = false }
</script>

<style scoped lang="scss">
.compare-content { overflow-x: auto; }
.compare-table { min-width: 100%; }
.compare-row {
  display: flex;
  &:not(:last-child) { border-bottom: 1px solid $color-border-light; }
  &.header-row { background: $color-bg; border-radius: $r-sm $r-sm 0 0; }
}
.compare-cell {
  padding: 10px 14px;
  font-size: 13px;
  color: $color-text;
}
.label-cell {
  width: 120px;
  min-width: 120px;
  color: $color-text-muted;
  font-weight: 500;
}
.model-cell {
  flex: 1;
  min-width: 140px;
  text-align: center;
}
.model-header { display: flex; flex-direction: column; align-items: center; gap: 2px; }
.model-brand { font-size: 11px; color: $color-text-muted; }
.model-name { font-size: 14px; font-weight: 600; color: $color-text; }
.best { color: $color-primary; font-weight: 600; }
.empty-compare { text-align: center; padding: 40px; color: $color-text-disabled; }

.clear-btn, .close-btn {
  padding: 8px 18px;
  border: 1px solid $color-border;
  border-radius: $r-sm;
  font-size: 14px;
  cursor: pointer;
  transition: all $t-base;
  background: #fff;
  color: $color-text-secondary;
  &:hover { border-color: $color-text-muted; color: $color-text; }
}
.close-btn { background: $color-primary; color: #fff; border-color: $color-primary; margin-left: 10px; &:hover { background: $color-primary-dark; } }
</style>
