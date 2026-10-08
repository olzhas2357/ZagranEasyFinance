import { api } from './client'

export interface Transaction {
  id: number
  user_id: number
  amount: number
  currency_code: 'KZT' | 'KGS' | 'USD'
  base_currency_code: 'KZT' | 'KGS'
  exchange_rate: number
  exchange_rate_date: string
  exchange_rate_id?: number
  amount_base: number
  rate_source: string
  type: 'income' | 'expense'
  category: string
  description: string
	client_id?: number
	client_name?: string
  date: string
  source: 'manual'
  created_at: string
}

export interface TransactionFilter {
  type?: string
  category?: string
  date_from?: string
  date_to?: string
  page?: number
  page_size?: number
}

export interface CreateTransactionData {
  amount: number
  currency_code: 'KZT' | 'KGS' | 'USD'
  exchange_rate?: number
  type: 'income' | 'expense'
  category?: string
  description: string
  date: string
	client_id?: number
}

export const transactionsApi = {
  list: (params?: TransactionFilter) =>
    api.get<{ data: Transaction[]; total: number }>('/transactions', { params }),

  create: (data: CreateTransactionData) =>
    api.post<Transaction>('/transactions', data),

  update: (id: number, data: Partial<CreateTransactionData>) =>
    api.patch<Transaction>(`/transactions/${id}`, data),

  delete: (id: number) =>
    api.delete(`/transactions/${id}`),

}
