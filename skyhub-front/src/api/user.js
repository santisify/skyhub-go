import request from '@/utils/request'

// 获取个人资料
export function getProfile() {
  return request({ url: '/user/profile', method: 'get' })
}

// 修改个人资料
export function updateProfile(data) {
  return request({ url: '/user/profile', method: 'put', data })
}

// 上传头像
export function uploadAvatar(file) {
  const formData = new FormData()
  formData.append('file', file)
  return request({ url: '/user/avatar', method: 'post', data: formData, headers: { 'Content-Type': 'multipart/form-data' } })
}

// 修改密码
export function changePassword(data) {
  return request({ url: '/user/password', method: 'put', data })
}

// 我的发帖
export function getUserPosts(params) {
  return request({ url: '/user/posts', method: 'get', params })
}

// 我的收藏
export function getUserFavorites(params) {
  return request({ url: '/user/favorites', method: 'get', params })
}

// 我的点赞
export function getUserLikes(params) {
  return request({ url: '/user/likes', method: 'get', params })
}

// 获取用户公开资料
export function getPublicProfile(params) {
  return request({ url: '/user/public', method: 'get', params })
}

// 获取用户最近活动
export function getUserActivity(params) {
  return request({ url: '/user/activity', method: 'get', params })
}
