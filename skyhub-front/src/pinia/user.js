import { defineStore } from 'pinia'
import { ref } from 'vue'
import { getToken, setToken, removeToken, getUserInfo, setUserInfo, clearAuth } from '@/utils/auth'
import { login as apiLogin, register as apiRegister, logout as apiLogout } from '@/api/auth'
import { getProfile } from '@/api/user'

export const useUserStore = defineStore('user', () => {
  const token = ref(getToken())
  const userInfo = ref(getUserInfo())
  const isLoggedIn = ref(!!token.value)

  // 登录
  async function login(form) {
    const res = await apiLogin(form)
    token.value = res.data.token
    userInfo.value = res.data.user
    setToken(res.data.token)
    setUserInfo(res.data.user)
    isLoggedIn.value = true
    return res
  }

  // 注册
  async function register(form) {
    return await apiRegister(form)
  }

  // 退出
  async function logout() {
    try { await apiLogout() } catch (e) { /* 忽略退出接口错误 */ }
    token.value = null
    userInfo.value = null
    isLoggedIn.value = false
    clearAuth()
  }

  // 刷新用户信息
  async function fetchProfile() {
    const res = await getProfile()
    userInfo.value = res.data
    setUserInfo(res.data)
    return res.data
  }

  // 是否管理员
  function isAdmin() {
    return userInfo.value?.role === 3
  }

  // 是否版主或管理员
  function isModOrAdmin() {
    return userInfo.value?.role >= 2
  }

  return { token, userInfo, isLoggedIn, login, register, logout, fetchProfile, isAdmin, isModOrAdmin }
})
