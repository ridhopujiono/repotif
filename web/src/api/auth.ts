import { apiFetch } from './client'
import type { AuthResult, User } from '../types/api'

export interface LoginInput {
  identifier: string
  password: string
}

export interface ChangePasswordInput {
  current_password: string
  new_password: string
}

export function loginApi(input: LoginInput): Promise<AuthResult> {
  return apiFetch<AuthResult>('/auth/login', {
    method: 'POST',
    body: JSON.stringify(input),
    skipAuth: true,
    skipRefresh: true,
  })
}

export function logoutApi(refreshToken: string): Promise<{ message: string }> {
  return apiFetch<{ message: string }>('/auth/logout', {
    method: 'POST',
    body: JSON.stringify({ refresh_token: refreshToken }),
    skipRefresh: true,
  })
}

export function getMeApi(): Promise<User> {
  return apiFetch<User>('/auth/me', {
    method: 'GET',
  })
}

export function changePasswordApi(input: ChangePasswordInput): Promise<{ message: string }> {
  return apiFetch<{ message: string }>('/auth/me/password', {
    method: 'PUT',
    body: JSON.stringify(input),
  })
}
