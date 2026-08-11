<template>
  <div class="login-page">
    <div class="login-bg-shapes"></div>
    <div class="login-card">
      <div class="login-header">
        <div class="login-logo-wrap">
          <svg class="login-logo" viewBox="0 0 24 24" width="36" height="36" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
            <path d="M12 2L2 7l10 5 10-5-10-5z"/>
            <path d="M2 17l10 5 10-5"/>
            <path d="M2 12l10 5 10-5"/>
          </svg>
        </div>
        <h2>登录 SkyHub</h2>
        <p>欢迎回来，飞友</p>
      </div>
      <el-form ref="formRef" :model="form" :rules="rules" label-width="0" size="large">
        <el-form-item prop="username">
          <el-input v-model="form.username" placeholder="用户名" prefix-icon="User" />
        </el-form-item>
        <el-form-item prop="password">
          <el-input v-model="form.password" type="password" placeholder="密码" prefix-icon="Lock" show-password @keyup.enter="handleLogin" />
        </el-form-item>
        <el-form-item>
          <button type="button" class="login-btn" :class="{ loading }" @click="handleLogin" :disabled="loading">
            <svg v-if="loading" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="spin"><path d="M21 12a9 9 0 1 1-6.219-8.56"/></svg>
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
  position: relative;
}
.login-bg-shapes {
  position: absolute;
  inset: 0;
  background:
    radial-gradient(ellipse 50% 60% at 20% 30%, rgba(22,119,255,0.07) 0%, transparent 60%),
    radial-gradient(ellipse 40% 50% at 80% 70%, rgba(255,125,0,0.05) 0%, transparent 60%);
  pointer-events: none;
}
.login-card {
  width: 100%;
  max-width: 400px;
  background: $bg-card;
  border-radius: $radius-lg;
  padding: 40px 32px;
  border: 1px solid $border-light;
  box-shadow: $shadow-card;
  position: relative;
}
.login-header { text-align: center; margin-bottom: 32px; }
.login-logo-wrap {
  width: 56px; height: 56px;
  margin: 0 auto 16px;
  background: $primary-bg;
  border-radius: $radius;
  display: flex; align-items: center; justify-content: center;
}
.login-logo { color: $primary-color; }
h2 { font-size: 22px; font-weight: 700; color: $text-primary; margin-bottom: 6px; letter-spacing: -0.01em; }
p { color: $text-muted; font-size: 14px; }
.login-btn {
  width: 100%;
  padding: 11px 0;
  background: $primary-color;
  color: #fff;
  border: none;
  border-radius: $radius-sm;
  font-size: 15px;
  font-weight: 600;
  cursor: pointer;
  transition: all $transition;
  display: flex; align-items: center; justify-content: center; gap: 8px;
  box-shadow: 0 2px 10px rgba(22,119,255,0.25);
  &:hover:not(.loading) { background: $primary-dark; transform: translateY(-1px); box-shadow: 0 4px 16px rgba(22,119,255,0.35); }
  &.loading { opacity: 0.8; cursor: not-allowed; }
}
.spin { animation: spin 0.8s linear infinite; }
@keyframes spin { to { transform: rotate(360deg); } }
.login-footer { text-align: center; color: $text-muted; font-size: 14px; margin-top: 20px; a { color: $primary-color; font-weight: 500; } }
</style>
