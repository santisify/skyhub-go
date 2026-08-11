<template>
  <nav class="navbar" :class="{ scrolled: isScrolled }">
    <div class="navbar-inner">
      <router-link to="/" class="logo">
        <svg class="logo-icon" viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <path d="M12 2L2 7l10 5 10-5-10-5z"/>
          <path d="M2 17l10 5 10-5"/>
          <path d="M2 12l10 5 10-5"/>
        </svg>
        <span>SkyHub</span>
      </router-link>

      <div class="nav-links">
        <router-link to="/" class="nav-link">首页</router-link>
        <router-link to="/dr-models" class="nav-link">机型库</router-link>
        <router-link to="/search" class="nav-link">发现</router-link>
        <router-link to="/notices" class="nav-link">公告</router-link>
      </div>

      <div class="nav-right">
        <template v-if="userStore.isLoggedIn">
          <router-link to="/create-post" class="nav-btn-create">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
            发帖
          </router-link>
          <button class="icon-btn" @click="$router.push('/messages')" aria-label="消息">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
              <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"/>
              <path d="M13.73 21a2 2 0 0 1-3.46 0"/>
            </svg>
            <span class="unread-dot" v-if="appStore.unreadCount > 0"></span>
          </button>
          <el-dropdown trigger="click" @command="handleCommand" placement="bottom-end">
            <div class="user-avatar-wrap" aria-label="用户菜单">
              <img v-if="userStore.userInfo?.avatar" :src="userStore.userInfo.avatar" class="user-avatar-img" loading="lazy" />
              <div v-else class="user-avatar-text">{{ userStore.userInfo?.nickname?.charAt(0) || 'U' }}</div>
            </div>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="create-post">
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"/><path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"/></svg>
                  发帖
                </el-dropdown-item>
                <el-dropdown-item command="user">
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/></svg>
                  个人中心
                </el-dropdown-item>
                <el-dropdown-item command="admin" v-if="userStore.isModOrAdmin()" divided>
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06A1.65 1.65 0 0 0 4.68 15a1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06A1.65 1.65 0 0 0 9 4.68a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06A1.65 1.65 0 0 0 19.4 9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"/></svg>
                  {{ userStore.isAdmin() ? '管理后台' : '版主管理' }}
                </el-dropdown-item>
                <el-dropdown-item command="logout" divided>
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><polyline points="16 17 21 12 16 7"/><line x1="21" y1="12" x2="9" y2="12"/></svg>
                  退出登录
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </template>
        <template v-else>
          <button class="nav-btn-login" @click="$router.push('/login')">登录</button>
          <button class="nav-btn-register" @click="$router.push('/register')">注册</button>
        </template>
      </div>

      <!-- Mobile menu toggle -->
      <button class="mobile-toggle" @click="mobileOpen = !mobileOpen" aria-label="菜单">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
          <line x1="3" y1="6" x2="21" y2="6" /><line x1="3" y1="12" x2="21" y2="12" /><line x1="3" y1="18" x2="21" y2="18" />
        </svg>
      </button>
    </div>

    <!-- Mobile menu -->
    <transition name="slide-down">
      <div class="mobile-menu" v-if="mobileOpen">
        <router-link to="/" class="mobile-link" @click="mobileOpen = false">首页</router-link>
        <router-link to="/dr-models" class="mobile-link" @click="mobileOpen = false">机型库</router-link>
        <router-link to="/search" class="mobile-link" @click="mobileOpen = false">发现</router-link>
        <router-link to="/notices" class="mobile-link" @click="mobileOpen = false">公告</router-link>
        <div class="mobile-divider" v-if="userStore.isLoggedIn"></div>
        <router-link to="/create-post" class="mobile-link mobile-create" v-if="userStore.isLoggedIn" @click="mobileOpen = false">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
          发帖
        </router-link>
        <router-link to="/messages" class="mobile-link" v-if="userStore.isLoggedIn" @click="mobileOpen = false">消息</router-link>
        <router-link to="/user" class="mobile-link" v-if="userStore.isLoggedIn" @click="mobileOpen = false">个人中心</router-link>
        <router-link :to="userStore.isAdmin() ? '/admin' : (userStore.isModOrAdmin() ? '/mod' : '/')" class="mobile-link" v-if="userStore.isModOrAdmin()" @click="mobileOpen = false">管理后台</router-link>
      </div>
    </transition>
  </nav>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore } from '@/pinia/user'
import { useAppStore } from '@/pinia/app'

const router = useRouter()
const userStore = useUserStore()
const appStore = useAppStore()
const isScrolled = ref(false)
const mobileOpen = ref(false)

function onScroll() { isScrolled.value = window.scrollY > 8 }
onMounted(() => {
  window.addEventListener('scroll', onScroll, { passive: true })
  if (userStore.isLoggedIn) appStore.fetchUnreadCount()
})
onUnmounted(() => window.removeEventListener('scroll', onScroll))

function handleCommand(cmd) {
  if (cmd === 'logout') {
    userStore.logout()
    router.push('/login')
  } else if (cmd === 'admin') {
    router.push(userStore.isAdmin() ? '/admin' : '/mod')
  } else {
    router.push('/' + cmd)
  }
}
</script>

