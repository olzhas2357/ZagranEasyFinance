export const SalaryStatus = {
  DRAFT: 'draft',
  APPROVED: 'approved',
  PAID: 'paid',
} as const

export type SalaryStatus = typeof SalaryStatus[keyof typeof SalaryStatus]

export interface Salary {
  id: number;
  employeeId: number;
  month: string | Date;
  baseSalary: number;
  clientPayments: number;
  bonus: number;
  deductions: number;
  totalSalary: number;
  pensionRate: number;
  pensionContribution: number;
  incomeTaxRate: number;
  incomeTax: number;
  medicalRate: number;
  medicalContribution: number;
  statutoryDeductions: number;
  socialRate: number;
  socialContribution: number;
  netSalary: number;
  employerCost: number;
  calculationCountry: 'KZ' | 'KG';
  currencyCode: 'KZT' | 'KGS';
  deductionPolicy: string;
  plannedHours: number;
  workedHours: number;
  missingHours: number;
  overtimeHours: number;
  status: SalaryStatus;
  createdAt: string | Date;
  updatedAt: string | Date;
}

export interface CreateSalaryRequest {
  employeeId: number;
  month: string | Date;
  baseSalary?: number;
  clientPayments?: number;
  deductions?: number;
  status?: SalaryStatus;
}

export interface UpdateSalaryRequest {
  baseSalary?: number;
  clientPayments?: number;
  deductions?: number;
  status?: SalaryStatus;
}

export interface SalaryResponse {
  id: number;
  employeeId: number;
  month: string | Date;
  baseSalary: number;
  clientPayments: number;
  bonus: number;
  deductions: number;
  totalSalary: number;
  pensionRate: number;
  pensionContribution: number;
  incomeTaxRate: number;
  incomeTax: number;
  medicalRate: number;
  medicalContribution: number;
  statutoryDeductions: number;
  socialRate: number;
  socialContribution: number;
  netSalary: number;
  employerCost: number;
  plannedHours: number;
  workedHours: number;
  missingHours: number;
  overtimeHours: number;
  status: SalaryStatus;
  createdAt: string | Date;
  updatedAt: string | Date;
}

export interface SalaryFilter {
  month?: string;
  status?: SalaryStatus | 'all';
  employeeId?: number;
  limit?: number;
  offset?: number;
}

export interface CalculationEntry {
  employeeId: number;
  clientPayments?: number;
  deductions?: number;
}

export interface MonthlySalaryReport {
  month: string | Date;
  count: number;
  totalBaseSalary: number;
  totalBonus: number;
  totalDeductions: number;
  totalSalary: number;
  salaries: SalaryResponse[];
}
