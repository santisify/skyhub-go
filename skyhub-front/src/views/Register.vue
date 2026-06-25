<template>
  <div class="register-page">
    <div class="register-card">
      <div class="register-header">
        <svg class="reg-logo" viewBox="0 0 24 24" width="32" height="32" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
          <path d="M12 2L2 7l10 5 10-5-10-5z"/><path d="M2 17l10 5 10-5"/><path d="M2 12l10 5 10-5"/>
        </svg>
        <h2>加入 SkyHub</h2>
        <p>创建你的账号</p>
      </div>
      <el-form ref="formRef" :model="form" :rules="rules" label-width="0" size="large">
        <el-form-item prop="username">
          <el-input v-model="form.username" placeholder="用户名（3-20个字符）" />
        </el-form-item>
        <el-form-item prop="nickname">
          <el-input v-model="form.nickname" placeholder="昵称" />
        </el-form-item>
        <el-form-item prop="password">
          <el-input v-model="form.password" type="password" placeholder="密码（至少6位）" show-password />
        </el-form-item>
        <el-form-item prop="confirmPassword">
          <el-input v-model="form.confirmPassword" type="password" placeholder="确认密码" show-password />
        </el-form-item>
        <el-form-item>
          <button type="button" class="reg-btn" :class="{ loading }" @click="handleRegister" :disabled="loading">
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
}
.register-card {
  width: 100%;
  max-width: 380px;
  background: #fff;
  border-radius: $radius-lg;
  padding: 40px 32px;
}
.register-header {
  text-align: center;
  margin-bottom: 32px;
}
.reg-logo { color: $primary-color; margin-bottom: 16px; }
h2 { font-size: 22px; font-weight: 600; color: $text-primary; margin-bottom: 6px; }
p { color: $text-muted; font-size: 14px; }
.reg-btn {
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
.register-footer {
  text-align: center;
  color: $text-muted;
  font-size: 14px;
  margin-top: 20px;
  a { color: $primary-color; font-weight: 500; }
}
</style>
