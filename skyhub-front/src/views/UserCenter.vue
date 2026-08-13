<template>
  <div class="user-center">
    <el-tabs v-model="activeTab">
      <el-tab-pane label="个人资料" name="profile">
        <div class="profile-card">
          <div class="avatar-section">
            <div class="avatar-large">
              <img v-if="profileForm.avatar" :src="profileForm.avatar" />
              <div v-else class="avatar-fallback-lg">{{ profileForm.nickname?.charAt(0) }}</div>
            </div>
            <el-upload :action="'/api/v1/user/avatar'" :headers="uploadHeaders" :show-file-list="false" :on-success="handleAvatarSuccess">
              <button class="upload-btn">更换头像</button>
            </el-upload>
          </div>
          <div class="profile-form">
            <div class="field">
              <label>昵称</label>
              <el-input v-model="profileForm.nickname" />
            </div>
            <div class="field">
              <label>简介</label>
              <el-input v-model="profileForm.bio" type="textarea" :rows="3" resize="none" />
            </div>
            <div class="field-row">
              <div class="field">
                <label>擅长机型</label>
                <el-input v-model="profileForm.drone_model" placeholder="如：大疆Mavic 3" />
              </div>
              <div class="field">
                <label>飞行时长</label>
                <el-input-number v-model="profileForm.flight_hours" :min="0" :step="0.5" />
              </div>
            </div>
            <div class="field">
              <label>飞行地区</label>
              <el-input v-model="profileForm.flight_area" placeholder="如：北京" />
            </div>
            <button class="save-btn" @click="saveProfile">保存修改</button>
          </div>
        </div>
      </el-tab-pane>

      <el-tab-pane label="我的帖子" name="posts">
        <div class="post-list" v-if="myPosts.length">
          <PostCard v-for="post in myPosts" :key="post.id" :post="post" />
        </div>
        <div class="empty-state" v-else>暂无帖子</div>
      </el-tab-pane>

      <el-tab-pane label="我的收藏" name="favorites">
        <div class="post-list" v-if="myFavorites.length">
          <PostCard v-for="post in myFavorites" :key="post.id" :post="post" />
        </div>
        <div class="empty-state" v-else>暂无收藏</div>
      </el-tab-pane>

      <el-tab-pane label="我的点赞" name="likes">
        <div class="post-list" v-if="myLikes.length">
          <PostCard v-for="post in myLikes" :key="post.id" :post="post" />
        </div>
        <div class="empty-state" v-else>暂无点赞</div>
      </el-tab-pane>

      <el-tab-pane label="我的机型" name="drones">
        <div class="drone-section">
          <div class="drone-header">
            <span class="drone-count">已持有 {{ myDrones.length }} 台机型</span>
            <button class="add-drone-btn" @click="showAddDrone = true">添加机型</button>
          </div>
          <div class="drone-list" v-if="myDrones.length">
            <div class="drone-item" v-for="d in myDrones" :key="d.id">
              <div class="drone-info">
                <span class="drone-name">{{ d.drone_model?.name || '未知机型' }}</span>
                <span class="drone-brand">{{ d.drone_model?.brand }}</span>
                <span v-if="d.is_primary" class="primary-tag">主力机</span>
              </div>
              <div class="drone-meta">
                <span v-if="d.notes">{{ d.notes }}</span>
              </div>
              <button class="remove-btn" @click="handleRemoveDrone(d.id)">移除</button>
            </div>
          </div>
          <div class="empty-state" v-else>暂未持有任何机型</div>
        </div>
      </el-tab-pane>

      <el-tab-pane label="修改密码" name="password">
        <div class="password-card">
          <div class="field">
            <label>旧密码</label>
            <el-input v-model="pwdForm.old_password" type="password" show-password />
          </div>
          <div class="field">
            <label>新密码</label>
            <el-input v-model="pwdForm.new_password" type="password" show-password />
          </div>
          <button class="save-btn" @click="changePwd">修改密码</button>
        </div>
      </el-tab-pane>

      <el-tab-pane label="我的动态" name="activity">
        <div class="activity-list" v-if="activities.length">
          <div class="activity-item" v-for="item in activities" :key="item.id">
            <span class="activity-type" :class="item.type">{{ item.type === 'post' ? '发帖' : '评论' }}</span>
            <div class="activity-content">
              <template v-if="item.type === 'post'">
                <span class="activity-title">{{ item.title }}</span>
                <span class="activity-meta">在 {{ item.category }} 板块</span>
              </template>
              <template v-else>
                <span class="activity-text">{{ item.content }}</span>
                <router-link :to="`/post/${item.post_id}`" class="activity-link">查看帖子</router-link>
              </template>
            </div>
            <span class="activity-time">{{ formatTime(item.created_at) }}</span>
          </div>
        </div>
        <div class="empty-state" v-else>暂无活动</div>
      </el-tab-pane>
    </el-tabs>

    <el-dialog v-model="showAddDrone" title="添加机型" width="400">
      <el-form label-width="80px">
        <el-form-item label="机型">
          <el-select v-model="addDroneForm.drone_model_id" filterable remote :remote-method="searchDrones" placeholder="搜索机型..." style="width:100%" :loading="droneSearchLoading">
            <el-option v-for="d in droneSearchResults" :key="d.id" :label="`${d.brand} ${d.name}`" :value="d.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="主力机"><el-switch v-model="addDroneForm.is_primary" /></el-form-item>
        <el-form-item label="备注"><el-input v-model="addDroneForm.notes" placeholder="如：主力航拍机" /></el-form-item>
      </el-form>
      <template #footer>
        <button class="cancel-btn" @click="showAddDrone = false">取消</button>
        <button class="save-btn" @click="handleAddDrone">确定</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/pinia/user'
