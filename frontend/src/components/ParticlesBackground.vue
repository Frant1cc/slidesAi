<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'

let pjsInstance: any

onMounted(() => {
  pjsInstance = (window as any).particlesJS('particles-bg', {
    particles: {
      number: { value: 80, density: { enable: true, value_area: 800 } },
      color: { value: '#00d4ff' },
      shape: { type: 'circle' },
      opacity: { value: 0.4, random: true },
      size: { value: 2, random: true },
      line_linked: { enable: true, distance: 130, color: '#00d4ff', opacity: 0.12, width: 1 },
      move: { enable: true, speed: 0.8, direction: 'none', random: true, straight: false, out_mode: 'out' },
    },
    interactivity: {
      detect_on: 'canvas',
      events: {
        onhover: { enable: true, mode: 'grab' },
        onclick: { enable: true, mode: 'push' },
        resize: true,
      },
      modes: {
        grab: { distance: 120, line_linked: { opacity: 0.35 } },
        push: { particles_nb: 3 },
      },
    },
    retina_detect: true,
  })
})

onUnmounted(() => pjsInstance?.destroy())
</script>

<template>
  <div id="particles-bg" class="particles-bg" />
</template>

<style lang="scss" scoped>
.particles-bg {
  position: fixed;
  inset: 0;
  z-index: 0;
  pointer-events: none;
}
</style>
