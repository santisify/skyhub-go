import request from '@/utils/request'

// 用户管理
export function getUsers(params) {
  return request({ url: '/admin/users', method: 'get', params })
}
export function updateUserRole(id, data) {
  return request({ url: `/admin/users/${id}/role`, method: 'put', data })
}
export function banUser(id, data) {
  return request({ url: `/admin/users/${id}/ban`, method: 'put', data })
}

// 板块管理
export function createCategory(data) {
  return request({ url: '/admin/categories', method: 'post', data })
}
export function updateCategory(id, data) {
  return request({ url: `/admin/categories/${id}`, method: 'put', data })
}
export function deleteCategory(id) {
  return request({ url: `/admin/categories/${id}`, method: 'delete' })
}

// 公告管理
export function createNotice(data) {
  return request({ url: '/admin/notices', method: 'post', data })
}
export function updateNotice(id, data) {
  return request({ url: `/admin/notices/${id}`, method: 'put', data })
}
export function deleteNotice(id) {
  return request({ url: `/admin/notices/${id}`, method: 'delete' })
}

// 敏感词管理
export function getSensitiveWords(params) {
  return request({ url: '/admin/sensitive-words', method: 'get', params })
}
export function createSensitiveWord(data) {
  return request({ url: '/admin/sensitive-words', method: 'post', data })
}
export function deleteSensitiveWord(id) {
  return request({ url: `/admin/sensitive-words/${id}`, method: 'delete' })
}

// 版主操作
export function modTopPost(id, data) {
  return request({ url: `/mod/posts/${id}/top`, method: 'put', data })
}
export function modEssencePost(id, data) {
  return request({ url: `/mod/posts/${id}/essence`, method: 'put', data })
}
export function modDeletePost(id) {
  return request({ url: `/mod/posts/${id}`, method: 'delete' })
}
export function modDeleteComment(id) {
  return request({ url: `/mod/comments/${id}`, method: 'delete' })
}
export function modBanUser(id, data) {
  return request({ url: `/mod/users/${id}/ban`, method: 'put', data })
}

// 全站统计
export function getStats() {
  return request({ url: '/admin/stats', method: 'get' })
}
