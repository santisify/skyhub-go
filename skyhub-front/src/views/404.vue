<template>
  <div class="not-found">
    <div class="not-found-content">
      <div class="not-found-code">404</div>
      <p class="not-found-text">页面不存在或已被移除</p>
      <button class="back-btn" @click="$router.push('/')">返回首页</button>
    </div>
  </div>
</template>

<script setup>
</script>

<style scoped lang="scss">
.not-found {
  min-height: 60vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px 20px;
}
.not-found-content {
  text-align: center;
}
.not-found-code {
  font-size: 120px;
  font-weight: 800;
  color: $primary-color;
  line-height: 1;
  margin-bottom: 16px;
  letter-spacing: -4px;
}
.not-found-text {
  font-size: 18px;
  color: $text-muted;
  margin-bottom: 32px;
}
.back-btn {
  padding: 10px 32px;
  background: $primary-color;
  color: #fff;
  border: none;
  border-radius: $radius-round;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: background $transition;
  &:hover { background: $primary-dark; }
}
</style>
