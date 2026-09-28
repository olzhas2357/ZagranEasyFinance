import { api } from './client'

export interface DashboardSummary {
  total_income: number
  total_expenses: number
  profit: number
	total_clients: number
	completed_sales: number
	sales_amount: number
	client_revenue: number
  period: string
}

export interface SalesPerformance {
	manager_id: number
	manager_name: string
	client_count: number
	completed_sales: number
	sales_amount: number
	client_revenue: number
}

export interface CategoryBreakdown {
  category: string
  amount: number
  count: number
  percent: number
}

export interface CashFlowPoint {
  date: string
  income: number
  expense: number
  balance: number
}

export interface DateRangeParams {
  from?: string
  to?: string
}

export const dashboardApi = {
  summary: (params?: DateRangeParams) =>
    api.get<DashboardSummary>('/dashboard/summary', { params }),

  breakdown: (params?: DateRangeParams & { type?: string }) =>
    api.get<CategoryBreakdown[]>('/dashboard/breakdown', { params }),

  cashflow: (params?: DateRangeParams & { granularity?: string }) =>
    api.get<CashFlowPoint[]>('/dashboard/cashflow', { params }),

	salesPerformance: () => api.get<SalesPerformance[]>('/dashboard/sales-performance'),

}
