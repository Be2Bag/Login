<script setup lang="ts">
import { reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const auth = useAuthStore()

const form = reactive({ username: '', password: '' })

async function handleLogin() {
  const ok = await auth.login({ username: form.username, password: form.password })
  if (ok) {
    router.push('/home')
  }
}
</script>

<template>
  <div class="page">
    <div class="card">
      <h1 class="title">เข้าสู่ระบบ</h1>

      <div v-if="auth.error" class="alert">{{ auth.error }}</div>

      <form @submit.prevent="handleLogin" class="form">
        <div class="field">
          <label>ชื่อผู้ใช้</label>
          <input
            v-model="form.username"
            type="text"
            placeholder="กรอกชื่อผู้ใช้"
            autocomplete="username"
            required
          />
          <span v-if="auth.fieldErrors.username" class="field-error">
            {{ auth.fieldErrors.username }}
          </span>
        </div>

        <div class="field">
          <label>รหัสผ่าน</label>
          <input
            v-model="form.password"
            type="password"
            placeholder="กรอกรหัสผ่าน"
            autocomplete="current-password"
            required
          />
          <span v-if="auth.fieldErrors.password" class="field-error">
            {{ auth.fieldErrors.password }}
          </span>
        </div>

        <button type="submit" :disabled="auth.loading" class="btn-primary">
          {{ auth.loading ? 'กำลังเข้าสู่ระบบ...' : 'เข้าสู่ระบบ' }}
        </button>
      </form>

      <p class="footer-text">
        ยังไม่มีบัญชี?
        <router-link to="/register">สมัครสมาชิก</router-link>
      </p>
    </div>
  </div>
</template>
