export interface ApiResp<T> {
  code: number
  msg?: string
  data: T
}

export class ApiError extends Error {
  status: number

  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

interface RequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE'
  body?: unknown
}

const TOKEN_KEY = 'vf_token'

export function getToken(): string {
  return localStorage.getItem(TOKEN_KEY) ?? ''
}

export function setToken(token: string): void {
  localStorage.setItem(TOKEN_KEY, token)
}

export function clearToken(): void {
  localStorage.removeItem(TOKEN_KEY)
}

async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' }
  const token = getToken()
  if (token) headers.Authorization = `Bearer ${token}`

  let res: Response
  try {
    res = await fetch(path, {
      method: options.method ?? 'GET',
      headers,
      body: options.body === undefined ? undefined : JSON.stringify(options.body),
    })
  } catch {
    throw new ApiError(0, '无法连接服务器，请检查网络')
  }

  const text = await res.text()

  let payload: ApiResp<T> | null = null
  if (text) {
    try {
      payload = JSON.parse(text) as ApiResp<T>
    } catch {
      payload = null
    }
  }

  if (!res.ok || payload === null || payload.code !== 0) {
    throw new ApiError(
      res.status,
      payload?.msg ?? (text || `请求失败 (HTTP ${res.status})`),
    )
  }

  return payload.data
}

export const http = {
  get: <T>(path: string) => request<T>(path),
  post: <T>(path: string, body?: unknown) => request<T>(path, { method: 'POST', body }),
}
