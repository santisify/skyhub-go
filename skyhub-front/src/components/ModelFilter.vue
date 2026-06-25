<template>
  <div class="model-filter">
    <div class="filter-section">
      <h3 class="filter-title">品牌</h3>
      <div class="filter-tags">
        <button class="filter-tag" :class="{ active: !modelValue.brand }" @click="updateFilter('brand', '')">全部</button>
        <button v-for="b in brands" :key="b" class="filter-tag" :class="{ active: modelValue.brand === b }" @click="updateFilter('brand', b)">{{ b }}</button>
      </div>
    </div>
    <div class="filter-section">
      <h3 class="filter-title">分类</h3>
      <div class="filter-tags">
        <button class="filter-tag" :class="{ active: !modelValue.category }" @click="updateFilter('category', '')">全部</button>
        <button v-for="c in categories" :key="c" class="filter-tag" :class="{ active: modelValue.category === c }" @click="updateFilter('category', c)">{{ c }}</button>
      </div>
    </div>
    <div class="filter-section">
      <h3 class="filter-title">等级</h3>
      <div class="filter-tags">
        <button class="filter-tag" :class="{ active: !modelValue.grade }" @click="updateFilter('grade', '')">全部</button>
        <button v-for="g in grades" :key="g" class="filter-tag" :class="{ active: modelValue.grade === g }" @click="updateFilter('grade', g)">{{ g }}</button>
      </div>
    </div>
    <div class="filter-section">
      <h3 class="filter-title">价位</h3>
      <div class="filter-tags">
        <button class="filter-tag" :class="{ active: !modelValue.priceRange }" @click="updateFilter('priceRange', '')">全部</button>
        <button v-for="p in priceRanges" :key="p.value" class="filter-tag" :class="{ active: modelValue.priceRange === p.value }" @click="updateFilter('priceRange', p.value)">{{ p.label }}</button>
      </div>
    </div>
  </div>
</template>

<script setup>
const props = defineProps({
  modelValue: { type: Object, required: true },
  brands: { type: Array, default: () => [] }
})
const emit = defineEmits(['update:modelValue'])

const categories = ['航拍机', '穿越机', '行业机', '玩具机']
const grades = ['入门', '中端', '专业', '旗舰']
const priceRanges = [
  { label: '1000以下', value: '0-1000' },
  { label: '1000~3000', value: '1000-3000' },
  { label: '3000~6000', value: '3000-6000' },
  { label: '6000~10000', value: '6000-10000' },
  { label: '10000以上', value: '10000-999999' }
]

function updateFilter(key, value) {
  emit('update:modelValue', { ...props.modelValue, [key]: value })
}
</script>

<style scoped lang="scss">
.model-filter {
  background: #fff;
  border-radius: $radius-lg;
  padding: 20px 24px;
  margin-bottom: 24px;
}
.filter-section {
  &:not(:last-child) { margin-bottom: 16px; }
}
.filter-title {
  font-size: 13px;
  font-weight: 600;
  color: $text-muted;
  margin-bottom: 8px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}
.filter-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.filter-tag {
  padding: 5px 14px;
  background: none;
  border: 1px solid $border-color;
  border-radius: $radius-round;
  font-size: 13px;
  color: $text-secondary;
  cursor: pointer;
  transition: all $transition;
  &:hover { border-color: $primary-color; color: $primary-color; }
  &.active { background: $primary-color; border-color: $primary-color; color: #fff; }
}
</style>
