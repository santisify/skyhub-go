<template>
  <div class="message-center">
    <div class="messages-layout">
      <!-- Contact list -->
      <div class="contact-list" :class="{ hidden: selectedUser }">
        <div class="contact-header">
          <h2>消息</h2>
          <span class="unread-badge" v-if="unreadCount > 0">{{ unreadCount }}</span>
        </div>
        <div class="contact-search">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
          <input v-model="searchQuery" placeholder="搜索对话..." @input="filterContacts" />
        </div>
        <div class="contact-items">
          <div
            class="contact-item"
            v-for="u in filteredContacts"
            :key="u.id"
            :class="{ active: selectedUser?.id === u.id }"
            @click="selectUser(u)"
          >
            <div class="contact-avatar">
              <img v-if="u.avatar" :src="u.avatar" />
              <div v-else>{{ u.nickname?.charAt(0) || 'U' }}</div>
            </div>
            <div class="contact-info">
              <div class="contact-name">{{ u.nickname }}</div>
              <div class="contact-last">{{ lastMessage(u.id)?.content?.slice(0, 30) }}{{ lastMessage(u.id)?.content?.length > 30 ? '...' : '' }}</div>
            </div>
            <div class="contact-meta">
              <span class="contact-time">{{ formatTime(lastMessage(u.id)?.created_at) }}</span>
              <span class="unread-dot" v-if="unreadMessages[u.id]"></span>
            </div>
          </div>
          <div class="empty-contacts" v-if="!filteredContacts.length">暂无对话</div>
        </div>
      </div>

      <!-- Chat area -->
      <div class="chat-area" :class="{ hidden: !selectedUser }">
        <div class="chat-header">
          <button class="back-btn" @click="selectedUser = null">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="15 18 9 12 15 6"/></svg>
            返回
          </button>
          <div class="chat-user" v-if="selectedUser">
            <div class="chat-avatar">
              <img v-if="selectedUser.avatar" :src="selectedUser.avatar" />
              <div v-else>{{ selectedUser.nickname?.charAt(0) }}</div>
            </div>
            <span class="chat-name">{{ selectedUser.nickname }}</span>
          </div>
          <button class="read-all-btn" @click="readAll">全部已读</button>
        </div>

        <div class="messages-list" ref="messagesList">
          <div
            class="message-item"
            v-for="msg in messages"
            :key="msg.id"
            :class="{ 'message-self': msg.sender_id === userStore.userInfo?.id }"
          >
            <div class="msg-avatar">
              <img v-if="msg.sender?.avatar" :src="msg.sender.avatar" />
              <div v-else>{{ msg.sender?.nickname?.charAt(0) || 'U' }}</div>
            </div>
            <div class="msg-bubble">
              <div class="msg-text">{{ msg.content }}</div>
              <div class="msg-time">{{ formatTime(msg.created_at) }}</div>
            </div>
          </div>
          <div class="empty-messages" v-if="!messages.length && selectedUser">暂无消息</div>
        </div>

        <div class="message-input" v-if="selectedUser">
          <el-input
            v-model="inputContent"
            type="textarea"
            :rows="2"
            placeholder="输入消息..."
            @keyup.enter.ctrl="sendMessage"
            resize="none"
          />
          <button class="send-btn" @click="sendMessage" :disabled="!inputContent.trim() || sending">
            {{ sending ? '发送中...' : '发送' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, onUnmounted, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/pinia/user'
import { getMessages, sendMessage as apiSendMessage, getConversation, readMessage, readAllMessages, getUnreadCount } from '@/api/message'
import { formatTime } from '@/utils/format'

const userStore = useUserStore()
const contacts = ref([])
const filteredContacts = ref([])
const selectedUser = ref(null)
const messages = ref([])
const inputContent = ref('')
const sending = ref(false)
const unreadMessages = reactive({})
const unreadCount = ref(0)
const searchQuery = ref('')
const messagesList = ref(null)
let refreshTimer = null

const lastMessage = (userId) => {
  return messages.value
    .filter(m => (m.sender_id === userId || m.receiver_id === userId))
    .sort((a, b) => new Date(b.created_at) - new Date(a.created_at))[0]
}

async function loadContacts() {
  try {
    const res = await getMessages({ page: 1, page_size: 50 })
    contacts.value = res.data?.list || []
    filteredContacts.value = contacts.value
  } catch (e) { contacts.value = []; filteredContacts.value = [] }
}

async function loadUnread() {
  try {
    const res = await getUnreadCount()
    unreadCount.value = res.data?.unread_count || 0
  } catch (e) { /* silent */ }
}

function filterContacts() {
  if (!searchQuery.value) {
    filteredContacts.value = contacts.value
    return
  }
  const q = searchQuery.value.toLowerCase()
  filteredContacts.value = contacts.value.filter(u => u.nickname?.toLowerCase().includes(q))
}

async function selectUser(user) {
  selectedUser.value = user
  unreadMessages[user.id] = 0
  await loadConversation(user.id)
  markUnreadZero()
}

async function loadConversation(userId) {
  try {
    const res = await getConversation(userId)
    messages.value = res.data || []
    await nextTick(() => scrollToBottom())
  } catch (e) { messages.value = [] }
}

function scrollToBottom() {
  if (messagesList.value) {
    messagesList.value.scrollTop = messagesList.value.scrollHeight
  }
}

async function sendMessage() {
  if (!inputContent.value.trim() || !selectedUser.value || sending.value) return
  sending.value = true
  try {
    await apiSendMessage({ receiver_id: selectedUser.value.id, content: inputContent.value.trim() })
    inputContent.value = ''
    await loadConversation(selectedUser.value.id)
    await loadContacts()
    await loadUnread()
  } catch (e) { ElMessage.error('发送失败') } finally { sending.value = false }
}

async function readAll() {
  try {
    await readAllMessages()
    unreadCount.value = 0
    Object.keys(unreadMessages).forEach(k => { unreadMessages[k] = 0 })
    ElMessage.success('已全部标为已读')
  } catch (e) { /* silent */ }
}

function markUnreadZero() {
  // clear unread for this conversation
}

onMounted(async () => {
  await Promise.all([loadContacts(), loadUnread()])
  refreshTimer = setInterval(loadUnread, 30000)
})
onUnmounted(() => { if (refreshTimer) clearInterval(refreshTimer) })
</script>

<style scoped lang="scss">
.message-center { padding-top: 8px; }
.messages-layout {
  display: flex;
  background: $color-surface;
  border-radius: $r-lg;
  border: 1px solid $color-border-light;
  overflow: hidden;
  min-height: 500px;
}
.contact-list {
  width: 280px;
  border-right: 1px solid $color-border-light;
  display: flex;
  flex-direction: column;
  flex-shrink: 0;
  transition: all $t-base;
  &.hidden { display: none; }
}
.contact-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px;
  border-bottom: 1px solid $color-border-light;
}
.contact-header h2 { font-size: 16px; font-weight: 700; color: $color-text; margin: 0; }
.unread-badge {
  background: $color-danger;
  color: #fff;
  font-size: 11px;
  font-weight: 700;
  padding: 1px 6px;
  border-radius: $r-full;
}
.contact-search {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 16px;
  border-bottom: 1px solid $color-border-light;
  color: $color-text-disabled;
}
.contact-search input {
  flex: 1;
  border: none;
  outline: none;
  font-size: 13px;
  background: transparent;
  color: $color-text;
  &::placeholder { color: $color-text-disabled; }
}
.contact-items { flex: 1; overflow-y: auto; }
.contact-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 16px;
  cursor: pointer;
  transition: background $t-base;
  border-bottom: 1px solid $color-border-light;
  &:hover { background: $color-surface-alt; }
  &.active { background: $color-primary-bg; border-left: 3px solid $color-primary; }
}
.contact-avatar {
  width: 36px; height: 36px;
  border-radius: $r-full;
  overflow: hidden;
  flex-shrink: 0;
  img { width: 100%; height: 100%; object-fit: cover; }
  div { width: 100%; height: 100%; background: linear-gradient(135deg, $color-primary, ); color: #fff; display: flex; align-items: center; justify-content: center; font-size: 13px; font-weight: 600; }
}
.contact-info { flex: 1; min-width: 0; }
.contact-name { font-size: 14px; font-weight: 500; color: $color-text; }
.contact-last { font-size: 12px; color: $color-text-muted; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.contact-meta { text-align: right; flex-shrink: 0; }
.contact-time { font-size: 11px; color: $color-text-disabled; display: block; }
.unread-dot {
  width: 8px; height: 8px;
  background: $color-danger;
  border-radius: 50%;
  display: block;
  margin-top: 4px;
  margin-left: auto;
}
.empty-contacts { padding: 40px; text-align: center; color: $color-text-disabled; font-size: 13px; }

.chat-area {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
  &.hidden { display: none; }
}
.chat-header {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  border-bottom: 1px solid $color-border-light;
}
.back-btn {
  display: flex; align-items: center; gap: 4px;
  background: none; border: none;
  font-size: 13px; color: $color-text-muted;
  cursor: pointer; padding: 4px 8px;
  border-radius: $r-sm;
  transition: all $t-base;
  &:hover { background: $color-surface-alt; color: $color-text; }
}
.chat-user { display: flex; align-items: center; gap: 10px; flex: 1; }
.chat-avatar {
  width: 32px; height: 32px;
  border-radius: $r-full;
  overflow: hidden;
  img { width: 100%; height: 100%; object-fit: cover; }
  div { width: 100%; height: 100%; background: linear-gradient(135deg, $color-primary, ); color: #fff; display: flex; align-items: center; justify-content: center; font-size: 12px; font-weight: 600; }
}
.chat-name { font-size: 14px; font-weight: 600; color: $color-text; }
.read-all-btn {
  background: none; border: none;
  font-size: 12px; color: $color-primary;
  cursor: pointer; text-decoration: underline;
  &:hover { color: $color-primary-dark; }
}

.messages-list {
  flex: 1;
  overflow-y: auto;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.message-item {
  display: flex;
  gap: 8px;
  max-width: 80%;
  &.message-self { align-self: flex-end; flex-direction: row-reverse; }
}
.msg-avatar {
  width: 28px; height: 28px;
  border-radius: $r-full;
  overflow: hidden;
  flex-shrink: 0;
  img { width: 100%; height: 100%; object-fit: cover; }
  div { width: 100%; height: 100%; background: $color-primary-bg; color: $color-primary; display: flex; align-items: center; justify-content: center; font-size: 11px; font-weight: 600; }
}
.msg-bubble {
  background: $color-bg;
  padding: 8px 12px;
  border-radius: $r-md;
  max-width: 100%;
  &.message-self { background: linear-gradient(135deg, $color-primary, $color-primary-dark); color: $color-surface-alt; }
}
.msg-text { font-size: 14px; line-height: 1.5; word-break: break-word; }
.msg-time { font-size: 11px; color: $color-text-disabled; margin-top: 4px; text-align: right; }

.message-input {
  display: flex;
  gap: 8px;
  padding: 12px 16px;
  border-top: 1px solid $color-border-light;
  align-items: flex-end;
}
.message-input .el-textarea { flex: 1; }
.send-btn {
  padding: 8px 20px;
  background: linear-gradient(135deg, $color-primary, $color-primary-dark);
  color: $color-surface-alt;
  border: none;
  border-radius: $r-full;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: all $t-base;
  box-shadow: 0 0 12px rgba(45,106,79,0.2);
  &:hover:not(:disabled) { box-shadow: 0 0 20px rgba(45,106,79,0.4); }
  &:disabled { opacity: 0.5; cursor: not-allowed; }
}

.empty-messages { text-align: center; padding: 40px; color: $color-text-disabled; font-size: 13px; }

@media (max-width: 768px) {
  .contact-list { width: 100%; }
  .chat-area.hidden { display: none; }
  .chat-area:not(.hidden) { position: absolute; inset: 0; background: $color-surface; z-index: 10; }
}
</style>
