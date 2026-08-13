<template>
  <div class="not-found">
    <div class="not-found-bg">
      <div class="grid-lines"></div>
      <div class="glow-circle"></div>
    </div>
    <div class="not-found-content">
      <div class="not-found-code">404</div>
      <p class="not-found-text">页面不存在或已被移除</p>
      <p class="not-found-sub">返回首页继续探索天空</p>
      <button class="back-btn" @click="$router.push('/')">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><line x1="19" y1="12" x2="5" y2="12"/><polyline points="12 19 5 12 12 5"/></svg>
        返回首页
      </button>
    </div>
  </div>
</template>

<style scoped lang="scss">
.not-found {
  min-height: 60vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px 20px;
  position: relative;
  overflow: hidden;
  background: $bg-dark;
  border-radius: $radius-lg;
}
.not-found-bg {
  position: absolute;
  inset: 0;
  overflow: hidden;
}
.grid-lines {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(0, 212, 255, 0.03) 1px, transparent 1px),
    linear-gradient(90deg, rgba(0, 212, 255, 0.03) 1px, transparent 1px);
  background-size: 40px 40px;
}
.glow-circle {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  width: 400px;
  height: 400px;
  background: radial-gradient(circle, rgba(0, 212, 255, 0.08) 0%, transparent 70%);
  border-radius: 50%;
}
.not-found-content {
  text-align: center;
  position: relative;
  z-index: 1;
}
.not-found-code {
  font-size: 120px;
  font-weight: 800;
  color: $primary-color;
  line-height: 1;
  margin-bottom: 16px;
  letter-spacing: -4px;
  text-shadow: 0 0 40px rgba(0, 212, 255, 0.5), 0 0 80px rgba(0, 212, 255, 0.2);
}
.not-found-text {
  font-size: 18px;
  color: $text-on-dark;
  margin-bottom: 8px;
  font-weight: 500;
}
.not-found-sub {
  font-size: 14px;
  color: $text-on-dark-muted;
  margin-bottom: 32px;
}
.back-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 10px 32px;
  background: linear-gradient(135deg, $primary-color, $primary-dark);
  color: $bg-dark;
  border: none;
  border-radius: $radius-round;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
  transition: all $transition;
  box-shadow: 0 0 20px rgba(0, 212, 255, 0.3);
  &:hover {
    transform: translateY(-2px);
    box-shadow: 0 0 30px rgba(0, 212, 255, 0.5);
  }
}
</style>
