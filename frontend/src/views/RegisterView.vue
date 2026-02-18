<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const auth = useAuthStore()

const form = reactive({ username: '', password: '', confirmPassword: '' })
const successMsg = ref('')

async function handleRegister() {
  successMsg.value = ''
  const result = await auth.register({
    username: form.username,
    password: form.password,
    confirmPassword: form.confirmPassword,
  })
  if (result) {
    successMsg.value = `สมัครสมาชิกสำเร็จ! ยินดีต้อนรับ ${result.user.username}`
    setTimeout(() => router.push('/login'), 1500)
  }
}
</script>

<template>
  <div class="page">
    <div class="card">
      <h1 class="title">สมัครสมาชิก</h1>

      <div v-if="auth.error && !auth.fieldErrors.username && !auth.fieldErrors.password" class="alert">
        {{ auth.error }}
      </div>
      <div v-if="successMsg" class="alert success">{{ successMsg }}</div>

      <form @submit.prevent="handleRegister" class="form">
        <div class="field">
          <label>ชื่อผู้ใช้</label>
          <input
            v-model="form.username"
            type="text"
            placeholder="3-50 ตัวอักษร"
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
            placeholder="อย่างน้อย 6 ตัวอักษร"
            autocomplete="new-password"
            required
          />
          <span v-if="auth.fieldErrors.password" class="field-error">
            {{ auth.fieldErrors.password }}
          </span>
        </div>

        <div class="field">
          <label>ยืนยันรหัสผ่าน</label>
          <input
            v-model="form.confirmPassword"
            type="password"
            placeholder="กรอกรหัสผ่านอีกครั้ง"
            autocomplete="new-password"
            required
          />
          <span v-if="auth.fieldErrors.confirmPassword" class="field-error">
            {{ auth.fieldErrors.confirmPassword }}
          </span>
        </div>

        <button type="submit" :disabled="auth.loading" class="btn-primary">
          {{ auth.loading ? 'กำลังสมัคร...' : 'สมัครสมาชิก' }}
        </button>
      </form>

      <p class="footer-text">
        มีบัญชีอยู่แล้ว?
        <router-link to="/login">เข้าสู่ระบบ</router-link>
      </p>
    </div>
  </div>
</template>
