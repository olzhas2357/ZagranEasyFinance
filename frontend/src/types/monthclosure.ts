// src/types/monthClosure.ts

export const MonthClosureStatus = {
  DRAFT: 'draft',
  PENDING: 'pending',
  CLOSED: 'closed',
} as const

export type MonthClosureStatus = typeof MonthClosureStatus[keyof typeof MonthClosureStatus]

export interface MonthClosure {
  id: number;
  month: string;
  year: number;
  status: MonthClosureStatus;
  total_income: number;
  total_expense: number;
  net_result: number;
  closed_by?: number;
  closed_at?: string;
  notes?: string;
  created_at: string;
  updated_at: string;
}

export interface CreateMonthClosureRequest {
  month: string;
  year: number;
  notes?: string;
}

export interface CloseMonthRequest {
  notes?: string;
}

export interface UpdateMonthClosureRequest {
  notes?: string;
  status?: MonthClosureStatus;
}

export interface MonthClosureResponse {
  id: number;
  month: string;
  year: number;
  status: MonthClosureStatus;
  total_income: number;
  total_expense: number;
  net_result: number;
  closed_by?: number;
  closed_at?: string;
  notes?: string;
  created_at: string;
  updated_at: string;
}

export interface MonthClosureFilter {
  year?: number;
  status?: MonthClosureStatus;
  limit?: number;
  offset?: number;
}