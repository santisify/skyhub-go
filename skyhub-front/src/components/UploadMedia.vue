<template>
  <div class="upload-media">
    <el-upload
      :action="uploadUrl"
      :headers="headers"
      :file-list="fileList"
      :on-success="handleSuccess"
      :on-remove="handleRemove"
      :before-upload="beforeUpload"
      :limit="limit"
      :on-exceed="handleExceed"
      list-type="picture-card"
      accept=".jpg,.jpeg,.png,.gif,.bmp,.webp,.mp4,.avi,.mov"
    >
      <el-icon><Plus /></el-icon>
      <template #tip>
        <div class="el-upload__tip">支持图片和视频，单文件最大50MB</div>
      </template>
    </el-upload>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { ElMessage } from 'element-plus'
import { getToken } from '@/utils/auth'

const props = defineProps({
  fileList: { type: Array, default: () => [] },
  limit: { type: Number, default: 9 },
  action: { type: String, default: '/api/v1/user/avatar' }
})

const emit = defineEmits(['update:fileList'])

const uploadUrl = props.action
const headers = computed(() => ({ Authorization: `Bearer ${getToken()}` }))

function beforeUpload(file) {
  const isImage = file.type.startsWith('image/')
  const isVideo = file.type.startsWith('video/')
  if (!isImage && !isVideo) {
    ElMessage.error('仅支持图片和视频格式')
    return false
  }
  if (file.size > 50 * 1024 * 1024) {
    ElMessage.error('文件大小不能超过50MB')
    return false
  }
  return true
}

function handleSuccess(response, file) {
  if (response.code === 200) {
    emit('update:fileList', [...props.fileList, { url: response.data?.url || response.data?.avatar, name: file.name }])
  }
}

function handleRemove(file) {
  emit('update:fileList', props.fileList.filter(f => f.uid !== file.uid))
}

function handleExceed() {
  ElMessage.warning(`最多上传${props.limit}个文件`)
}
</script>
