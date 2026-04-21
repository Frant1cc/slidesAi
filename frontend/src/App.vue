<script setup lang="ts">
import AppHeader from '@/components/AppHeader.vue'
import ParticlesBackground from '@/components/ParticlesBackground.vue'
</script>

<template>
  <div class="layout-page">
    <ParticlesBackground />
    <AppHeader />
    <main class="main">
      <div class="container">
        <KeepAlive include="create">
          <router-view />
        </KeepAlive>
      </div>
    </main>
  </div>
</template>

<style lang="scss" scoped>
.layout-page {
  height: 100vh;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: $color-background;
}

.main {
  flex: 1;
  padding: 20px 24px 24px;
  overflow: auto;
}

.container {
  height: 100%;
  background: $color-surface;
  border: 1px solid $color-border;
  border-radius: 4px;
  position: relative;

  &::before {
    content: '';
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    height: 1px;
    background: linear-gradient(90deg, transparent, $color-primary, transparent);
    opacity: 0.5;
  }
}
</style>
