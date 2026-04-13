<script setup lang="ts">
import { ref } from 'vue'

const token = localStorage.getItem('token')

const handleLogout = () => {
  localStorage.removeItem('token')
  window.location.href = '/login'
}
</script>

<template>
  <div class="home-page">
    <!-- Header -->
    <header class="header">
      <div class="header-left">
        <h1 class="logo">slidesAi</h1>
      </div>
      <div class="header-right">
        <el-button text @click="handleLogout">退出登录</el-button>
      </div>
    </header>

    <!-- Main Content -->
    <main class="main">
      <slot />
    </main>
  </div>
</template>

<style lang="scss" scoped>
.home-page {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.header {
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
  background: $color-background;
  border-bottom: 1px solid rgba($color-primary, 0.06);
}

.logo {
  font-size: 18px;
  font-weight: 600;
  color: $color-primary;
  margin: 0;
}

.main {
  flex: 1;
  padding: 24px;
}
</style>
