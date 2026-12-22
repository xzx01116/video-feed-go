import { http } from './client'

export interface Account {
  id: number
  username: string
  nickname: string
  avatar_url: string
  created_at: string
  updated_at: string
}

export interface RegisterPayload {
  username: string
  password: string
}

export function register(payload: RegisterPayload): Promise<Account> {
  return http.post<Account>('/api/v1/register', payload)
}

export interface LoginResult {
  token: string
  account: Account
}

export function login(username: string, password: string): Promise<LoginResult> {
  return http.post<LoginResult>('/api/v1/login', { username, password })
}

export function me(): Promise<Account> {
  return http.get<Account>('/api/v1/me')
}
