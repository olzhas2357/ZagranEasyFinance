import { api } from './client'

export type TaskStatus = 'todo' | 'in_progress' | 'review' | 'done'

export interface KpiTask {
  id: number
  employee_id: number
  employee_name: string
  title: string
  description: string
  deadline: string
  bonus_amount: number
  status: TaskStatus
  submitted_at: string | null
  accepted_at: string | null
  on_time: boolean | null
  bonus_awarded: number
  overdue: boolean
  created_at: string
}

export interface TaskInput {
  employee_id: number
  title: string
  description: string
  deadline: string
  bonus_amount: number
}

export interface KpiSummary {
  employee_id: number
  employee_name: string
  position: string
  open: number
  overdue: number
  done_on_time: number
  done_late: number
  task_bonus: number
  manual_bonus: number
  total_bonus: number
}

export interface KpiBonus {
  id: number
  employee_id: number
  employee_name: string
  month: string
  amount: number
  reason: string
  created_at: string
}

export interface MySalaryRow {
  month: string
  base_salary: number
  bonus: number
  deductions: number
  total_salary: number
  net_salary: number
  currency_code: string
  status: string
}

export interface MySalary {
  month: string
  kpi: KpiSummary
  bonuses: KpiBonus[]
  salaries: MySalaryRow[]
}

export function getErrorMessage(err: unknown, fallback: string): string {
  const data = (err as { response?: { data?: unknown } })?.response?.data
  return typeof data === 'string' && data.trim() ? data.trim() : fallback
}

export const kpiApi = {
  summary: async (month: string) => (await api.get<KpiSummary[]>('/kpi/summary', { params: { month } })).data,
  tasks: async (employeeId?: number) =>
    (await api.get<KpiTask[]>('/kpi/tasks', { params: employeeId ? { employee_id: employeeId } : {} })).data,
  createTask: async (data: TaskInput) => (await api.post<KpiTask>('/kpi/tasks', data)).data,
  deleteTask: async (id: number) => { await api.delete(`/kpi/tasks/${id}`) },
  acceptTask: async (id: number) => (await api.post<KpiTask>(`/kpi/tasks/${id}/accept`)).data,
  returnTask: async (id: number) => (await api.post<KpiTask>(`/kpi/tasks/${id}/return`)).data,
  bonuses: async (month: string) => (await api.get<KpiBonus[]>('/kpi/bonuses', { params: { month } })).data,
  createBonus: async (data: { employee_id: number; month: string; amount: number; reason: string }) =>
    (await api.post<KpiBonus>('/kpi/bonuses', data)).data,
  deleteBonus: async (id: number) => { await api.delete(`/kpi/bonuses/${id}`) },
}

export const myWorkApi = {
  tasks: async () => (await api.get<KpiTask[]>('/my/tasks')).data,
  setStatus: async (id: number, status: Exclude<TaskStatus, 'done'>) =>
    (await api.patch<KpiTask>(`/my/tasks/${id}/status`, { status })).data,
  salary: async (month: string) => (await api.get<MySalary>('/my/salary', { params: { month } })).data,
}
