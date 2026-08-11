import request from '@/utils/request'

// 获取帖子评论
export function getComments(postId, params) {
  return request({ url: `/posts/${postId}/comments`, method: 'get', params })
}

// 创建评论
export function createComment(postId, data) {
  return request({ url: `/posts/${postId}/comments`, method: 'post', data })
}

// 删除评论
export function deleteComment(id) {
  return request({ url: `/comments/${id}`, method: 'delete' })
}

// 点赞评论
export function likeComment(id) {
  return request({ url: `/comments/${id}/like`, method: 'post' })
}

// 取消点赞评论
export function unlikeComment(id) {
  return request({ url: `/comments/${id}/like`, method: 'delete' })
}

