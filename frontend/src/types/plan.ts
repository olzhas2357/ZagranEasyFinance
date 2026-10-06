// src/types/plan.ts

export const PlanType = {
  INCOME: 'income',
  EXPENSE: 'expense',
} as const

export type PlanType = typeof PlanType[keyof typeof PlanType]

export interface Plan {
  id: number;
  month: string | Date;
  type: PlanType;
  category: string;
  planned_amount: number;
  actual_amount: number;
  comments?: string;
  created_at: string | Date;
  updated_at: string | Date;
}

export interface CreatePlanRequest {
  month: string | Date;
  type: PlanType;
  category: string;
  planned_amount: number;
  comments?: string;
}

export interface UpdatePlanRequest {
  month?: string | Date;
  type?: PlanType;
  category?: string;
  planned_amount?: number;
  actual_amount?: number;
  comments?: string;
}

export interface PlanResponse {
  id: number;
  month: string | Date;
  type: PlanType;
  category: string;
  planned_amount: number;
  actual_amount: number;
  comments?: string;
  created_at: string | Date;
  updated_at: string | Date;
}

export interface CategorySummary {
  category: string;
  type: PlanType;
  planned_amount: number;
  actual_amount: number;
  variance: number;
}

export interface PlanSummary {
  month: string | Date;
  income_total: number;
  income_actual: number;
  expense_total: number;
  expense_actual: number;
  balance_planned: number;
  balance_actual: number;
  unreconciled_count: number;
  unreconciled_amount: number;
  is_closed: boolean;
  categories: CategorySummary[];
}

export interface PlanFilter {
  month?: string | Date;
  type?: PlanType | 'all';
  category?: string;
  limit?: number;
  offset?: number;
}
