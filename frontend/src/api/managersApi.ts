import axios, { type AxiosInstance } from 'axios';

const configuredApiUrl = import.meta.env.VITE_API_URL?.replace(/\/$/, '');
const API_BASE_URL = !configuredApiUrl
  ? '/api'
  : configuredApiUrl.endsWith('/api')
    ? configuredApiUrl
    : `${configuredApiUrl}/api`;

export interface Manager {
  id: number;
  name: string;
  email: string;
  phone: string;
  fixed_salary: number;
  commission_percent_default: number;
  is_active: boolean;
}

export interface CreateManagerRequest {
  name: string;
  email?: string;
  phone?: string;
  fixed_salary?: number;
  commission_percent_default: number;
}

export interface ManagerSalaryReport {
  manager_id: number;
  name: string;
  fixed_salary: number;
  client_count: number;
  total_paid: number;
  commission_percent: number;
  commission_amount: number;
  total_salary: number;
}

export interface ManagerPaymentSummary {
  manager_id: number;
  name: string;
  client_count: number;
  contract_amount: number;
  initial_deposits: number;
  installment_payments: number;
  total_paid: number;
  remaining: number;
}

export interface ManagerNotification {
  id: number;
  manager_id: number;
  manager_name: string;
  client_id: number;
  client_name: string;
  kind: 'initial_deposit' | 'installment_payment';
  amount: number;
  occurred_at: string;
  read_at?: string;
  created_at: string;
}
export interface ManagerMonthlyPlan {
  manager_id: number;
  name: string;
  month: string;
  planned_revenue: number;
  actual_revenue: number;
  planned_clients: number;
  actual_clients: number;
  planned_daily_new_leads: number;
  planned_sales: number;
  actual_sales: number;
  planned_daily_calls: number;
  actual_calls: number;
  planned_daily_followups: number;
  actual_followups: number;
  planned_daily_qualified_leads: number;
  actual_qualified_leads: number;
  planned_daily_meetings: number;
  actual_meetings: number;
  planned_weekly_successful_meetings: number;
  planned_daily_successful_meetings: number;
  actual_successful_meetings: number;
  completion_percent: number;
}

export interface ManagerDailyActivity {
  manager_id: number;
  name: string;
  date: string;
  new_leads: number;
  processed_leads: number;
  unprocessed_leads: number;
  calls: number;
  followups: number;
  qualified_leads: number;
  scheduled_meetings: number;
  successful_meetings: number;
  deals_with_prepayment: number;
  prepayment_amount: number;
  fully_paid_deals: number;
  full_payment_amount: number;
}

export interface SaveManagerDailyActivityRequest {
  date: string;
  new_leads?: number;
  processed_leads: number;
  unprocessed_leads: number;
  calls: number;
  followups: number;
  qualified_leads: number;
  scheduled_meetings: number;
  successful_meetings: number;
}

export interface ManagerKPIWeights {
  revenue: number;
  new_leads: number;
  deals: number;
  calls: number;
  followups: number;
  qualified_leads: number;
  scheduled_meetings: number;
  successful_meetings: number;
}

class ManagersApiClient {
  private client: AxiosInstance;

  constructor() {
    this.client = axios.create({
      baseURL: `${API_BASE_URL}/managers`,
      headers: { 'Content-Type': 'application/json' },
    });
    this.client.interceptors.request.use((config) => {
      const token = localStorage.getItem('token');
      if (token) config.headers.Authorization = `Bearer ${token}`;
      return config;
    });
  }

  async listActive(): Promise<Manager[]> {
    const response = await this.client.get<Manager[]>('/');
    return response.data || [];
  }

  async create(data: CreateManagerRequest): Promise<Manager> {
    const response = await this.client.post<Manager>('/', data);
    return response.data;
  }

  async update(id:number,data:{fixed_salary?:number;commission_percent_default?:number}):Promise<Manager> {
    const response=await this.client.patch<Manager>(`/${id}`,data);
    return response.data;
  }

  async getSalaryReport(): Promise<ManagerSalaryReport[]> {
    const response = await this.client.get<ManagerSalaryReport[]>('/salary-report');
    return response.data || [];
  }

  async getPaymentSummary(): Promise<ManagerPaymentSummary[]> {
    const response = await this.client.get<ManagerPaymentSummary[]>('/payment-summary');
    return response.data || [];
  }

  async getNotifications(): Promise<ManagerNotification[]> {
    const response = await this.client.get<ManagerNotification[]>('/notifications');
    return response.data || [];
  }

  async markNotificationRead(id: number): Promise<void> {
    await this.client.patch(`/notifications/${id}/read`);
  }
  async getMonthlyPlans(month:string):Promise<ManagerMonthlyPlan[]> {
    const response=await this.client.get<ManagerMonthlyPlan[]>('/plans',{params:{month}});
    return response.data||[];
  }
  async updateMonthlyPlan(managerId: number, data: {
    month: string;
    planned_revenue: number;
    planned_clients: number;
    planned_daily_new_leads: number;
    planned_sales: number;
    planned_daily_calls: number;
    planned_daily_followups: number;
    planned_daily_qualified_leads: number;
    planned_daily_meetings: number;
    planned_weekly_successful_meetings: number;
    planned_daily_successful_meetings: number;
  }): Promise<void> {
    await this.client.put(`/plans/${managerId}`,data);
  }

  async getDailyActivity(date: string): Promise<ManagerDailyActivity[]> {
    const response = await this.client.get<ManagerDailyActivity[]>('/activity', { params: { date } });
    return response.data || [];
  }

  async saveDailyActivity(managerId: number, data: SaveManagerDailyActivityRequest): Promise<void> {
    await this.client.put(`/activity/${managerId}`, data);
  }

  async getKPIWeights(): Promise<ManagerKPIWeights> {
    const response = await this.client.get<ManagerKPIWeights>('/plan-weights');
    return response.data;
  }

  async updateKPIWeights(weights: ManagerKPIWeights): Promise<void> {
    await this.client.put('/plan-weights', weights);
  }
}

export const managersApi = new ManagersApiClient();
