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

  async getSalaryReport(): Promise<ManagerSalaryReport[]> {
    const response = await this.client.get<ManagerSalaryReport[]>('/salary-report');
    return response.data || [];
  }
}

export const managersApi = new ManagersApiClient();
