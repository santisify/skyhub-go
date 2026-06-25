import request from '@/utils/request'

// 获取机型列表
export function getDroneModels(params) {
  return request({ url: '/drone-models', method: 'get', params })
}

// 获取机型详情
export function getDroneModel(id) {
  return request({ url: `/drone-models/${id}`, method: 'get' })
}

// 搜索机型
export function searchDroneModels(params) {
  return request({ url: '/drone-models/search', method: 'get', params })
}

// 热门机型
export function getHotDroneModels(params) {
  return request({ url: '/drone-models/hot', method: 'get', params })
}

// 品牌列表
export function getDroneBrands() {
  return request({ url: '/drone-models/brands', method: 'get' })
}

// 机型持有用户
export function getModelUsers(id, params) {
  return request({ url: `/drone-models/${id}/users`, method: 'get', params })
}

// 我的机型
export function getUserDrones() {
  return request({ url: '/user/drones', method: 'get' })
}

// 添加持有机型
export function addUserDrone(data) {
  return request({ url: '/user/drones', method: 'post', data })
}

// 更新持有机型
export function updateUserDrone(id, data) {
  return request({ url: `/user/drones/${id}`, method: 'put', data })
}

// 移除持有机型
export function removeUserDrone(id) {
  return request({ url: `/user/drones/${id}`, method: 'delete' })
}

// 管理员：创建机型
export function createDroneModel(data) {
  return request({ url: '/admin/drone-models', method: 'post', data })
}

// 管理员：更新机型
export function updateDroneModel(id, data) {
  return request({ url: `/admin/drone-models/${id}`, method: 'put', data })
}

// 管理员：删除机型
export function deleteDroneModel(id) {
  return request({ url: `/admin/drone-models/${id}`, method: 'delete' })
}