<style scoped lang="scss">
.navbar {
  position: fixed;
  top: 0; left: 0; right: 0;
  z-index: 1000;
  background: rgba(255, 255, 255, 0.82);
  backdrop-filter: blur(20px) saturate(180%);
  -webkit-backdrop-filter: blur(20px) saturate(180%);
  border-bottom: 1px solid transparent;
  transition: background $transition-slow, border-color $transition-slow;
  &.scrolled {
    background: rgba(255, 255, 255, 0.96);
    border-bottom-color: $border-light;
    box-shadow: $shadow-sm;
  }
}
.navbar-inner {
  max-width: $content-max-width;
  margin: 0 auto;
  height: $nav-height;
  display: flex;
  align-items: center;
  padding: 0 20px;
  gap: 24px;
}
.logo {
  display: flex;
  align-items: center;
  gap: 7px;
  color: $primary-color;
  font-size: 17px;
  font-weight: 800;
  text-decoration: none;
  letter-spacing: -0.3px;
  white-space: nowrap;
}
.logo-icon { flex-shrink: 0; }

.nav-links {
  display: flex;
  gap: 4px;
}
.nav-link {
  color: $text-secondary;
  text-decoration: none;
  font-size: 14px;
  font-weight: 500;
  padding: 6px 12px;
  border-radius: $radius-round;
  transition: all $transition;
  &:hover { color: $text-primary; background: $bg-hover; }
  &.router-link-exact-active { color: $primary-color; background: $primary-bg; }
}

.nav-right {
  margin-left: auto;
  display: flex;
  align-items: center;
  gap: 6px;
}

.nav-btn-create {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 7px 16px;
  background: $primary-color;
  color: #fff;
  border-radius: $radius-round;
  font-size: 13px;
  font-weight: 600;
  text-decoration: none;
  transition: all $transition;
  box-shadow: 0 2px 8px rgba(22, 119, 255, 0.25);
  &:hover { background: $primary-dark; transform: translateY(-1px); box-shadow: 0 4px 14px rgba(22, 119, 255, 0.35); color: #fff; }
}

.icon-btn {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 36px; height: 36px;
  border-radius: $radius-round;
  background: none;
  border: none;
  color: $text-secondary;
  cursor: pointer;
  transition: all $transition;
  &:hover { background: $bg-hover; color: $text-primary; }
}
.unread-dot {
  position: absolute;
  top: 5px; right: 5px;
  width: 7px; height: 7px;
  background: $danger-color;
  border-radius: 50%;
  border: 1.5px solid #fff;
}

.user-avatar-wrap {
  cursor: pointer;
  padding: 3px;
  border-radius: $radius-round;
  transition: background $transition;
  &:hover { background: $bg-hover; }
}
.user-avatar-img {
  width: 32px; height: 32px;
  border-radius: $radius-round;
  object-fit: cover;
}
.user-avatar-text {
  width: 32px; height: 32px;
  border-radius: $radius-round;
  background: linear-gradient(135deg, $primary-color, $primary-light);
  color: #fff;
  display: flex; align-items: center; justify-content: center;
  font-size: 13px; font-weight: 600;
}

.nav-btn-login {
  padding: 7px 16px;
  background: transparent;
  color: $text-primary;
  border: 1px solid $border-color;
  border-radius: $radius-round;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  transition: all $transition;
  &:hover { border-color: $text-secondary; background: $bg-hover; }
}
.nav-btn-register {
  padding: 7px 16px;
  background: $primary-color;
  color: #fff;
  border: 1px solid $primary-color;
  border-radius: $radius-round;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: all $transition;
  box-shadow: 0 2px 8px rgba(22, 119, 255, 0.2);
  &:hover { background: $primary-dark; border-color: $primary-dark; transform: translateY(-1px); }
}

// Mobile toggle
.mobile-toggle {
  display: none;
  margin-left: auto;
  width: 36px; height: 36px;
  background: none;
  border: none;
  border-radius: $radius-sm;
  color: $text-secondary;
  cursor: pointer;
  transition: all $transition;
  &:hover { background: $bg-hover; color: $text-primary; }
}

// Mobile menu
.mobile-menu {
  display: none;
  flex-direction: column;
  padding: 8px 20px 16px;
  background: rgba(255, 255, 255, 0.98);
  border-bottom: 1px solid $border-light;
  backdrop-filter: blur(20px);
}
.mobile-link {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 11px 12px;
  color: $text-secondary;
  font-size: 15px;
  font-weight: 500;
  text-decoration: none;
  border-radius: $radius;
  transition: all $transition;
  &:hover, &.router-link-exact-active { background: $primary-bg; color: $primary-color; }
  &.mobile-create {
    color: $primary-color;
    font-weight: 600;
  }
}
.mobile-divider { height: 1px; background: $border-light; margin: 4px 12px; }

@media (max-width: 768px) {
  .nav-links, .nav-right { display: none; }
  .mobile-toggle { display: flex; align-items: center; justify-content: center; }
  .mobile-menu.show { display: flex; }
}

// Animation
.slide-down-enter-active, .slide-down-leave-active { transition: all $transition-slow; }
.slide-down-enter-from, .slide-down-leave-to { opacity: 0; transform: translateY(-6px); }
</style>
