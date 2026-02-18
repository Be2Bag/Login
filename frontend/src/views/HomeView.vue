<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { authApi } from '@/services/api'

const router = useRouter()
const auth = useAuthStore()
const username = ref(auth.user?.username ?? '')

onMounted(async () => {
  try {
    const res = await authApi.me()
    username.value = res.data.username
    // sync store
    if (auth.user) auth.user.username = res.data.username
  } catch {
    // token หมดอายุ
    auth.logout()
    router.push('/login')
  }
})

function logout() {
  auth.logout()
  router.push('/login')
}
</script>

<template>
  <div class="page">
    <div class="card wide">
      <div class="home-header">
        <h1 class="title">ยินดีต้อนรับ 👋</h1>
        <button @click="logout" class="btn-outline">ออกจากระบบ</button>
      </div>

      <div class="welcome-box">
        <p class="welcome-text">สวัสดี, <strong>{{ username }}</strong></p>
        <p class="welcome-sub">คุณเข้าสู่ระบบสำเร็จแล้ว</p>
      </div>
    </div>
  </div>
</template>