import { getProfile, updateProfile, changePassword, getUserPosts, getUserFavorites, getUserLikes, getUserActivity } from '@/api/user'
import { getToken } from '@/utils/auth'
import { getUserDrones, addUserDrone, removeUserDrone, searchDroneModels } from '@/api/droneModel'
import PostCard from '@/components/PostCard.vue'
import { formatTime } from '@/utils/format'

const userStore = useUserStore()
const activeTab = ref('profile')
const profileForm = reactive({ nickname: '', bio: '', drone_model: '', flight_hours: 0, flight_area: '', avatar: '' })
const pwdForm = reactive({ old_password: '', new_password: '' })
const myPosts = ref([])
const myFavorites = ref([])
const myLikes = ref([])
const myDrones = ref([])
const showAddDrone = ref(false)
const droneSearchResults = ref([])
const droneSearchLoading = ref(false)
const addDroneForm = reactive({ drone_model_id: null, is_primary: false, notes: '' })
const activities = ref([])
const uploadHeaders = computed(() => ({ Authorization: `Bearer ${getToken()}` }))

onMounted(async () => {
  try {
    const res = await getProfile()
    Object.assign(profileForm, res.data)
  } catch (e) { /* ignore */ }
})

async function saveProfile() {
  try {
    await updateProfile({ nickname: profileForm.nickname, bio: profileForm.bio, drone_model: profileForm.drone_model, flight_hours: profileForm.flight_hours, flight_area: profileForm.flight_area })
    await userStore.fetchProfile()
    ElMessage.success('保存成功')
  } catch (e) { ElMessage.error('保存失败') }
}
function handleAvatarSuccess(res) { if (res.code === 200) { profileForm.avatar = res.data?.avatar; userStore.fetchProfile() } }
async function changePwd() {
  try {
    await changePassword(pwdForm)
    ElMessage.success('密码修改成功')
    pwdForm.old_password = ''; pwdForm.new_password = ''
  } catch (e) { ElMessage.error('修改失败') }
}

watch(activeTab, async (tab) => {
  try {
    if (tab === 'posts') { const r = await getUserPosts({ page: 1, page_size: 20 }); myPosts.value = r.data?.list || [] }
    else if (tab === 'favorites') { const r = await getUserFavorites({ page: 1, page_size: 20 }); myFavorites.value = r.data?.list || [] }
    else if (tab === 'likes') { const r = await getUserLikes({ page: 1, page_size: 20 }); myLikes.value = r.data?.list || [] }
    else if (tab === 'drones') { const r = await getUserDrones(); myDrones.value = r.data || [] }
    else if (tab === 'activity') { const r = await getUserActivity({ limit: 20 }); activities.value = r.data || [] }
  } catch (e) { /* silent */ }
})

async function searchDrones(query) {
  if (!query) { droneSearchResults.value = []; return }
  droneSearchLoading.value = true
  try {
    const res = await searchDroneModels({ keyword: query, page: 1, page_size: 20 })
    droneSearchResults.value = res.data?.list || []
  } finally { droneSearchLoading.value = false }
}

async function handleAddDrone() {
  if (!addDroneForm.drone_model_id) { ElMessage.warning('请选择机型'); return }
  try {
    await addUserDrone(addDroneForm)
    ElMessage.success('添加成功')
    showAddDrone.value = false
    addDroneForm.drone_model_id = null; addDroneForm.is_primary = false; addDroneForm.notes = ''
    const r = await getUserDrones(); myDrones.value = r.data || []
  } catch (e) { ElMessage.error('添加失败') }
}

async function handleRemoveDrone(id) {
  try {
    await removeUserDrone(id)
    ElMessage.success('已移除')
    myDrones.value = myDrones.value.filter(d => d.id !== id)
  } catch (e) { ElMessage.error('移除失败') }
}
</script>

