<template>
  <footer class="footer">
    <div class="footer-inner">
      <div class="footer-brand">
        <span class="footer-logo">SkyHub</span>
        <span class="footer-desc">无人机爱好者交流论坛</span>
      </div>
      <div class="footer-links">
        <router-link to="/">首页</router-link>
        <router-link to="/dr-models">机型库</router-link>
        <router-link to="/search">发现</router-link>
        <router-link to="/notices">公告</router-link>
      </div>
      <div class="footer-copy">
        &copy; {{ new Date().getFullYear() }} SkyHub. All rights reserved.
      </div>
    </div>
  </footer>
</template>

<style scoped lang="scss">
.footer {
  background: $color-surface-alt;
  border-top: 1px solid rgba(45,106,79,0.1);
  margin-top: auto;
}
.footer-inner {
  max-width: $max-width;
  margin: 0 auto;
  padding: 24px 20px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}
.footer-brand {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.footer-logo {
  font-size: 16px;
  font-weight: 800;
  color: $color-primary;
  letter-spacing: -0.3px;
  text-shadow: 0 0 12px rgba(45,106,79,0.3);
}
.footer-desc {
  font-size: 12px;
  color: $color-text-muted;
}
.footer-links {
  display: flex;
  gap: 16px;
}
.footer-links a {
  font-size: 13px;
  color: $color-text-muted;
  text-decoration: none;
  transition: color $t-base;
  &:hover { color: $color-primary; }
}
.footer-copy {
  font-size: 12px;
  color: $color-text-muted;
  width: 100%;
  text-align: center;
  padding-top: 12px;
  border-top: 1px solid rgba(255,255,255,0.05);
}

@media (max-width: 640px) {
  .footer-inner { flex-direction: column; text-align: center; }
  .footer-links { justify-content: center; }
}
</style>
