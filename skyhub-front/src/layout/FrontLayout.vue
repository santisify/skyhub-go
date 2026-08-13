<template>
  <div class="front-layout">
    <Navbar />
    <div class="scroll-progress" :style="{ width: progressWidth }"></div>
    <main class="main-content">
      <router-view v-slot="{ Component }">
        <transition name="fade" mode="out-in">
          <component :is="Component" />
        </transition>
      </router-view>
    </main>
    <FooterBar />
    <button class="scroll-top" v-if="showScrollTop" @click="scrollToTop" aria-label="回到顶部">
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><polyline points="18 15 12 9 6 15"/></svg>
    </button>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import Navbar from '@/components/Navbar.vue'
import FooterBar from '@/components/Footer.vue'

const showScrollTop = ref(false)
const progressWidth = ref('0%')

function onScroll() {
  showScrollTop.value = window.scrollY > 400
  const scrollTop = window.scrollY
  const docHeight = document.documentElement.scrollHeight - window.innerHeight
  if (docHeight > 0) {
    progressWidth.value = `${(scrollTop / docHeight) * 100}%`
  }
}
function scrollToTop() {
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

onMounted(() => {
  window.addEventListener('scroll', onScroll, { passive: true })
})
onUnmounted(() => window.removeEventListener('scroll', onScroll))
</script>

<style scoped lang="scss">
.front-layout {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background: $bg-page;
}
.scroll-progress {
  position: fixed;
  top: $nav-height;
  left: 0;
  height: 2px;
  background: linear-gradient(90deg, $primary-color, $neon-purple);
  z-index: 999;
  transition: width 0.1s linear;
  box-shadow: 0 0 10px $primary-color;
}
.main-content {
  flex: 1;
  max-width: $content-max-width;
  margin: 0 auto;
  width: 100%;
  padding: calc($nav-height + 16px) 20px 0;
}

.fade-enter-active, .fade-leave-active { transition: opacity 0.15s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }

.scroll-top {
  position: fixed;
  bottom: 28px;
  right: 28px;
  width: 40px;
  height: 40px;
  background: linear-gradient(135deg, $primary-color, $primary-dark);
  color: $bg-dark;
  border: none;
  border-radius: $radius-round;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  box-shadow: 0 0 20px rgba(0, 212, 255, 0.3);
  transition: all $transition;
  z-index: 900;
  &:hover { transform: translateY(-2px); box-shadow: 0 0 30px rgba(0, 212, 255, 0.5); }
  &:active { transform: translateY(0); }
}
</style>
