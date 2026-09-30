import { api } from './client'

export interface Installment {
  id: number
  client_id: number
  client_name?: string
  amount: number
  paid_amount: number
  due_date: string
  status: 'planned' | 'partial' | 'paid' | 'overdue' | 'cancelled'
  notes: string
}

export interface ClientPayment {
  id: number
  installment_id: number
  amount: number
  paid_at: string
  receipt_file_name: string
}

export const paymentsApi = {
  list: (clientId: number) => api.get<Installment[]>(`/payments/client/${clientId}`).then(r => r.data),
  history: (clientId: number) => api.get<ClientPayment[]>(`/payments/client/${clientId}/history`).then(r => r.data),
  upcoming: (days = 3) => api.get<Installment[]>('/payments/upcoming', { params: { days } }).then(r => r.data),
  create: (clientId: number, data: { amount: number; due_date: string; notes: string }) =>
    api.post<Installment>(`/payments/client/${clientId}`, data).then(r => r.data),
  delete: (id: number) => api.delete(`/payments/${id}`),
  pay: (id: number, amount: number, paidAt: string, file: File) => {
    const data = new FormData()
    data.append('amount', String(amount))
    data.append('paid_at', paidAt)
    data.append('file', file)
    return api.post(`/payments/${id}/pay`, data, { headers: { 'Content-Type': 'multipart/form-data' } })
  },
  downloadReceipt: async (paymentId: number, fileName: string) => {
    const response = await api.get<Blob>(`/payments/receipts/${paymentId}`, { responseType: 'blob' })
    const url = URL.createObjectURL(response.data)
    const link = document.createElement('a')
    link.href = url
    link.download = fileName
    document.body.appendChild(link)
    link.click()
    link.remove()
    URL.revokeObjectURL(url)
  },
}
