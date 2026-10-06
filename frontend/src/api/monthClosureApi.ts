// src/api/monthClosureApi.ts

import axios, { type AxiosInstance } from 'axios';
import type {
  CreateMonthClosureRequest,
  CloseMonthRequest,
  ClosePeriodRequest,
  MonthReadiness,
  UpdateMonthClosureRequest,
  MonthClosureResponse,
  MonthClosureFilter,
} from '../types/monthclosure';

const configuredApiUrl = import.meta.env.VITE_API_URL?.replace(/\/$/, '');
const API_BASE_URL = !configuredApiUrl
  ? '/api'
  : configuredApiUrl.endsWith('/api')
    ? configuredApiUrl
    : `${configuredApiUrl}/api`;

export function getMonthClosureError(error: unknown, fallback: string): string {
  if (!axios.isAxiosError(error)) return error instanceof Error ? error.message : fallback;
  const details = typeof error.response?.data === 'string' ? error.response.data.trim() : '';
  return details || fallback;
}

class MonthClosureApiClient {
  private api: AxiosInstance;

  constructor() {
    this.api = axios.create({
      baseURL: `${API_BASE_URL}/month-closures`,
      headers: {
        'Content-Type': 'application/json',
      },
    });

    // Request interceptor to add token
    this.api.interceptors.request.use((config) => {
      const token = localStorage.getItem('token');
      if (token) {
        config.headers.Authorization = `Bearer ${token}`;
      }
      return config;
    });

    // Response interceptor to handle 401
    this.api.interceptors.response.use(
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

  async createMonthClosure(req: CreateMonthClosureRequest): Promise<MonthClosureResponse> {
    const response = await this.api.post<MonthClosureResponse>('/', req);
    return response.data;
  }

  async getMonthClosures(filter?: MonthClosureFilter): Promise<MonthClosureResponse[]> {
    const params = new URLSearchParams();
    if (filter) {
      if (filter.year) params.append('year', filter.year.toString());
      if (filter.status) params.append('status', filter.status);
      if (filter.limit) params.append('limit', filter.limit.toString());
      if (filter.offset) params.append('offset', filter.offset.toString());
    }
    const response = await this.api.get<MonthClosureResponse[]>('/', { params });
    return response.data;
  }

  async getMonthClosure(id: number): Promise<MonthClosureResponse> {
    const response = await this.api.get<MonthClosureResponse>(`/${id}`);
    return response.data;
  }

  async updateMonthClosure(
    id: number,
    req: UpdateMonthClosureRequest
  ): Promise<MonthClosureResponse> {
    const response = await this.api.patch<MonthClosureResponse>(`/${id}`, req);
    return response.data;
  }

  async deleteMonthClosure(id: number): Promise<void> {
    await this.api.delete(`/${id}`);
  }

  async closeMonth(id: number, req: CloseMonthRequest): Promise<MonthClosureResponse> {
    const response = await this.api.post<MonthClosureResponse>(`/${id}/close`, req);
    return response.data;
  }

  async getMonthReadiness(month: string): Promise<MonthReadiness> {
    const response = await this.api.get<MonthReadiness>('/readiness', { params: { month } });
    return response.data;
  }

  async closePeriod(req: ClosePeriodRequest): Promise<MonthClosureResponse> {
    const response = await this.api.post<MonthClosureResponse>('/close-period', req);
    return response.data;
  }

  async getClosedMonths(year?: number): Promise<MonthClosureResponse[]> {
    const params = new URLSearchParams();
    if (year) params.append('year', year.toString());
    const response = await this.api.get<MonthClosureResponse[]>('/closed', { params });
    return response.data;
  }
}

export const monthClosureApi = new MonthClosureApiClient();
