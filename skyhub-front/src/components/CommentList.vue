<template>
  <div class="comment-section">
    <div class="section-header">
      <span class="section-title">评论</span>
      <span class="section-count">{{ total }}</span>
    </div>

    <div class="comment-input" v-if="userStore.isLoggedIn">
      <div class="input-wrapper">
        <el-input
          v-model="commentContent"
          type="textarea"
          :rows="3"
          placeholder="写下你的评论..."
          maxlength="1000"
          show-word-limit
          resize="none"
        />
      </div>
      <div class="input-actions">
        <button class="btn-submit" @click="submitComment" :disabled="submitting || !commentContent.trim()">
          {{ submitting ? '发送中...' : '发表评论' }}
        </button>
      </div>
    </div>
    <div class="login-tip" v-else>
      <router-link to="/login">登录</router-link>后参与评论
    </div>

    <div class="comment-list">
      <div class="comment-item" v-for="item in comments" :key="item.id">
        <div class="comment-avatar">
          <img v-if="item.user?.avatar" :src="item.user.avatar" />
          <div v-else class="avatar-text">{{ item.user?.nickname?.charAt(0) || 'U' }}</div>
        </div>
        <div class="comment-body">
          <div class="comment-header">
            <span class="comment-author">{{ item.user?.nickname }}</span>
            <span class="comment-time">{{ formatTime(item.created_at) }}</span>
          </div>
          <div class="comment-text">{{ item.content }}</div>
          <div class="comment-actions">
            <span class="action-btn" @click="replyTo(item)">回复</span>
            <span class="action-btn like-btn" :class="{ liked: likedComments.has(item.id) }" @click="handleLike(item)">
              {{ likedComments.has(item.id) ? '♥ 已赞' : '♡ 点赞' }} ({{ item.like_count || 0 }})
            </span>
            <span class="action-btn action-delete" v-if="canDelete(item)" @click="handleDelete(item.id)">删除</span>
          </div>
          <div class="sub-comments" v-if="item.children?.length">
            <div class="sub-comment" v-for="sub in item.children" :key="sub.id">
              <div class="sub-avatar">
                <img v-if="sub.user?.avatar" :src="sub.user.avatar" />
                <div v-else class="sub-avatar-text">{{ sub.user?.nickname?.charAt(0) }}</div>
              </div>
              <div class="sub-body">
                <span class="sub-author">{{ sub.user?.nickname }}</span>
                <span v-if="sub.reply_user" class="sub-reply-to"> 回复 <span class="reply-target">{{ sub.reply_user?.nickname }}</span></span>
                <span class="sub-text">: {{ sub.content }}</span>
                <div class="sub-meta">
                  <span>{{ formatTime(sub.created_at) }}</span>
                  <span class="action-btn" @click="replyTo(item, sub)">回复</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
      <div class="empty-state" v-if="!comments.length">暂无评论，来发表第一条吧</div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/pinia/user'
import { getComments, createComment, deleteComment, likeComment, unlikeComment } from '@/api/comment'
import { formatTime } from '@/utils/format'

const props = defineProps({ postId: { type: [Number, String], required: true } })
const userStore = useUserStore()
const comments = ref([])
const total = ref(0)
const commentContent = ref('')
const submitting = ref(false)
const replyData = ref({ parentId: 0, replyId: 0 })
const likedComments = ref(new Set())

async function loadComments() {
  try {
    const res = await getComments(props.postId, { page: 1, page_size: 50 })
    comments.value = res.data?.list || []
    total.value = res.data?.total || 0
  } catch (e) {
    comments.value = []
    total.value = 0
  }
}

async function submitComment() {
  if (!commentContent.value.trim()) return
  submitting.value = true
  try {
    await createComment(props.postId, { content: commentContent.value, parent_id: replyData.value.parentId, reply_id: replyData.value.replyId })
    commentContent.value = ''
    replyData.value = { parentId: 0, replyId: 0 }
    ElMessage.success('评论成功')
    loadComments()
  } finally { submitting.value = false }
}

function replyTo(parent, sub = null) {
  replyData.value.parentId = parent.id
  replyData.value.replyId = sub ? sub.user?.id || 0 : parent.user?.id || 0
  commentContent.value = `@${sub ? sub.user?.nickname : parent.user?.nickname} `
}

function canDelete(item) {
  if (!userStore.isLoggedIn) return false
  return item.user_id === userStore.userInfo?.id || userStore.userInfo?.role >= 2
}

