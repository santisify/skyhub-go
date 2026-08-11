<template>
  <div class="register-page">
    <div class="register-bg-shapes"></div>
    <div class="register-card">
      <div class="register-header">
        <div class="reg-logo-wrap">
          <svg class="reg-logo" viewBox="0 0 24 24" width="36" height="36" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
            <path d="M12 2L2 7l10 5 10-5-10-5z"/><path d="M2 17l10 5 10-5"/><path d="M2 12l10 5 10-5"/>
          </svg>
        </div>
        <h2>加入 SkyHub</h2>
        <p>创建你的账号，开启飞行之旅</p>
      </div>
      <el-form ref="formRef" :model="form" :rules="rules" label-width="0" size="large">
        <el-form-item prop="username">
          <el-input v-model="form.username" placeholder="用户名（3-20个字符）" prefix-icon="User" />
        </el-form-item>
        <el-form-item prop="nickname">
          <el-input v-model="form.nickname" placeholder="昵称" prefix-icon="UserFilled" />
        </el-form-item>
        <el-form-item prop="password">
          <el-input v-model="form.password" type="password" placeholder="密码（至少6位）" prefix-icon="Lock" show-password />
        </el-form-item>
        <el-form-item prop="confirmPassword">
          <el-input v-model="form.confirmPassword" type="password" placeholder="确认密码" prefix-icon="Lock" show-password />
        </el-form-item>
        <el-form-item>
          <button type="button" class="reg-btn" :class="{ loading }" @click="handleRegister" :disabled="loading">
            <svg v-if="loading" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="spin"><path d="M21 12a9 9 0 1 1-6.219-8.56"/></svg>
            {{ loading ? '注册中...' : '注 册' }}
          </button>
        </el-form-item>
      </el-form>
      <div class="register-footer">
        已有账号？<router-link to="/login">立即登录</router-link>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore } from '@/pinia/user'
import { ElMessage } from 'element-plus'

const router = useRouter()
const userStore = useUserStore()
const formRef = ref()
const loading = ref(false)
const form = reactive({ username: '', nickname: '', password: '', confirmPassword: '' })
const validateConfirm = (rule, value, callback) => {
  if (value !== form.password) callback(new Error('两次输入密码不一致')); else callback()
}
const rules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }, { min: 3, max: 20, message: '3-20个字符', trigger: 'blur' }],
  nickname: [{ required: true, message: '请输入昵称', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }, { min: 6, message: '密码至少6位', trigger: 'blur' }],
  confirmPassword: [{ required: true, message: '请确认密码', trigger: 'blur' }, { validator: validateConfirm, trigger: 'blur' }]
}

async function handleRegister() {
  await formRef.value?.validate()
  loading.value = true
  try {
    await userStore.register({ username: form.username, nickname: form.nickname, password: form.password })
    ElMessage.success('注册成功，请登录')
    router.push('/login')
  } finally { loading.value = false }
}
</script>

<style scoped lang="scss">
.register-page {
  min-height: 80vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px 20px;
  position: relative;
}
.register-bg-shapes {
  position: absolute;
  inset: 0;
  background:
    radial-gradient(ellipse 50% 60% at 70% 20%, rgba(22,119,255,0.07) 0%, transparent 60%),
    radial-gradient(ellipse 40% 50% at 20% 80%, rgba(255,125,0,0.05) 0%, transparent 60%);
  pointer-events: none;
}
.register-card {
  width: 100%;
  max-width: 400px;
  background: $bg-card;
  border-radius: $radius-lg;
  padding: 40px 32px;
  border: 1px solid $border-light;
  box-shadow: $shadow-card;
  position: relative;
}
.register-header { text-align: center; margin-bottom: 32px; }
.reg-logo-wrap {
  width: 56px; height: 56px;
  margin: 0 auto 16px;
  background: $primary-bg;
  border-radius: $radius;
  display: flex; align-items: center; justify-content: center;
}
.reg-logo { color: $primary-color; }
h2 { font-size: 22px; font-weight: 700; color: $text-primary; margin-bottom: 6px; letter-spacing: -0.01em; }
p { color: $text-muted; font-size: 14px; }
.reg-btn {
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
.register-footer { text-align: center; color: $text-muted; font-size: 14px; margin-top: 20px; a { color: $primary-color; font-weight: 500; } }
</style>
