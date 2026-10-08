// src/api/salariesApi.ts

import axios, { type AxiosInstance } from 'axios';
import type {
  Salary,
  CreateSalaryRequest,
  UpdateSalaryRequest,
  SalaryStatus,
  CalculationEntry,
  MonthlySalaryReport,
} from '../types/salary';

const configuredApiUrl = import.meta.env.VITE_API_URL?.replace(/\/$/, '');
const API_BASE_URL = !configuredApiUrl
  ? '/api'
  : configuredApiUrl.endsWith('/api')
    ? configuredApiUrl
    : `${configuredApiUrl}/api`;

export function getSalaryError(error: unknown, fallback: string): string {
  if (!axios.isAxiosError(error)) return error instanceof Error ? error.message : fallback;
  if (!error.response) return 'Нет соединения с сервером. Проверьте доступность backend.';

  const details = typeof error.response.data === 'string' ? error.response.data.trim() : '';
  const timesheetMatch = details.match(/approve timesheet for (.+?) before salary calculation/i);
  if (timesheetMatch) {
    return `Сначала утвердите табель сотрудника «${timesheetMatch[1]}» за выбранный месяц.`;
  }
  if (/approve employee timesheet before salary calculation|timesheet is not approved/i.test(details)) {
    return 'Сначала заполните и утвердите табель сотрудника за выбранный месяц.';
  }
  if (/only draft salary can be changed/i.test(details)) {
    return 'Изменять удержания можно только у зарплаты в статусе «Черновик».';
  }
  if (/only draft salary can be deleted/i.test(details)) {
    return 'Удалять можно только зарплату в статусе «Черновик».';
  }
  if (/salary must be approved before payment/i.test(details)) {
    return 'Перед оплатой зарплату необходимо одобрить.';
  }
  return details || `${fallback} (ошибка ${error.response.status}).`;
}

type ServerSalary = {
  id: number;
  employee_id: number;
  month: string;
  base_salary: number;
  client_payments: number;
  bonus: number;
  deductions: number;
  total_salary: number;
  pension_rate: number;
  pension_contribution: number;
  income_tax_rate: number;
  income_tax: number;
  medical_rate: number;
  medical_contribution: number;
  statutory_deductions: number;
  social_rate: number;
  social_contribution: number;
  net_salary: number;
  employer_cost: number;
  calculation_country_code: 'KZ' | 'KG';
  currency_code: 'KZT' | 'KGS';
  deduction_policy_version: string;
  planned_hours: number;
  worked_hours: number;
  missing_hours: number;
  overtime_hours: number;
  status: SalaryStatus;
  created_at: string;
  updated_at: string;
};

type ServerMonthlySalaryReport = {
  month: string;
  count: number;
  total_base_salary: number;
  total_bonus: number;
  total_deductions: number;
  total_salary: number;
  salaries: ServerSalary[];
};

function toSalary(s: ServerSalary): Salary {
  return {
    id: s.id,
    employeeId: s.employee_id,
    month: s.month,
    baseSalary: s.base_salary,
    clientPayments: s.client_payments,
    bonus: s.bonus,
    deductions: s.deductions,
    totalSalary: s.total_salary,
    pensionRate: s.pension_rate,
    pensionContribution: s.pension_contribution,
    incomeTaxRate: s.income_tax_rate,
    incomeTax: s.income_tax,
    medicalRate: s.medical_rate,
    medicalContribution: s.medical_contribution,
    statutoryDeductions: s.statutory_deductions,
    socialRate: s.social_rate,
    socialContribution: s.social_contribution,
    netSalary: s.net_salary,
    employerCost: s.employer_cost,
    calculationCountry: s.calculation_country_code,
    currencyCode: s.currency_code,
    deductionPolicy: s.deduction_policy_version,
    plannedHours: s.planned_hours,
    workedHours: s.worked_hours,
    missingHours: s.missing_hours,
    overtimeHours: s.overtime_hours,
    status: s.status,
    createdAt: s.created_at,
    updatedAt: s.updated_at,
  };
}

