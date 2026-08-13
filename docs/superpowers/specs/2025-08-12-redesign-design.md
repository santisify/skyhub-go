# SkyHub Forum — 半深色混合风格设计方案

## 概述
将 SkyHub 无人机论坛重新设计为半深色混合风格：浅色内容区 + 深色导航/管理界面 + 霓虹科技点缀。

## 设计系统

### 配色
| 用途 | 色值 |
|------|------|
| 页面背景 | #f0f2f5 |
| 卡片背景 | #ffffff |
| 导航栏背景 | #0a0f1a |
| 管理侧栏背景 | #0d1321 |
| 主强调色(电光蓝) | #00d4ff |
| 次强调色(霓虹蓝) | #3b82f6 |
| 紫色标记 | #7c3aed |
| 橙色警告 | #ff6b35 |
| 绿色成功 | #10b981 |
| 红色危险 | #ef4444 |
| 主文本 | #0f172a |
| 次级文本 | #475569 |
| 弱化文本 | #94a3b8 |
| 禁用文本 | #cbd5e1 |
| 边框色 | #e2e8f0 |
| 悬浮背景 | #f8fafc |

### 圆角
- xs: 6px, sm: 8px, md: 12px, lg: 16px, round: 9999px

### 阴影
- sm: 0 1px 3px rgba(0,0,0,0.08)
- md: 0 4px 16px rgba(0,0,0,0.1)
- lg: 0 8px 30px rgba(0,0,0,0.12)
- neon: 0 0 20px rgba(0,212,255,0.15)

## 组件改造清单

### 1. variables.scss — 更新设计变量
### 2. global.scss — 更新 Element Plus 覆盖
### 3. Navbar.vue — 深色背景 + 霓虹下划线 + 移动端菜单
### 4. FrontLayout.vue — 页面背景 + 滚动进度条
### 5. AdminLayout.vue — 深色侧栏 + 霓虹活跃项
### 6. Footer.vue — 深色背景
### 7. PostCard.vue — 霓虹标签 + 渐变头像
### 8. CommentList.vue — 深色评论输入框
### 9. Home.vue — 深蓝渐变Banner + 几何装饰
### 10. Forum.vue — 深色标题栏 + 霓虹Tab
### 11. PostDetail.vue — 深色标签行 + 霓虹按钮
### 12. Login.vue — 深蓝渐变背景 + 玻璃态表单
### 13. Register.vue — 同Login
### 14. Search.vue — 深色搜索框 + 霓虹标签云
### 15. Notices.vue — 深色标题栏
### 16. DrModels.vue — 深色排名徽章
### 17. DrModelDetail.vue — 配色更新
### 18. CreatePost.vue — 配色更新
### 19. UserCenter.vue — 配色更新
### 20. MessageCenter.vue — 配色更新
### 21. 404.vue — 深色科技风
### 22. Admin 子视图 — 配色更新

## 后端状态
- 编译: 通过 ✓
- API: REST 规范已修复 ✓
- 新接口: 热门标签/评论点赞/用户动态 ✓

## 前端构建
- 构建: 通过 ✓ (有 rolldown 警告但不影响功能)

## 待修复问题
1. 所有页面统一应用新配色
2. Element Plus 组件主题色覆盖
3. 移动端响应式优化
4. 错误处理完善
