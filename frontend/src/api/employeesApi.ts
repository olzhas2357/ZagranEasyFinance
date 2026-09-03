// src/api/employeesApi.ts

import axios, { type AxiosInstance } from 'axios';
import type {
  Employee,
  CreateEmployeeRequest,
  UpdateEmployeeRequest,
  EmployeeStatus,
  EmployeeRole,
} from '../types/employee';

const API_BASE_URL = import.meta.env.VITE_API_URL || '/api';

type ServerEmployee = {
  id: number;
  name: string;
  email?: string;
  position?: string;
  role: EmployeeRole;
  hire_date?: string | null;
  default_salary: number;
  status: EmployeeStatus;
  created_at: string;
  updated_at: string;
};

function toEmployee(employee: ServerEmployee): Employee {
  return {
    id: employee.id,
    name: employee.name,
    email: employee.email,
    position: employee.position,
    role: employee.role,
    hireDate: employee.hire_date,
    defaultSalary: employee.default_salary,
    status: employee.status,
    createdAt: employee.created_at,
    updatedAt: employee.updated_at,
  };
}

function toServerDate(value: string | Date | null | undefined): string | null {
  if (!value) {
    return null;
  }

  if (typeof value === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(value)) {
    return `${value}T00:00:00Z`;
  }

  return new Date(value).toISOString();
}

function toServerRequest(data: CreateEmployeeRequest | UpdateEmployeeRequest) {
  return {
    name: data.name,
    email: data.email,
    position: data.position,
    role: data.role,
    hire_date: toServerDate(data.hireDate),
    default_salary: data.defaultSalary,
    status: data.status,
  };
}

class EmployeesApiClient {
  private client: AxiosInstance;

  constructor() {
    this.client = axios.create({
      baseURL: `${API_BASE_URL}/employees`,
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
   * Create a new employee
   */
  async createEmployee(data: CreateEmployeeRequest): Promise<Employee> {
    const response = await this.client.post<ServerEmployee>('/', JSON.stringify(toServerRequest(data)));
    return toEmployee(response.data);
  }

  /**
   * Get all employees with optional status/role filtering
   */
  async getEmployees(
    status?: EmployeeStatus | 'all',
    role?: EmployeeRole | 'all'
  ): Promise<Employee[]> {
    const params: Record<string, string> = {};
    if (status && status !== 'all') {
      params.status = status;
    }
    if (role && role !== 'all') {
      params.role = role;
    }

    const response = await this.client.get<ServerEmployee[]>('/', { params });
    return (response.data || []).map(toEmployee);
  }

  /**
   * Get a single employee by ID
   */
  async getEmployee(id: number): Promise<Employee> {
    const response = await this.client.get<ServerEmployee>(`/${id}`);
    return toEmployee(response.data);
  }

  /**
   * Update an employee
   */
  async updateEmployee(id: number, data: UpdateEmployeeRequest): Promise<Employee> {
    const response = await this.client.patch<ServerEmployee>(`/${id}`, JSON.stringify(toServerRequest(data)));
    return toEmployee(response.data);
  }

  /**
   * Delete an employee
   */
  async deleteEmployee(id: number): Promise<void> {
    await this.client.delete(`/${id}`);
  }
}

export const employeesApi = new EmployeesApiClient();
