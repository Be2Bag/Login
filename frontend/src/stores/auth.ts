import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { authApi, type RegisterRequest, type LoginRequest, type UserResponse } from '@/services/api'
import axios from 'axios'

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string | null>(localStorage.getItem('token'))
  const user = ref<UserResponse | null>(
    JSON.parse(localStorage.getItem('user') ?? 'null')
  )
  const error = ref<string | null>(null)
  const fieldErrors = ref<Record<string, string>>({})
  const loading = ref(false)

  const isAuthenticated = computed(() => !!token.value)

  function clearErrors() {
    error.value = null
    fieldErrors.value = {}
  }

  async function register(data: RegisterRequest) {
    clearErrors()
    loading.value = true
    try {
      const res = await authApi.register(data)
      return res.data
    } catch (err) {
      if (axios.isAxiosError(err) && err.response) {
        const body = err.response.data
        if (body.errors) {
          fieldErrors.value = body.errors
          error.value = body.message
        } else {
          error.value = body.message ?? 'เกิดข้อผิดพลาด'
        }
      } else {
        error.value = 'ไม่สามารถเชื่อมต่อเซิร์ฟเวอร์ได้'
      }
      return null
    } finally {
      loading.value = false
    }
  }

  async function login(data: LoginRequest) {
    clearErrors()
    loading.value = true
    try {
      const res = await authApi.login(data)
      token.value = res.data.token
      localStorage.setItem('token', res.data.token)
      // ดึงข้อมูล user จาก /me API (verified by backend)
      try {
        const meRes = await authApi.me()
        user.value = { id: meRes.data.id, username: meRes.data.username, createdAt: '' }
        localStorage.setItem('user', JSON.stringify(user.value))
      } catch {
        // fallback: decode จาก JWT payload
        try {
          const payload = JSON.parse(atob(res.data.token.split('.')[1]))
          user.value = { id: payload.sub ?? '', username: payload.username ?? '', createdAt: '' }
          localStorage.setItem('user', JSON.stringify(user.value))
        } catch { /* ignore */ }
      }
      return true
    } catch (err) {
      if (axios.isAxiosError(err) && err.response) {
        const body = err.response.data
        if (body.errors) {
          fieldErrors.value = body.errors
          error.value = body.message
        } else {
          error.value = body.message ?? 'เกิดข้อผิดพลาด'
        }
      } else {
        error.value = 'ไม่สามารถเชื่อมต่อเซิร์ฟเวอร์ได้'
      }
      return false
    } finally {
      loading.value = false
    }
  }

  function logout() {
    token.value = null
    user.value = null
    localStorage.removeItem('token')
    localStorage.removeItem('user')
  }

  return { token, user, error, fieldErrors, loading, isAuthenticated, register, login, logout, clearErrors }
})
