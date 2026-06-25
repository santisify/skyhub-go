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
