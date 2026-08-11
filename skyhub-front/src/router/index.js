import { createRouter, createWebHistory } from 'vue-router'
import { getToken, getUserInfo } from '@/utils/auth'

const routes = [
  {
    path: '/',
    component: () => import('@/layout/FrontLayout.vue'),
    children: [
      { path: '', name: 'Home', component: () => import('@/views/Home.vue'), meta: { title: '首页' } },
      { path: 'forum/:id', name: 'Forum', component: () => import('@/views/Forum.vue'), meta: { title: '板块' } },
      { path: 'post/:id', name: 'PostDetail', component: () => import('@/views/PostDetail.vue'), meta: { title: '帖子详情' } },
      { path: 'search', name: 'Search', component: () => import('@/views/Search.vue'), meta: { title: '搜索' } },
      { path: 'notices', name: 'Notices', component: () => import('@/views/Notices.vue'), meta: { title: '公告' } },
      { path: 'create-post', name: 'CreatePost', component: () => import('@/views/CreatePost.vue'), meta: { title: '发帖', requireAuth: true } },
      { path: 'edit-post/:id', name: 'EditPost', component: () => import('@/views/CreatePost.vue'), meta: { title: '编辑帖子', requireAuth: true } },
      { path: 'user', name: 'UserCenter', component: () => import('@/views/UserCenter.vue'), meta: { title: '个人中心', requireAuth: true } },
      { path: 'messages', name: 'MessageCenter', component: () => import('@/views/MessageCenter.vue'), meta: { title: '消息中心', requireAuth: true } },
      { path: 'dr-models', name: 'DrModels', component: () => import('@/views/DrModels.vue'), meta: { title: '机型资料库' } },
      { path: 'dr-models/:id', name: 'DrModelDetail', component: () => import('@/views/DrModelDetail.vue'), meta: { title: '机型详情' } },
    ]
  },
  {
    path: '/mod',
    component: () => import('@/layout/AdminLayout.vue'),
    meta: { requireAuth: true, requireMod: true },
    children: [
      { path: '', name: 'ModDashboard', component: () => import('@/views/admin/PostManage.vue'), meta: { title: '版主管理' } },
    ]
  },
  {
    path: '/admin',
    component: () => import('@/layout/AdminLayout.vue'),
    meta: { requireAuth: true, requireAdmin: true },
    children: [
      { path: '', name: 'AdminDashboard', component: () => import('@/views/admin/Dashboard.vue'), meta: { title: '管理后台' } },
      { path: 'users', name: 'UserManage', component: () => import('@/views/admin/UserManage.vue'), meta: { title: '用户管理' } },
      { path: 'categories', name: 'CategoryManage', component: () => import('@/views/admin/CategoryManage.vue'), meta: { title: '板块管理' } },
      { path: 'notices', name: 'NoticeManage', component: () => import('@/views/admin/NoticeManage.vue'), meta: { title: '公告管理' } },
      { path: 'sensitive-words', name: 'SensitiveManage', component: () => import('@/views/admin/SensitiveManage.vue'), meta: { title: '敏感词管理' } },
      { path: 'drone-models', name: 'DrModelManage', component: () => import('@/views/admin/DrModelManage.vue'), meta: { title: '机型管理' } },
    ]
  },
  { path: '/login', name: 'Login', component: () => import('@/views/Login.vue'), meta: { title: '登录' } },
  { path: '/register', name: 'Register', component: () => import('@/views/Register.vue'), meta: { title: '注册' } },
  { path: '/:pathMatch(.*)*', name: 'NotFound', component: () => import('@/views/404.vue'), meta: { title: '页面不存在' } },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior: () => ({ top: 0 })
})

// 路由守卫
router.beforeEach((to, from, next) => {
  document.title = (to.meta.title ? to.meta.title + ' - ' : '') + '无人机爱好者交流论坛'

  const token = getToken()
  const user = getUserInfo()

  if (to.meta.requireAuth && !token) {
    next({ path: '/login', query: { redirect: to.fullPath } })
    return
  }

  if (to.meta.requireMod && user && user.role < 2) {
    next('/')
    return
  }

  if (to.meta.requireAdmin && user && user.role < 3) {
    next('/')
    return
  }

  next()
})

export default router
