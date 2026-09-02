import { api } from './client'

export interface LoginData {
  identifier: string
  password: string
}

export const authApi = {
  login: (data: LoginData) =>
    api.post<{ access_token: string }>('/auth/login', data),

  me: () => api.get('/me'),
}
