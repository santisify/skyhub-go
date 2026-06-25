<template>
  <div class="login-page">
    <div class="login-card">
      <div class="login-header">
        <svg class="login-logo" viewBox="0 0 24 24" width="32" height="32" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
          <path d="M12 2L2 7l10 5 10-5-10-5z"/><path d="M2 17l10 5 10-5"/><path d="M2 12l10 5 10-5"/>
        </svg>
        <h2>登录 SkyHub</h2>
        <p>欢迎回来</p>
      </div>
      <el-form ref="formRef" :model="form" :rules="rules" label-width="0" size="large">
        <el-form-item prop="username">
          <el-input v-model="form.username" placeholder="用户名" />
        </el-form-item>
        <el-form-item prop="password">
          <el-input v-model="form.password" type="password" placeholder="密码" show-password @keyup.enter="handleLogin" />
        </el-form-item>
        <el-form-item>
          <button type="button" class="login-btn" :class="{ loading }" @click="handleLogin" :disabled="loading">
            {{ loading ? '登录中...' : '登 录' }}
          </button>
        </el-form-item>
      </el-form>
      <div class="login-footer">
        还没有账号？<router-link to="/register">立即注册</router-link>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useUserStore } from '@/pinia/user'
import { useAppStore } from '@/pinia/app'
import { ElMessage } from 'element-plus'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()
const appStore = useAppStore()
const formRef = ref()
const loading = ref(false)
const form = reactive({ username: '', password: '' })
const rules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }]
}

async function handleLogin() {
  await formRef.value?.validate()
  loading.value = true
  try {
    await userStore.login(form)
    ElMessage.success('登录成功')
    appStore.fetchUnreadCount()
    router.push(route.query.redirect || '/')
  } finally { loading.value = false }
}
</script>

<style scoped lang="scss">
.login-page {
  min-height: 80vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px 20px;
}
.login-card {
  width: 100%;
  max-width: 380px;
  background: #fff;
  border-radius: $radius-lg;
  padding: 40px 32px;
}
.login-header {
  text-align: center;
  margin-bottom: 32px;
}
.login-logo { color: $primary-color; margin-bottom: 16px; }
h2 {
  font-size: 22px;
  font-weight: 600;
  color: $text-primary;
  margin-bottom: 6px;
}
p {
  color: $text-muted;
  font-size: 14px;
}
.login-btn {
  width: 100%;
  padding: 10px 0;
  background: $primary-color;
  color: #fff;
  border: none;
  border-radius: $radius-sm;
  font-size: 15px;
  font-weight: 500;
  cursor: pointer;
  transition: background $transition;
  &:hover:not(.loading) { background: $primary-dark; }
  &.loading { opacity: 0.7; cursor: not-allowed; }
}
.login-footer {
  text-align: center;
  color: $text-muted;
  font-size: 14px;
  margin-top: 20px;
  a { color: $primary-color; font-weight: 500; }
}
</style>
