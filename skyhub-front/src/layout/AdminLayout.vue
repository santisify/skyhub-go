<template>
  <div class="admin-layout">
    <aside class="admin-sidebar">
      <div class="sidebar-logo">
        <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
          <path d="M12 2L2 7l10 5 10-5-10-5z"/><path d="M2 17l10 5 10-5"/><path d="M2 12l10 5 10-5"/>
        </svg>
        <span>SkyHub</span>
      </div>
      <nav class="sidebar-nav">
        <template v-if="userStore.isAdmin()">
          <router-link to="/admin" class="nav-item" :class="{ active: route.path === '/admin' }">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="3" width="7" height="7"/><rect x="14" y="3" width="7" height="7"/><rect x="3" y="14" width="7" height="7"/><rect x="14" y="14" width="7" height="7"/></svg>
            数据统计
          </router-link>
          <router-link to="/admin/users" class="nav-item" :class="{ active: route.path === '/admin/users' }">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/></svg>
            用户管理
          </router-link>
          <router-link to="/admin/categories" class="nav-item" :class="{ active: route.path === '/admin/categories' }">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="3" width="7" height="7"/><rect x="14" y="3" width="7" height="7"/><rect x="3" y="14" width="7" height="7"/><rect x="14" y="14" width="7" height="7"/></svg>
            板块管理
          </router-link>
          <router-link to="/admin/notices" class="nav-item" :class="{ active: route.path === '/admin/notices' }">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"/><path d="M13.73 21a2 2 0 0 1-3.46 0"/></svg>
            公告管理
          </router-link>
          <router-link to="/admin/sensitive-words" class="nav-item" :class="{ active: route.path === '/admin/sensitive-words' }">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/></svg>
            敏感词管理
          </router-link>
          <router-link to="/admin/drone-models" class="nav-item" :class="{ active: route.path === '/admin/drone-models' }">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 2L2 7l10 5 10-5-10-5z"/><path d="M2 17l10 5 10-5"/><path d="M2 12l10 5 10-5"/></svg>
            机型管理
          </router-link>
        </template>
        <template v-else>
          <router-link to="/mod" class="nav-item" :class="{ active: route.path === '/mod' }">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>
            帖子管理
          </router-link>
        </template>
      </nav>
      <div class="sidebar-footer">
        <button class="back-btn" @click="$router.push('/')">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="19" y1="12" x2="5" y2="12"/><polyline points="12 19 5 12 12 5"/></svg>
          返回前台
        </button>
      </div>
    </aside>
    <div class="admin-main-wrap">
      <header class="admin-header">
        <h1 class="page-title">{{ route.meta.title }}</h1>
        <span class="admin-name">{{ userStore.userInfo?.nickname }}</span>
      </header>
      <main class="admin-main">
        <router-view />
      </main>
    </div>
  </div>
</template>

<script setup>
import { useRoute } from 'vue-router'
import { useUserStore } from '@/pinia/user'
const route = useRoute()
const userStore = useUserStore()
</script>

<style scoped lang="scss">
.admin-layout {
  display: flex;
  min-height: 100vh;
  background: $bg-page;
}
.admin-sidebar {
  width: $sidebar-width;
  background: $bg-dark;
  border-right: 1px solid rgba(0, 212, 255, 0.1);
  display: flex;
  flex-direction: column;
  flex-shrink: 0;
  position: fixed;
  top: 0; bottom: 0; left: 0;
  z-index: 100;
  box-shadow: 4px 0 20px rgba(0, 0, 0, 0.3);
}
.sidebar-logo {
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  color: $primary-color;
  font-size: 16px;
  font-weight: 700;
  border-bottom: 1px solid rgba(255,255,255,0.06);
  letter-spacing: -0.02em;
  text-shadow: 0 0 16px rgba(0, 212, 255, 0.4);
}
.sidebar-nav {
  flex: 1;
  padding: 12px 10px;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.nav-item {
  display: flex; align-items: center; gap: 10px;
  padding: 9px 12px;
  color: $text-on-dark-muted;
  font-size: 14px;
  border-radius: $radius-sm;
  text-decoration: none;
  transition: all $transition;
  font-weight: 500;
  &:hover { background: rgba(255,255,255,0.05); color: $text-on-dark; }
  &.active {
    background: rgba(0, 212, 255, 0.12);
    color: $primary-color;
    font-weight: 600;
    box-shadow: inset 3px 0 0 $primary-color;
  }
}
.sidebar-footer { padding: 12px; border-top: 1px solid rgba(255,255,255,0.06); }
.back-btn {
  display: flex; align-items: center; gap: 6px;
  width: 100%; padding: 8px 14px;
  background: none;
  border: 1px solid rgba(255,255,255,0.1);
  border-radius: $radius-sm;
  color: $text-on-dark-muted;
  font-size: 13px;
  cursor: pointer;
  transition: all $transition;
  justify-content: center;
  &:hover { border-color: $primary-color; color: $primary-color; }
}
.admin-main-wrap {
  flex: 1;
  margin-left: $sidebar-width;
  display: flex;
  flex-direction: column;
}
.admin-header {
  height: 60px;
  padding: 0 28px;
  display: flex; align-items: center; justify-content: space-between;
  background: $bg-card;
  border-bottom: 1px solid $border-light;
  position: sticky; top: 0;
  z-index: 50;
  box-shadow: $shadow-sm;
}
.page-title { font-size: 16px; font-weight: 600; color: $text-primary; }
.admin-name { font-size: 13px; color: $text-muted; }
.admin-main {
  flex: 1;
  padding: 24px 28px;
  overflow-y: auto;
}
</style>
