<template>
  <footer class="footer">
    <div class="footer-inner">
      <div class="footer-left">
        <span class="footer-brand">SkyHub</span>
        <span class="footer-sep">·</span>
        <span>无人机爱好者交流论坛</span>
      </div>
      <div class="footer-right">
        <span>分享飞行乐趣，探索无限天空</span>
      </div>
    </div>
  </footer>
</template>

<style scoped lang="scss">
.footer {
  padding: 32px 0;
  margin-top: 48px;
}
.footer-inner {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 24px;
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.footer-left {
  color: $text-muted;
  font-size: 13px;
  display: flex;
  align-items: center;
  gap: 6px;
}
.footer-brand {
  color: $text-secondary;
  font-weight: 500;
}
.footer-sep { color: $text-disabled; }
.footer-right {
  color: $text-disabled;
  font-size: 13px;
}
</style>
