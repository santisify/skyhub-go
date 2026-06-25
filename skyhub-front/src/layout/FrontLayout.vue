<template>
  <div class="front-layout">
    <Navbar />
    <main class="main-content">
      <router-view />
    </main>
    <FooterBar />
  </div>
</template>

<script setup>
import Navbar from '@/components/Navbar.vue'
import FooterBar from '@/components/Footer.vue'
</script>

<style scoped lang="scss">
.front-layout {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}
.main-content {
  flex: 1;
  max-width: 1200px;
  margin: 0 auto;
  width: 100%;
  padding: 84px 24px 0;
}
</style>
