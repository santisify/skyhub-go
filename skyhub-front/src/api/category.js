import request from '@/utils/request'

// 获取板块列表
export function getCategories() {
  return request({ url: '/categories', method: 'get' })
}

// 获取板块详情
export function getCategory(id) {
  return request({ url: `/categories/${id}`, method: 'get' })
}