async function handleDelete(id) {
  try {
    await deleteComment(id)
    ElMessage.success('删除成功')
    loadComments()
  } catch (e) {
    ElMessage.error('删除失败')
  }
}

async function handleLike(item) {
  if (!userStore.isLoggedIn) { ElMessage.warning('请先登录'); return }
  try {
    if (likedComments.value.has(item.id)) {
      await unlikeComment(item.id)
      likedComments.value.delete(item.id)
      item.like_count = Math.max(0, (item.like_count || 0) - 1)
    } else {
      await likeComment(item.id)
      likedComments.value.add(item.id)
      item.like_count = (item.like_count || 0) + 1
    }
  } catch (e) {
    ElMessage.error('操作失败')
  }
}

onMounted(loadComments)
defineExpose({ loadComments })
</script>

<style scoped lang="scss">
.section-header { display: flex; align-items: baseline; gap: 8px; margin-bottom: 20px; }
.section-title { font-size: 16px; font-weight: 600; color: $color-text; }
.section-count { font-size: 13px; color: $color-text-disabled; }

.comment-input { margin-bottom: 28px; }
.input-wrapper { margin-bottom: 10px; }
.input-actions { display: flex; justify-content: flex-end; }
.btn-submit {
  padding: 7px 20px;
  background: linear-gradient(135deg, $color-primary, $color-primary-dark);
  color: $color-surface-alt;
  border: none;
  border-radius: $r-full;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: all $t-base;
  box-shadow: 0 0 12px rgba(45,106,79,0.2);
  &:hover:not(:disabled) { box-shadow: 0 0 20px rgba(45,106,79,0.4); transform: translateY(-1px); }
  &:disabled { opacity: 0.5; cursor: not-allowed; transform: none; }
}

.login-tip {
  color: $color-text-muted;
  margin-bottom: 20px;
  font-size: 14px;
  a { color: $color-primary; }
}

.comment-item {
  display: flex;
  gap: 12px;
  padding: 16px 0;
  border-bottom: 1px solid $color-border-light;
  &:last-child { border-bottom: none; }
}
.comment-avatar {
  width: 36px;
  height: 36px;
  border-radius: $r-full;
  overflow: hidden;
  flex-shrink: 0;
  img { width: 100%; height: 100%; object-fit: cover; }
  .avatar-text {
    width: 100%;
    height: 100%;
    background: linear-gradient(135deg, $color-primary, );
    color: #fff;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 14px;
    font-weight: 600;
  }
}
.comment-body { flex: 1; min-width: 0; }
.comment-header { display: flex; align-items: center; gap: 10px; margin-bottom: 6px; }
.comment-author { color: $color-text; font-size: 14px; font-weight: 500; }
.comment-time { color: $color-text-disabled; font-size: 12px; }
.comment-text { color: $color-text-secondary; font-size: 14px; line-height: 1.7; margin-bottom: 6px; word-break: break-word; }
.comment-actions { display: flex; gap: 16px; }
.action-btn {
  font-size: 12px;
  color: $color-text-disabled;
  cursor: pointer;
  transition: color $t-base;
  &:hover { color: $color-primary; }
  &.liked { color: $color-secondary; }
}
.action-delete:hover { color: $color-danger; }

.sub-comments {
  margin-top: 12px;
  padding: 12px;
  background: $color-bg;
  border-radius: $r-sm;
  border-left: 2px solid $color-primary;
}
.sub-comment { display: flex; gap: 8px; margin-bottom: 8px; &:last-child { margin-bottom: 0; } }
.sub-avatar {
  width: 24px; height: 24px; border-radius: $r-full; overflow: hidden; flex-shrink: 0;
  img { width: 100%; height: 100%; object-fit: cover; }
  .sub-avatar-text { width: 100%; height: 100%; background: linear-gradient(135deg, $color-primary, ); color: #fff; display: flex; align-items: center; justify-content: center; font-size: 10px; font-weight: 500; }
}
.sub-body { flex: 1; font-size: 13px; line-height: 1.6; }
.sub-author { color: $color-primary; font-weight: 500; }
.sub-reply-to { color: $color-text-muted; }
.reply-target { color: $color-primary; font-weight: 500; }
.sub-text { color: $color-text-secondary; }
.sub-meta { display: flex; gap: 12px; margin-top: 4px; color: $color-text-disabled; font-size: 12px; }

.empty-state { text-align: center; padding: 40px 0; color: $color-text-disabled; font-size: 14px; }
</style>
