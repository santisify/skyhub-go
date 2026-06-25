import request from '@/utils/request'

// 获取公告列表
export function getNotices(params) {
  return request({ url: '/notices', method: 'get', params })
}

// 获取公告详情
export function getNotice(id) {
  return request({ url: `/notices/${id}`, method: 'get' })
}
