import request from '@/utils/request'

// 获取帖子列表
export function getPosts(params) {
  return request({ url: '/posts', method: 'get', params })
}

// 获取帖子详情
export function getPost(id) {
  return request({ url: `/posts/${id}`, method: 'get' })
}

// 创建帖子
export function createPost(data) {
  return request({ url: '/posts', method: 'post', data })
}

// 更新帖子
export function updatePost(id, data) {
  return request({ url: `/posts/${id}`, method: 'put', data })
}

// 删除帖子
export function deletePost(id) {
  return request({ url: `/posts/${id}`, method: 'delete' })
}

// 点赞帖子
export function likePost(id) {
  return request({ url: `/posts/${id}/like`, method: 'post' })
}

// 取消点赞
export function unlikePost(id) {
  return request({ url: `/posts/${id}/like`, method: 'delete' })
}

// 收藏帖子
export function favoritePost(id) {
  return request({ url: `/posts/${id}/favorite`, method: 'post' })
}

// 取消收藏
export function unfavoritePost(id) {
  return request({ url: `/posts/${id}/favorite`, method: 'delete' })
}

// 热门帖子
export function getHotPosts(params) {
  return request({ url: '/posts/hot', method: 'get', params })
}

// 精华帖子
export function getEssencePosts(params) {
  return request({ url: '/posts/essence', method: 'get', params })
}

// 搜索帖子
export function searchPosts(params) {
  return request({ url: '/search', method: 'get', params })
}

// 热门标签
export function getTrendingTags(params) {
  return request({ url: '/tags/trending', method: 'get', params })
}
