<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { login, register } from '@/api/auth'
import type { LoginRequest, RegisterRequest } from '@/types/auth'
const router = useRouter()
let pjsInstance: any

const initParticles = () => {
  pjsInstance = (window as any).particlesJS('particles-js', {
    particles: {
      number: { value: 60, density: { enable: true, value_area: 800 } },
      color: { value: '#000000' },
      shape: { type: 'circle' },
      opacity: { value: 0.5, random: true },
      size: { value: 3, random: true },
      line_linked: {
        enable: true,
        distance: 120,
        color: '#000000',
        opacity: 0.2,
        width: 1,
      },
      move: {
        enable: true,
        speed: 1,
        direction: 'none',
        random: true,
        straight: false,
        out_mode: 'out',
      },
    },
    interactivity: {
      detect_on: 'canvas',
      events: {
        onhover: { enable: true, mode: 'grab' },
        onclick: { enable: true, mode: 'push' },
        resize: true,
      },
      modes: {
        grab: { distance: 100, line_linked: { opacity: 0.5 } },
        push: { particles_nb: 4 },
      },
    },
    retina_detect: true,
  })
}

onMounted(() => initParticles())
onUnmounted(() => pjsInstance?.destroy())

const isLogin = ref(true)
const formRef = ref()
const loading = ref(false)

const form = ref({
  username: '',
  email: '',
  password: '',
})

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
    localStorage.setItem('token', res.token)
    ElMessage.success(isLogin.value ? '登录成功' : '注册成功')
    router.replace('/home')
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || '请求失败')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="auth-page">
    <div id="particles-js" class="particles-canvas" />
    <div class="auth-card">
      <h1 class="title">{{ isLogin ? '登录' : '注册' }}</h1>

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
        <el-link type="primary" @click="toggleMode">{{ isLogin ? '注册' : '登录' }}</el-link>
      </p>
    </div>
  </div>
</template>

<style lang="scss" scoped>
.auth-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f5f5f5;
  position: relative;
}

.particles-canvas {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  z-index: 0;
  pointer-events: none;
}

.auth-card {
  position: relative;
  z-index: 1;
  width: 420px;
  padding: 48px;
  background: #fff;
  border-radius: 16px;
  box-shadow: 0 4px 24px rgba(0, 0, 0, 0.08);

  :deep(.el-input__wrapper),
  :deep(.el-button) {
    height: 44px;
  }
}

.title {
  font-size: 24px;
  font-weight: 600;
  color: #1a1a1a;
  text-align: center;
  margin: 0 0 28px;
}

.btn {
  width: 100%;
  margin-top: 8px;
}

.toggle {
  font-size: 14px;
  color: #999;
  text-align: center;
  margin: 16px 0 0;
}
</style>
