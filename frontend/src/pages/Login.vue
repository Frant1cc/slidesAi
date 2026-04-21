<script setup lang="ts">
import { ref } from 'vue'
import ParticlesBackground from '@/components/ParticlesBackground.vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { login, register } from '@/api/auth'
import type { LoginRequest, RegisterRequest } from '@/types/auth'
const router = useRouter()

const isLogin = ref(true)
const formRef = ref()
const loading = ref(false)

const form = ref({ username: '', email: '', password: '' })

const rules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  email: [{ required: true, message: '请输入邮箱', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
}

const toggleMode = () => {
  isLogin.value = !isLogin.value
  formRef.value?.clearValidate()
}

const handleSubmit = async () => {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return
  loading.value = true
  try {
    let res
    if (isLogin.value) {
      const data: LoginRequest = { username: form.value.username, password: form.value.password }
      res = await login(data)
    } else {
      const data: RegisterRequest = { username: form.value.username, email: form.value.email, password: form.value.password }
      res = await register(data)
    }
    localStorage.setItem('token', res.data.token)
    ElMessage.success(isLogin.value ? '登录成功' : '注册成功')
    router.replace('/create')
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '请求失败')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="auth-page">
    <ParticlesBackground />
    <div class="grid-overlay" />
    <div class="auth-content">
      <div class="brand">
        <span class="brand-dot" />
        <h1 class="brand-title">slidesai</h1>
      </div>
      <div class="auth-card">
        <div class="card-glow" />
        <div class="card-header">
          <span class="card-tag">// SYSTEM ACCESS</span>
          <h2 class="subtitle">{{ isLogin ? '登录' : '注册' }}</h2>
        </div>

        <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
          <el-form-item prop="username">
            <el-input v-model="form.username" placeholder="用户名" />
          </el-form-item>
          <el-form-item v-if="!isLogin" prop="email">
            <el-input v-model="form.email" placeholder="邮箱" />
          </el-form-item>
          <el-form-item prop="password">
            <el-input v-model="form.password" type="password" placeholder="密码" show-password />
          </el-form-item>
        </el-form>

        <el-button type="primary" :loading="loading" class="btn" @click="handleSubmit">
          {{ isLogin ? '登录' : '注册' }}
        </el-button>

        <p class="toggle">
          {{ isLogin ? '没有账号？' : '已有账号？' }}
          <el-link @click="toggleMode">{{ isLogin ? '注册' : '登录' }}</el-link>
        </p>
      </div>
    </div>
  </div>
</template>

<style lang="scss" scoped>
.auth-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: $color-background;
  position: relative;
  overflow: hidden;
}

.grid-overlay {
  position: fixed;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  background-image:
    linear-gradient(rgba(0, 212, 255, 0.03) 1px, transparent 1px),
    linear-gradient(90deg, rgba(0, 212, 255, 0.03) 1px, transparent 1px);
  background-size: 40px 40px;
}

.auth-content {
  position: relative;
  z-index: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 28px;
}

.brand {
  display: flex;
  align-items: center;
  gap: 10px;
}

.brand-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: $color-primary;
  box-shadow: 0 0 12px $color-primary, 0 0 24px $color-primary;
  animation: pulse 2s ease-in-out infinite;
}

.brand-title {
  font-family: 'Poppins', sans-serif;
  font-size: 48px;
  font-weight: 300;
  font-style: italic;
  color: $color-text;
  letter-spacing: 2px;
  margin: 0;
  line-height: 1;
  text-shadow: 0 0 30px rgba(0, 212, 255, 0.3);
}

.auth-card {
  width: 420px;
  padding: 40px 44px;
  background: rgba(13, 21, 38, 0.85);
  border: 1px solid $color-border;
  border-radius: 4px;
  backdrop-filter: blur(20px);
  position: relative;
  overflow: hidden;

  &::before {
    content: '';
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    height: 1px;
    background: linear-gradient(90deg, transparent, $color-primary, transparent);
  }

  :deep(.el-input__wrapper) {
    height: 44px;
    background: rgba(8, 13, 26, 0.8);
    border: 1px solid rgba(0, 212, 255, 0.15);
    box-shadow: none;
    border-radius: 4px;

    &:hover { border-color: rgba(0, 212, 255, 0.35); }
    &.is-focus { border-color: $color-primary; box-shadow: 0 0 0 1px rgba(0, 212, 255, 0.2); }
  }

  :deep(.el-input__inner) {
    color: $color-text;
    &::placeholder { color: $color-muted; }
  }

  :deep(.el-form-item__error) { color: #ff4d6d; }
}

.card-glow {
  position: absolute;
  top: -60px;
  right: -60px;
  width: 180px;
  height: 180px;
  background: radial-gradient(circle, rgba(0, 212, 255, 0.08) 0%, transparent 70%);
  pointer-events: none;
}

.card-header {
  margin-bottom: 28px;
}

.card-tag {
  font-size: 11px;
  font-family: monospace;
  color: $color-primary;
  letter-spacing: 1px;
  opacity: 0.7;
}

.subtitle {
  font-size: 22px;
  font-weight: 500;
  color: $color-text;
  margin: 6px 0 0;
}

.btn {
  width: 100%;
  margin-top: 8px;
  height: 44px;
  border-radius: 4px;
  background: linear-gradient(135deg, rgba(0, 212, 255, 0.15), rgba(77, 121, 255, 0.15));
  border: 1px solid $color-primary;
  color: $color-primary;
  font-size: 15px;
  letter-spacing: 1px;
  transition: all 0.2s;

  &:hover {
    background: linear-gradient(135deg, rgba(0, 212, 255, 0.25), rgba(77, 121, 255, 0.25));
    box-shadow: 0 0 20px rgba(0, 212, 255, 0.25);
  }
}

.toggle {
  font-size: 13px;
  color: $color-muted;
  text-align: center;
  margin: 16px 0 0;

  :deep(.el-link) {
    color: $color-primary;
    font-size: 13px;
  }
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.4; }
}
</style>
