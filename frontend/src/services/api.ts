import axios from 'axios'

const api = axios.create({
  baseURL: 'http://localhost:3000/api/v1',
  headers: { 'Content-Type': 'application/json' },
})

// แนบ JWT token ทุก request (ถ้ามี)
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// --------- Types ---------
export interface RegisterRequest {
  username: string
  password: string
  confirmPassword: string
}

export interface LoginRequest {
  username: string
  password: string
}

export interface UserResponse {
  id: string
  username: string
  createdAt: string
}

export interface RegisterResponse {
  message: string
  user: UserResponse
}

export interface AuthResponse {
  token: string
}

export interface ErrorResponse {
  message: string
}

export interface ValidationErrorResponse {
  message: string
  errors: Record<string, string>
}

export interface MeResponse {
  id: string
  username: string
}

// --------- API calls ---------
export const authApi = {
  register(data: RegisterRequest) {
    return api.post<RegisterResponse>('/auth/register', data)
  },
  login(data: LoginRequest) {
    return api.post<AuthResponse>('/auth/login', data)
  },
  me() {
    return api.get<MeResponse>('/auth/me')
  },
}

export default api
