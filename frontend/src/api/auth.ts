import { api } from './client'

export interface LoginData {
  identifier: string
  password: string
}

export interface CurrentUser {
  id: number
  first_name: string
  last_name: string
  email?: string
  company_id: number
  company_name: string
  country_code: 'KZ' | 'KG'
  base_currency_code: 'KZT' | 'KGS'
  role: string
  is_active: boolean
}

export interface MeResponse {
  user: CurrentUser
  permissions: Record<string, 'read' | 'write'>
}

export const authApi = {
  login: (data: LoginData) =>
    api.post<{ access_token: string }>('/auth/login', data),

  me: () => api.get<MeResponse>('/me'),
}
