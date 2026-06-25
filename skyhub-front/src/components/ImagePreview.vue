<template>
  <el-image-viewer
    v-if="visible"
    :url-list="urls"
    :initial-index="initialIndex"
    @close="visible = false"
  />
</template>

<script setup>
import { ref } from 'vue'

const visible = ref(false)
const urls = ref([])
const initialIndex = ref(0)

function open(list, index = 0) {
  urls.value = list
  initialIndex.value = index
  visible.value = true
}

defineExpose({ open })
</script>
