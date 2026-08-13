<template>
  <div class="register-page">
    <div class="register-bg">
      <div class="grid-overlay"></div>
      <div class="glow-1"></div>
      <div class="glow-2"></div>
    </div>
    <div class="register-container">
      <div class="register-card">
        <div class="register-header">
          <div class="register-logo">
            <svg viewBox="0 0 24 24" width="32" height="32" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
              <path d="M12 2L2 7l10 5 10-5-10-5z"/><path d="M2 17l10 5 10-5"/><path d="M2 12l10 5 10-5"/>
            </svg>
          </div>
          <h1 class="register-title">创建账号</h1>
          <p class="register-subtitle">加入 SkyHub 无人机社区</p>
        </div>
        <el-form ref="formRef" :model="form" :rules="rules" class="register-form" @submit.prevent="handleRegister">
          <el-form-item prop="username">
            <el-input v-model="form.username" placeholder="用户名" size="large" :prefix-icon="'User'" />
          </el-form-item>
          <el-form-item prop="email">
            <el-input v-model="form.email" placeholder="邮箱" size="large" :prefix-icon="'Message'" />
          </el-form-item>
          <el-form-item prop="password">
            <el-input v-model="form.password" type="password" placeholder="密码 (至少6位)" size="large" show-password :prefix-icon="'Lock'" />
          </el-form-item>
          <el-form-item prop="confirm_password">
            <el-input v-model="form.confirm_password" type="password" placeholder="确认密码" size="large" show-password :prefix-icon="'Lock'" />
          </el-form-item>
          <el-form-item>
            <button type="submit" class="register-btn" :disabled="loading">
              <svg v-if="loading" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="spin"><path d="M21 12a9 9 0 1 1-6.219-8.56"/></svg>
              {{ loading ? '注册中...' : '注册' }}
            </button>
          </el-form-item>
        </el-form>
        <div class="register-footer">
          <span>已有账号?</span>
          <router-link to="/login" class="login-link">立即登录</router-link>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { register as apiRegister } from '@/api/auth'

const router = useRouter()
const formRef = ref(null)
const loading = ref(false)
const form = reactive({ username: '', email: '', password: '', confirm_password: '' })

const rules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 20, message: '用户名3-20个字符', trigger: 'blur' }
  ],
  email: [
    { required: true, message: '请输入邮箱', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, message: '密码至少6位', trigger: 'blur' }
  ],
  confirm_password: [
    { required: true, message: '请确认密码', trigger: 'blur' },
    {
      validator: (rule, value, callback) => {
        if (value !== form.password) { callback(new Error('两次密码不一致')) }
        else { callback() }
      },
      trigger: 'blur'
    }
  ]
}

async function handleRegister() {
  try {
    await formRef.value.validate()
  } catch { return }

  loading.value = true
  try {
    await apiRegister(form)
    ElMessage.success('注册成功，请登录')
    router.push('/login')
  } catch (e) {
    ElMessage.error(e?.response?.data?.message || '注册失败，请重试')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped lang="scss">
.register-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
  overflow: hidden;
  background: $color-surface-alt;
  padding: 20px;
}
.register-bg {
  position: absolute;
  inset: 0;
  overflow: hidden;
}
.grid-overlay {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(45,106,79,0.04) 1px, transparent 1px),
    linear-gradient(90deg, rgba(45,106,79,0.04) 1px, transparent 1px);
  background-size: 50px 50px;
}
.glow-1 {
  position: absolute;
  top: -20%;
  right: -10%;
  width: 60%;
  height: 60%;
  background: radial-gradient(circle, rgba(183,110,121,0.12) 0%, transparent 70%);
}
.glow-2 {
  position: absolute;
  bottom: -20%;
  left: -10%;
  width: 60%;
  height: 60%;
  background: radial-gradient(circle, rgba(45,106,79,0.1) 0%, transparent 70%);
}
.register-container {
  position: relative;
  z-index: 1;
  width: 100%;
  max-width: 420px;
}
.register-card {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: $r-lg;
  padding: 40px 32px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  box-shadow: 0 8px 40px rgba(0, 0, 0, 0.3);
}
.register-header { text-align: center; margin-bottom: 28px; }
.register-logo {
  width: 56px; height: 56px;
  margin: 0 auto 14px;
  background: linear-gradient(135deg, $color-secondary, $color-primary);
  border-radius: $r-lg;
  display: flex; align-items: center; justify-content: center;
  color: #fff;
  box-shadow: 0 0 24px rgba(183,110,121,0.3);
}
.register-title {
  font-size: 24px;
  font-weight: 800;
  color: $color-text;
  margin-bottom: 6px;
  letter-spacing: -0.5px;
}
.register-subtitle {
  font-size: 14px;
  color: $color-text-muted;
}
.register-form {
  .el-form-item { margin-bottom: 18px; }
}
.register-btn {
  width: 100%;
  padding: 12px;
  background: linear-gradient(135deg, $color-secondary, $color-primary);
  color: #fff;
  border: none;
  border-radius: $r-md;
  font-size: 15px;
  font-weight: 700;
  cursor: pointer;
  transition: all $t-base;
  box-shadow: 0 0 20px rgba(183,110,121,0.3);
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  &:hover:not(:disabled) {
    transform: translateY(-1px);
    box-shadow: 0 0 30px rgba(183,110,121,0.5);
  }
  &:disabled { opacity: 0.7; cursor: not-allowed; }
}
.spin { animation: spin 1s linear infinite; }
@keyframes spin { from { transform: rotate(0deg); } to { transform: rotate(360deg); } }
.register-footer {
  text-align: center;
  margin-top: 24px;
  font-size: 14px;
  color: $color-text-muted;
}
.login-link {
  color: $color-text-muted;
  font-weight: 600;
  text-decoration: none;
  &:hover { text-decoration: underline; }
}
</style>