function toReport(r: ServerMonthlySalaryReport): MonthlySalaryReport {
  return {
    month: r.month,
    count: r.count,
    totalBaseSalary: r.total_base_salary,
    totalBonus: r.total_bonus,
    totalDeductions: r.total_deductions,
    totalSalary: r.total_salary,
    salaries: r.salaries.map(toSalary),
  };
}

function toServerRequest(data: CreateSalaryRequest | UpdateSalaryRequest) {
  return {
    employee_id: 'employeeId' in data ? data.employeeId : undefined,
    month: 'month' in data ? data.month : undefined,
    base_salary: data.baseSalary,
    client_payments: data.clientPayments,
    deductions: data.deductions,
    status: data.status,
  };
}

class SalariesApiClient {
  private client: AxiosInstance;

  constructor() {
    this.client = axios.create({
      baseURL: `${API_BASE_URL}/salaries`,
      headers: {
        'Content-Type': 'application/json',
      },
    });

    this.client.interceptors.request.use((config) => {
      const token = localStorage.getItem('token');
      if (token) {
        config.headers.Authorization = `Bearer ${token}`;
      }
      return config;
    });

    this.client.interceptors.response.use(
      (response) => response,
      (error) => {
        if (error.response?.status === 401) {
          localStorage.removeItem('token');
          window.location.href = '/login';
        }
        return Promise.reject(error);
      }
    );
  }

  /**
   * Create a new salary record
   */
  async createSalary(data: CreateSalaryRequest): Promise<Salary> {
    const response = await this.client.post<ServerSalary>('/', toServerRequest(data));
    return toSalary(response.data);
  }

  /**
   * Get all salary records with optional filtering
   */
  async getSalaries(month?: string, status?: SalaryStatus | 'all', employeeId?: number): Promise<Salary[]> {
    const params: Record<string, string> = {};
    if (month) params.month = month;
    if (status && status !== 'all') params.status = status;
    if (employeeId) params.employee_id = String(employeeId);

    const response = await this.client.get<ServerSalary[]>('/', { params });
    return (response.data || []).map(toSalary);
  }

  /**
   * Get a single salary record by ID
   */
  async getSalary(id: number): Promise<Salary> {
    const response = await this.client.get<ServerSalary>(`/${id}`);
    return toSalary(response.data);
  }

  /**
   * Update a salary record
   */
  async updateSalary(id: number, data: UpdateSalaryRequest): Promise<Salary> {
    const response = await this.client.patch<ServerSalary>(`/${id}`, toServerRequest(data));
    return toSalary(response.data);
  }

  /**
   * Delete a salary record
   */
  async deleteSalary(id: number): Promise<void> {
    await this.client.delete(`/${id}`);
  }

  /**
   * Calculate salaries for all (or specified) employees for a month.
   * When entries is omitted, drafts are generated for every active employee.
   */
  async calculateMonthlySalaries(month: string, entries?: CalculationEntry[]): Promise<Salary[]> {
    const response = await this.client.post<ServerSalary[]>('/calculate', {
      month,
      entries: entries?.map((e) => ({
        employee_id: e.employeeId,
        client_payments: e.clientPayments,
        deductions: e.deductions,
      })),
    });
    return (response.data || []).map(toSalary);
  }

  /**
   * Approve a salary record
   */
  async approveSalary(id: number): Promise<Salary> {
    const response = await this.client.patch<ServerSalary>(`/${id}/approve`);
    return toSalary(response.data);
  }

  /**
   * Mark a salary record as paid
   */
  async markAsPaid(id: number): Promise<Salary> {
    const response = await this.client.patch<ServerSalary>(`/${id}/pay`);
    return toSalary(response.data);
  }

  /**
   * Get the monthly salary report
   */
  async getMonthlySalaryReport(month: string): Promise<MonthlySalaryReport> {
    const response = await this.client.get<ServerMonthlySalaryReport>('/report', { params: { month } });
    return toReport(response.data);
  }
}

export const salariesApi = new SalariesApiClient();
