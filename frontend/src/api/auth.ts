import request from './request'
import type { LoginRequest, RegisterRequest, AuthResponse } from '@/types/auth'

export const login = (data: LoginRequest) => {
  return request.post<any, AuthResponse>('/auth/login', data)
}

export const register = (data: RegisterRequest) => {
  return request.post<any, AuthResponse>('/auth/register', data)
}
