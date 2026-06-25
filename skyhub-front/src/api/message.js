import request from '@/utils/request'

// 获取消息列表
export function getMessages(params) {
  return request({ url: '/messages', method: 'get', params })
}

// 发送私信
export function sendMessage(data) {
  return request({ url: '/messages', method: 'post', data })
}

// 获取私信对话
export function getConversation(params) {
  return request({ url: '/messages/conversation', method: 'get', params })
}

// 标记已读
export function readMessage(id) {
  return request({ url: `/messages/${id}/read`, method: 'put' })
}

// 全部已读
export function readAllMessages(params) {
  return request({ url: '/messages/read-all', method: 'put', params })
}

// 未读消息数
export function getUnreadCount() {
  return request({ url: '/messages/unread', method: 'get' })
}
