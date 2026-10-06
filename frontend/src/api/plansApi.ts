// src/api/plansApi.ts

import axios, { type AxiosInstance } from 'axios';
import type { Plan, CreatePlanRequest, UpdatePlanRequest, PlanType, PlanSummary } from '../types/plan';

const API_BASE_URL = import.meta.env.VITE_API_URL || '/api';

function toLocalDate(value: Date): string {
  return `${value.getFullYear()}-${String(value.getMonth() + 1).padStart(2, '0')}-${String(value.getDate()).padStart(2, '0')}`;
}

class PlansApiClient {
  private client: AxiosInstance;

  constructor() {
    this.client = axios.create({
      baseURL: `${API_BASE_URL}/plans`,
      headers: {
        'Content-Type': 'application/json',
      },
    });

    // Add token to every request
    this.client.interceptors.request.use((config) => {
      const token = localStorage.getItem('token');
      if (token) {
        config.headers.Authorization = `Bearer ${token}`;
      }
      return config;
    });

    // Handle 401 errors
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
   * Create a new plan
   */
  async createPlan(data: CreatePlanRequest): Promise<Plan> {
    const response = await this.client.post<Plan>('/', data);
    return response.data;
  }

  /**
   * Get all plans with optional filtering
   */
  async getPlans(
    month?: string | Date,
    type?: PlanType | 'all',
    category?: string
  ): Promise<Plan[]> {
    const params: Record<string, string | number> = {};

    if (month) {
      const dateStr = typeof month === 'string' ? month : toLocalDate(month);
      params.month = dateStr;
    }

    if (type && type !== 'all') {
      params.type = type;
    }

    if (category) {
      params.category = category;
    }

    const response = await this.client.get<Plan[]>('/', { params });
    return response.data || [];
  }

  /**
   * Get a single plan by ID
   */
  async getPlan(id: number): Promise<Plan> {
    const response = await this.client.get<Plan>(`/${id}`);
    return response.data;
  }

  /**
   * Update a plan
   */
  async updatePlan(id: number, data: UpdatePlanRequest): Promise<Plan> {
    const response = await this.client.patch<Plan>(`/${id}`, data);
    return response.data;
  }

  /**
   * Delete a plan
   */
  async deletePlan(id: number): Promise<void> {
    await this.client.delete(`/${id}`);
  }

  /**
   * Get plan summary for a specific month
   */
  async getPlanSummary(month: string | Date): Promise<PlanSummary> {
    const dateStr = typeof month === 'string' ? month : toLocalDate(month);
    const response = await this.client.get<PlanSummary>(`/summary/${dateStr}`);
    return response.data;
  }

  /**
   * Get all income plans
   */
  async getIncomes(): Promise<Plan[]> {
    return this.getPlans(undefined, 'income');
  }

  /**
   * Get all expense plans
   */
  async getExpenses(): Promise<Plan[]> {
    return this.getPlans(undefined, 'expense');
  }

  /**
   * Get plans for current month
   */
  async getCurrentMonthPlans(): Promise<Plan[]> {
    const now = new Date();
    return this.getPlans(now);
  }
}

export const plansApi = new PlansApiClient();
