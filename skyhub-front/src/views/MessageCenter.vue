<template>
  <div class="message-center">
    <el-tabs v-model="activeTab" @tab-change="handleTabChange">
      <el-tab-pane label="消息列表" name="list">
        <div class="msg-list">
          <div class="msg-item" v-for="msg in messages" :key="msg.id" :class="{ unread: !msg.is_read }" @click="readMsg(msg)">
            <div class="msg-avatar">
              <img v-if="msg.sender?.avatar" :src="msg.sender.avatar" />
              <div v-else class="avatar-tiny">{{ msg.sender?.nickname?.charAt(0) || '系' }}</div>
            </div>
            <div class="msg-body">
              <div class="msg-header">
                <span class="msg-sender">{{ msg.sender?.nickname || '系统通知' }}</span>
                <span class="msg-time">{{ formatTime(msg.created_at) }}</span>
              </div>
              <div class="msg-title">{{ msg.title }}</div>
              <div class="msg-text">{{ msg.content }}</div>
            </div>
          </div>
          <div class="empty-state" v-if="!messages.length">暂无消息</div>
        </div>
      </el-tab-pane>
      <el-tab-pane label="发送私信" name="send">
        <div class="send-form">
          <div class="field">
            <label>接收者ID</label>
            <el-input-number v-model="sendForm.receiver_id" :min="1" />
          </div>
          <div class="field">
            <label>标题</label>
            <el-input v-model="sendForm.title" />
          </div>
          <div class="field">
            <label>内容</label>
            <el-input v-model="sendForm.content" type="textarea" :rows="4" resize="none" />
          </div>
          <button class="send-btn" @click="handleSend">发送</button>
        </div>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getMessages, sendMessage, readMessage, readAllMessages } from '@/api/message'
import { formatTime } from '@/utils/format'
import { useAppStore } from '@/pinia/app'

const appStore = useAppStore()
const activeTab = ref('list')
const messages = ref([])
const sendForm = reactive({ receiver_id: 1, title: '', content: '' })

async function loadMessages() { const res = await getMessages({ page: 1, page_size: 50 }); messages.value = res.data?.list || [] }
async function handleTabChange() { if (activeTab.value === 'list') loadMessages() }
async function readMsg(msg) { if (!msg.is_read) { await readMessage(msg.id); msg.is_read = true; appStore.fetchUnreadCount() } }
async function handleSend() { await sendMessage(sendForm); ElMessage.success('发送成功'); sendForm.title = ''; sendForm.content = '' }

onMounted(async () => {
  await loadMessages()
  try { await readAllMessages() } catch (e) { /* 静默 */ }
})
</script>

<style scoped lang="scss">
.message-center {
  max-width: 720px;
  margin: 0 auto;
  background: #fff;
  border-radius: $radius-lg;
  padding: 24px;
}
.msg-list { margin-top: 4px; }
.msg-item {
  display: flex;
  gap: 12px;
  padding: 14px;
  border-radius: $radius-sm;
  cursor: pointer;
  transition: background $transition;
  &:hover { background: $bg-hover; }
  &.unread { background: rgba($primary-color, 0.04); }
}
.msg-avatar {
  width: 40px; height: 40px; border-radius: $radius-round; overflow: hidden; flex-shrink: 0;
  img { width: 100%; height: 100%; object-fit: cover; }
  .avatar-tiny { width: 100%; height: 100%; background: $primary-bg; color: $primary-color; display: flex; align-items: center; justify-content: center; font-size: 14px; font-weight: 500; }
}
.msg-body { flex: 1; min-width: 0; }
.msg-header { display: flex; justify-content: space-between; margin-bottom: 4px; }
.msg-sender { font-size: 14px; color: $text-primary; font-weight: 500; }
.msg-time { font-size: 12px; color: $text-disabled; }
.msg-title { font-size: 13px; color: $text-secondary; margin-bottom: 3px; }
.msg-text { font-size: 12px; color: $text-muted; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.send-form { max-width: 480px; }
.field { margin-bottom: 16px; label { display: block; font-size: 13px; color: $text-muted; margin-bottom: 6px; font-weight: 500; } }
.send-btn {
  padding: 9px 24px;
  background: $primary-color;
  color: #fff;
  border: none;
  border-radius: $radius-sm;
  font-size: 14px;
  cursor: pointer;
  transition: background $transition;
  &:hover { background: $primary-dark; }
}
.empty-state { text-align: center; padding: 48px 0; color: $text-disabled; font-size: 14px; }
</style>
