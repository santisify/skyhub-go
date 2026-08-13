<template>
  <div class="login-page">
    <div class="login-bg">
      <div class="grid-overlay"></div>
      <div class="glow-1"></div>
      <div class="glow-2"></div>
    </div>
    <div class="login-container">
      <div class="login-card">
        <div class="login-header">
          <div class="login-logo">
            <svg viewBox="0 0 24 24" width="32" height="32" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
              <path d="M12 2L2 7l10 5 10-5-10-5z"/><path d="M2 17l10 5 10-5"/><path d="M2 12l10 5 10-5"/>
            </svg>
          </div>
          <h1 class="login-title">欢迎回来</h1>
          <p class="login-subtitle">登录你的 SkyHub 账号</p>
        </div>
        <el-form ref="formRef" :model="form" :rules="rules" class="login-form" @submit.prevent="handleLogin">
          <el-form-item prop="username">
            <el-input v-model="form.username" placeholder="用户名 / 邮箱" size="large" :prefix-icon="'User'" />
          </el-form-item>
          <el-form-item prop="password">
            <el-input v-model="form.password" type="password" placeholder="密码" size="large" show-password :prefix-icon="'Lock'" />
          </el-form-item>
          <div class="form-extra">
            <el-checkbox v-model="form.remember">记住我</el-checkbox>
            <router-link to="/" class="forgot-link">忘记密码?</router-link>
          </div>
          <el-form-item>
            <button type="submit" class="login-btn" :disabled="loading">
              <svg v-if="loading" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="spin"><path d="M21 12a9 9 0 1 1-6.219-8.56"/></svg>
              {{ loading ? '登录中...' : '登录' }}
            </button>
          </el-form-item>
        </el-form>
        <div class="login-footer">
          <span>还没有账号?</span>
          <router-link to="/register" class="register-link">立即注册</router-link>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/pinia/user'
import { login as apiLogin } from '@/api/auth'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()
const formRef = ref(null)
const loading = ref(false)
const form = reactive({ username: '', password: '', remember: false })

const rules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }, { min: 6, message: '密码至少6位', trigger: 'blur' }]
}

async function handleLogin() {
  try {
    await formRef.value.validate()
  } catch { return }

  loading.value = true
  try {
    await apiLogin(form)
    await userStore.login(form)
    ElMessage.success('登录成功')
    const redirect = route.query.redirect || '/'
    router.push(redirect)
  } catch (e) {
    ElMessage.error(e?.response?.data?.message || '登录失败，请检查用户名和密码')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped lang="scss">
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
  overflow: hidden;
  background: $bg-dark;
  padding: 20px;
}
.login-bg {
  position: absolute;
  inset: 0;
  overflow: hidden;
}
.grid-overlay {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(0, 212, 255, 0.04) 1px, transparent 1px),
    linear-gradient(90deg, rgba(0, 212, 255, 0.04) 1px, transparent 1px);
  background-size: 50px 50px;
}
.glow-1 {
  position: absolute;
  top: -20%;
  left: -10%;
  width: 60%;
  height: 60%;
  background: radial-gradient(circle, rgba(0, 212, 255, 0.12) 0%, transparent 70%);
}
.glow-2 {
  position: absolute;
  bottom: -20%;
  right: -10%;
  width: 60%;
  height: 60%;
  background: radial-gradient(circle, rgba(124, 58, 237, 0.1) 0%, transparent 70%);
}
.login-container {
  position: relative;
  z-index: 1;
  width: 100%;
  max-width: 420px;
}
.login-card {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: $radius-lg;
  padding: 40px 32px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  box-shadow: 0 8px 40px rgba(0, 0, 0, 0.3);
}
.login-header { text-align: center; margin-bottom: 28px; }
.login-logo {
  width: 56px; height: 56px;
  margin: 0 auto 14px;
  background: linear-gradient(135deg, $primary-color, $neon-purple);
  border-radius: $radius-lg;
  display: flex; align-items: center; justify-content: center;
  color: #fff;
  box-shadow: 0 0 24px rgba(0, 212, 255, 0.3);
}
.login-title {
  font-size: 24px;
  font-weight: 800;
  color: $text-primary;
  margin-bottom: 6px;
  letter-spacing: -0.5px;
}
.login-subtitle {
  font-size: 14px;
  color: $text-muted;
}
.login-form {
  .el-form-item { margin-bottom: 18px; }
}
.form-extra {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 18px;
  font-size: 13px;
}
.forgot-link {
  color: $primary-color;
  text-decoration: none;
  &:hover { text-decoration: underline; }
}
.login-btn {
  width: 100%;
  padding: 12px;
  background: linear-gradient(135deg, $primary-color, $primary-dark);
  color: $bg-dark;
  border: none;
  border-radius: $radius;
  font-size: 15px;
  font-weight: 700;
  cursor: pointer;
  transition: all $transition;
  box-shadow: 0 0 20px rgba(0, 212, 255, 0.3);
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  &:hover:not(:disabled) {
    transform: translateY(-1px);
    box-shadow: 0 0 30px rgba(0, 212, 255, 0.5);
  }
  &:disabled { opacity: 0.7; cursor: not-allowed; }
}
.spin { animation: spin 1s linear infinite; }
@keyframes spin { from { transform: rotate(0deg); } to { transform: rotate(360deg); } }
.login-footer {
  text-align: center;
  margin-top: 24px;
  font-size: 14px;
  color: $text-muted;
  span { margin-right: 4px; }
}
.register-link {
  color: $primary-color;
  font-weight: 600;
  text-decoration: none;
  &:hover { text-decoration: underline; }
}
</style>
