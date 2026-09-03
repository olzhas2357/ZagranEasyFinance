export const EmployeeRole = {
  STAFF: 'staff',
  MANAGER: 'manager',
  ADMIN: 'admin',
} as const

export type EmployeeRole = typeof EmployeeRole[keyof typeof EmployeeRole]

export const EmployeeStatus = {
  ACTIVE: 'active',
  INACTIVE: 'inactive',
  ON_LEAVE: 'on_leave',
} as const

export type EmployeeStatus = typeof EmployeeStatus[keyof typeof EmployeeStatus]

export interface Employee {
  id: number;
  name: string;
  email?: string;
  position?: string;
  role: EmployeeRole;
  hireDate?: string | Date | null;
  defaultSalary: number;
  status: EmployeeStatus;
  createdAt: string | Date;
  updatedAt: string | Date;
}

export interface CreateEmployeeRequest {
  name: string;
  email?: string;
  position?: string;
  role?: EmployeeRole;
  hireDate?: string | Date | null;
  defaultSalary?: number;
  status?: EmployeeStatus;
}

export interface UpdateEmployeeRequest {
  name?: string;
  email?: string;
  position?: string;
  role?: EmployeeRole;
  hireDate?: string | Date | null;
  defaultSalary?: number;
  status?: EmployeeStatus;
}

export interface EmployeeResponse {
  id: number;
  name: string;
  email?: string;
  position?: string;
  role: EmployeeRole;
  hireDate?: string | Date | null;
  defaultSalary: number;
  status: EmployeeStatus;
  createdAt: string | Date;
  updatedAt: string | Date;
}

export interface EmployeeFilter {
  status?: EmployeeStatus | 'all';
  role?: EmployeeRole | 'all';
  limit?: number;
  offset?: number;
}
