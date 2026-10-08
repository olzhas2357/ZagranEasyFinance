// src/components/EmployeeForm.tsx

import { useState, type ChangeEvent, type FormEvent } from 'react';
import axios from 'axios';
import {
  EmployeeRole,
  EmployeeStatus,
  type Employee,
  type CreateEmployeeRequest,
  type UpdateEmployeeRequest,
} from '../types/employee';
import { employeesApi } from '../api/employeesApi';
import { useAuth } from '../context/AuthContext';
import { currencySymbol } from '../utils/currency';

interface EmployeeFormProps {
  employee?: Employee;
  onSuccess?: () => void;
  onCancel?: () => void;
}

export function EmployeeForm({ employee, onSuccess, onCancel }: EmployeeFormProps) {
  const { user } = useAuth();
	const canEditFixedSalary = user?.role === 'owner' || user?.role === 'admin' || user?.role === 'director';
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [formData, setFormData] = useState<Partial<Employee>>(
    employee || {
      name: '',
      email: '',
      position: '',
      role: EmployeeRole.STAFF,
      defaultSalary: 0,
      status: EmployeeStatus.ACTIVE,
    }
  );

  const handleChange = (e: ChangeEvent<HTMLInputElement | HTMLSelectElement>) => {
    const { name, value } = e.target;

    setFormData((prev) => ({
      ...prev,
      [name]: name === 'defaultSalary' ? parseFloat(value) || 0 : value,
    }));
  };

  const handleDateChange = (value: string) => {
    setFormData((prev) => ({
      ...prev,
      hireDate: value || null,
    }));
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError(null);

    try {
      if (employee?.id) {
        const updateData: UpdateEmployeeRequest = {
          name: formData.name,
          email: formData.email,
          position: formData.position,
          role: formData.role as EmployeeRole,
          hireDate: formData.hireDate,
          ...(canEditFixedSalary ? { defaultSalary: formData.defaultSalary } : {}),
          status: formData.status as EmployeeStatus,
        };
        await employeesApi.updateEmployee(employee.id, updateData);
      } else {
        const createData: CreateEmployeeRequest = {
          name: formData.name || '',
          email: formData.email,
          position: formData.position,
          role: formData.role as EmployeeRole,
          hireDate: formData.hireDate,
          ...(canEditFixedSalary ? { defaultSalary: formData.defaultSalary } : {}),
          status: formData.status as EmployeeStatus,
        };
        await employeesApi.createEmployee(createData);
      }
      onSuccess?.();
    } catch (err: unknown) {
      if (axios.isAxiosError(err)) {
        const message = typeof err.response?.data === 'string'
          ? err.response.data.trim()
          : undefined;
        setError(message || 'Не удалось сохранить сотрудника');
      } else {
        setError(err instanceof Error ? err.message : 'Не удалось сохранить сотрудника');
      }
    } finally {
      setLoading(false);
    }
  };

  return (
    <form onSubmit={handleSubmit} className="card space-y-6">
      <h2 className="text-xl font-semibold">
        {employee ? 'Редактировать сотрудника' : 'Новый сотрудник'}
      </h2>

      {error && (
        <div className="p-4 bg-rose-500/10 border border-rose-500/20 text-rose-300 rounded-lg">
          {error}
        </div>
      )}

      {/* ФИО */}
      <div>
        <label className="block text-sm font-medium text-slate-300 mb-2">
          ФИО *
        </label>
        <input
          type="text"
          name="name"
          value={formData.name || ''}
          onChange={handleChange}
          placeholder="Например, Айдана Садыкова"
          required
          className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 placeholder-slate-500 focus:outline-none focus:border-blue-500"
        />
      </div>

      {/* Email и Должность */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-2">
            Email
          </label>
          <input
            type="email"
            name="email"
            value={formData.email || ''}
            onChange={handleChange}
            placeholder="employee@mail.kz"
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 placeholder-slate-500 focus:outline-none focus:border-blue-500"
          />
        </div>
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-2">
            Должность
          </label>
          <input
            type="text"
            name="position"
            value={formData.position || ''}
            onChange={handleChange}
            placeholder="Например, Developer"
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 placeholder-slate-500 focus:outline-none focus:border-blue-500"
          />
        </div>
      </div>

      {/* Роль и Статус */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-2">
            Роль
          </label>
          <select
            name="role"
            value={formData.role || EmployeeRole.STAFF}
            onChange={handleChange}
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 focus:outline-none focus:border-blue-500"
          >
            <option value={EmployeeRole.STAFF}>Сотрудник</option>
            <option value={EmployeeRole.MANAGER}>Менеджер</option>
            <option value={EmployeeRole.ADMIN}>Админ</option>
          </select>
        </div>
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-2">
            Статус
          </label>
          <select
            name="status"
            value={formData.status || EmployeeStatus.ACTIVE}
            onChange={handleChange}
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 focus:outline-none focus:border-blue-500"
          >
            <option value={EmployeeStatus.ACTIVE}>Активный</option>
            <option value={EmployeeStatus.INACTIVE}>Неактивный</option>
            <option value={EmployeeStatus.ON_LEAVE}>В отпуске</option>
          </select>
        </div>
      </div>

      {/* Зарплата и Дата найма */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-2">
            Зарплата по умолчанию ({currencySymbol(user?.base_currency_code || 'KZT')})
          </label>
          <input
            type="number"
            name="defaultSalary"
            value={formData.defaultSalary || 0}
            onChange={handleChange}
            step="0.01"
            min="0"
            disabled={!canEditFixedSalary}
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 focus:outline-none focus:border-blue-500 disabled:opacity-50 disabled:cursor-not-allowed"
          />
		  {!canEditFixedSalary && <p className="mt-1 text-xs text-slate-500">Изменение доступно директору и администратору</p>}
        </div>
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-2">
            Дата найма
          </label>
          <input
            type="date"
            value={
              formData.hireDate
                ? new Date(formData.hireDate).toISOString().split('T')[0]
                : ''
            }
            onChange={(e) => handleDateChange(e.target.value)}
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 focus:outline-none focus:border-blue-500"
          />
        </div>
      </div>

      {/* Кнопки */}
      <div className="flex gap-4 pt-6">
        <button
          type="submit"
          disabled={loading}
          className="flex-1 px-6 py-3 bg-blue-600 text-white rounded-lg font-semibold hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        >
          {loading ? 'Сохранение...' : employee ? 'Обновить' : 'Добавить сотрудника'}
        </button>
        {onCancel && (
          <button
            type="button"
            onClick={onCancel}
            className="flex-1 px-6 py-3 bg-slate-800 text-slate-300 border border-slate-700 rounded-lg font-medium hover:bg-slate-700"
          >
            Отмена
          </button>
        )}
      </div>
    </form>
  );
}
