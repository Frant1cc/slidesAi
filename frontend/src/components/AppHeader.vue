<script setup lang="ts">
import { useRouter, useRoute } from 'vue-router'

const router = useRouter()
const route = useRoute()

const navigate = (path: string) => {
  if (route.path !== path) {
    router.push(path)
  }
}

const handleLogout = () => {
  localStorage.removeItem('token')
  window.location.href = '/login'
}
</script>

<template>
  <header class="header">
    <div class="header-left">
      <div class="logo">
        <span class="logo-dot" />
        <span class="logo-text">slidesAi</span>
      </div>
      <nav class="nav">
        <a
          v-for="item in [{ path: '/create', label: '创建' }, { path: '/repository', label: '仓库' }, { path: '/presentation', label: '演示' }]"
          :key="item.path"
          :class="['nav-item', { active: route.path === item.path }]"
          @click="navigate(item.path)"
        >{{ item.label }}</a>
      </nav>
    </div>
    <button class="logout-btn" @click="handleLogout">退出登录</button>
  </header>
</template>

<style lang="scss" scoped>
.header {
  height: 56px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
  background: rgba(8, 13, 26, 0.95);
  border-bottom: 1px solid $color-border;
  backdrop-filter: blur(10px);
  position: relative;
  z-index: 10;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 32px;
}

.logo {
  display: flex;
  align-items: center;
  gap: 8px;
}

.logo-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: $color-primary;
  box-shadow: 0 0 8px $color-primary;
}

.logo-text {
  font-size: 16px;
  font-weight: 600;
  color: $color-text;
  letter-spacing: 1px;
}

.nav {
  display: flex;
  gap: 4px;
}

.nav-item {
  padding: 6px 14px;
  font-size: 14px;
  color: $color-muted;
  cursor: pointer;
  border-radius: 4px;
  transition: all 0.2s;
  border: 1px solid transparent;

  &:hover { color: $color-text; background: rgba(0, 212, 255, 0.05); }

  &.active {
    color: $color-primary;
    border-color: $color-border;
    background: rgba(0, 212, 255, 0.06);
  }
}

.logout-btn {
  font-size: 13px;
  color: $color-muted;
  background: none;
  border: none;
  cursor: pointer;
  padding: 6px 12px;
  border-radius: 4px;
  transition: color 0.2s;

  &:hover { color: $color-text; }
}
</style>