<style scoped lang="scss">
.user-center {
  max-width: 800px;
  margin: 0 auto;
  background: $color-surface;
  border-radius: $r-lg;
  padding: 24px;
  border: 1px solid $color-border-light;
  box-shadow: $s-md;
}
.profile-card { max-width: 520px; }
.avatar-section {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 24px;
}
.avatar-large {
  width: 80px; height: 80px; border-radius: $r-full; overflow: hidden;
  img { width: 100%; height: 100%; object-fit: cover; }
}
.avatar-fallback-lg {
  width: 100%; height: 100%;
  background: linear-gradient(135deg, $color-primary, );
  color: #fff;
  display: flex; align-items: center; justify-content: center;
  font-size: 28px; font-weight: 600;
}
.upload-btn {
  padding: 6px 14px;
  background: none;
  border: 1px solid $color-border;
  border-radius: $r-sm;
  color: $color-text-secondary;
  font-size: 13px;
  cursor: pointer;
  transition: all $t-base;
  &:hover { border-color: $color-primary; color: $color-primary; }
}
.field {
  margin-bottom: 16px;
  label { display: block; font-size: 13px; color: $color-text-muted; margin-bottom: 6px; font-weight: 500; }
}
.field-row { display: flex; gap: 16px; .field { flex: 1; } }
.save-btn {
  padding: 9px 24px;
  background: linear-gradient(135deg, $color-primary, $color-primary-dark);
  color: $color-surface-alt;
  border: none;
  border-radius: $r-sm;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: all $t-base;
  margin-top: 8px;
  box-shadow: 0 0 12px rgba(45,106,79,0.2);
  &:hover { box-shadow: 0 0 20px rgba(45,106,79,0.4); transform: translateY(-1px); }
}
.password-card { max-width: 400px; }
.post-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(270px, 1fr));
  gap: 16px;
}
.empty-state { text-align: center; padding: 48px 0; color: $color-text-disabled; font-size: 14px; }

.activity-list { display: flex; flex-direction: column; gap: 12px; max-width: 600px; }
.activity-item {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 12px 14px;
  background: $color-bg;
  border-radius: $r-md;
  border-left: 3px solid $color-primary;
}
.activity-type {
  font-size: 11px;
  padding: 2px 8px;
  border-radius: $r-md;
  font-weight: 500;
  flex-shrink: 0;
  &.post { background: $color-primary-bg; color: $color-primary; }
  &.comment { background: $color-primary-bg; color: $color-primary; }
}
.activity-content { flex: 1; min-width: 0; }
.activity-title { font-size: 14px; color: $color-text; font-weight: 500; display: block; }
.activity-text { font-size: 14px; color: $color-text-secondary; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; display: block; }
.activity-meta { font-size: 12px; color: $color-text-muted; display: block; margin-top: 2px; }
.activity-link { color: $color-primary; text-decoration: none; font-size: 12px; }
.activity-time { font-size: 12px; color: $color-text-disabled; white-space: nowrap; flex-shrink: 0; }

.drone-section { max-width: 600px; }
.drone-header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 16px; }
.drone-count { font-size: 13px; color: $color-text-muted; }
.add-drone-btn {
  padding: 6px 14px;
  background: $color-primary;
  color: $color-surface-alt;
  border: none;
  border-radius: $r-sm;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: all $t-base;
  &:hover { box-shadow: 0 0 12px rgba(45,106,79,0.3); }
}
.drone-list { display: flex; flex-direction: column; gap: 8px; }
.drone-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 14px;
  background: $color-bg;
  border-radius: $r-md;
}
.drone-info { flex: 1; display: flex; align-items: center; gap: 8px; min-width: 0; }
.drone-name { font-size: 14px; font-weight: 500; color: $color-text; }
.drone-brand { font-size: 12px; color: $color-text-muted; }
.primary-tag { font-size: 11px; padding: 1px 6px; background: $color-accent-bg; color: $color-warning; border-radius: $r-md; }
.drone-meta { font-size: 12px; color: $color-text-muted; }
.remove-btn {
  padding: 4px 10px;
  background: none;
  border: 1px solid $color-border;
  border-radius: $r-md;
  color: $color-text-muted;
  font-size: 12px;
  cursor: pointer;
  transition: all $t-base;
  flex-shrink: 0;
  &:hover { border-color: $color-danger; color: $color-danger; }
}
.cancel-btn {
  padding: 8px 18px;
  background: $color-surface;
  border: 1px solid $color-border;
  border-radius: $r-sm;
  font-size: 14px;
  color: $color-text-secondary;
  cursor: pointer;
  transition: all $t-base;
  &:hover { border-color: $color-text-muted; color: $color-text; }
}
</style>
