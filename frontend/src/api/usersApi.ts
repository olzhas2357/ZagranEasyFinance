import { api } from './client'
import type { CurrentUser } from './auth'

export interface CreateUserData {
  first_name: string
  last_name: string
  email: string
  password: string
  role: string
}

export const usersApi = {
  list: async () => (await api.get<CurrentUser[]>('/users')).data,
  create: async (data: CreateUserData) => (await api.post<CurrentUser>('/users', data)).data,
  update: async (id: number, data: Partial<CreateUserData> & { is_active?: boolean }) =>
    api.patch(`/users/${id}`, data),
	updateCompany: async (name: string, country_code: 'KZ' | 'KG') =>
		api.patch('/company', { name, country_code }),
}
