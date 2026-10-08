// src/components/SalaryForm.tsx

import { useState, useEffect, type ChangeEvent, type FormEvent } from 'react';
import { SalaryStatus, type Salary, type CreateSalaryRequest, type UpdateSalaryRequest } from '../types/salary';
import type { Employee } from '../types/employee';
import { getSalaryError, salariesApi } from '../api/salariesApi';
import { employeesApi } from '../api/employeesApi';
import { useAuth } from '../context/AuthContext';
import { currencySymbol, formatMoney } from '../utils/currency';

interface SalaryFormProps {
  salary?: Salary;
  onSuccess?: () => void;
  onCancel?: () => void;
}

function toMonthInput(value: string | Date | undefined): string {
  if (!value) return '';
  const d = new Date(value);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`;
}

export function SalaryForm({ salary, onSuccess, onCancel }: SalaryFormProps) {
  const { user } = useAuth();
  const currency = salary?.currencyCode || user?.base_currency_code || 'KZT';
  const isKyrgyzstan = (salary?.calculationCountry || user?.country_code) === 'KG';
  const [employees, setEmployees] = useState<Employee[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [formData, setFormData] = useState<{
    employeeId: number;
    month: string;
    baseSalary: number;
    clientPayments: number;
    deductions: number;
    status: SalaryStatus;
  }>({
    employeeId: salary?.employeeId || 0,
    month: toMonthInput(salary?.month) || toMonthInput(new Date()),
    baseSalary: salary?.baseSalary || 0,
    clientPayments: salary?.clientPayments || 0,
    deductions: salary?.deductions || 0,
    status: salary?.status || SalaryStatus.DRAFT,
  });

  useEffect(() => {
    employeesApi
      .getEmployees()
      .then((data) => setEmployees(Array.isArray(data) ? data : []))
      .catch(() => setEmployees([]));
  }, []);

	const bonus = salary?.bonus || 0;
  const accrued = Math.max(formData.baseSalary + bonus - formData.deductions, 0);
  const pensionContribution = isKyrgyzstan ? 0 : accrued * 0.1;
  const incomeTax = isKyrgyzstan ? 0 : accrued * 0.1;
  const medicalContribution = isKyrgyzstan ? 0 : accrued * 0.02;
  const statutoryDeductions = pensionContribution + incomeTax + medicalContribution;
  const netSalary = accrued - statutoryDeductions;

  const handleChange = (e: ChangeEvent<HTMLInputElement | HTMLSelectElement>) => {
    const { name, value } = e.target;
    setFormData((prev) => ({
      ...prev,
      [name]:
        name === 'baseSalary' || name === 'clientPayments' || name === 'deductions'
          ? parseFloat(value) || 0
          : name === 'employeeId'
            ? parseInt(value, 10) || 0
            : value,
    }));
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError(null);

    try {
      if (salary?.id) {
        const updateData: UpdateSalaryRequest = {
          baseSalary: formData.baseSalary,
          clientPayments: formData.clientPayments,
          deductions: formData.deductions,
          status: formData.status,
        };
        await salariesApi.updateSalary(salary.id, updateData);
      } else {
        if (!formData.employeeId) {
          throw new Error('Выберите сотрудника');
        }
        const createData: CreateSalaryRequest = {
          employeeId: formData.employeeId,
          month: `${formData.month}-01`,
          baseSalary: formData.baseSalary,
          clientPayments: formData.clientPayments,
          deductions: formData.deductions,
          status: formData.status,
        };
        await salariesApi.createSalary(createData);
      }
      onSuccess?.();
    } catch (err) {
      setError(getSalaryError(err, 'Не удалось сохранить зарплату'));
    } finally {
      setLoading(false);
    }
  };

  return (
    <form onSubmit={handleSubmit} className="card space-y-6">
      <h2 className="text-xl font-semibold">
        {salary ? 'Редактировать зарплату' : 'Новая зарплата'}
      </h2>

      {error && (
        <div className="p-4 bg-rose-500/10 border border-rose-500/20 text-rose-300 rounded-lg">
          {error}
        </div>
      )}

      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-2">
            Сотрудник *
          </label>
          <select
            name="employeeId"
            value={formData.employeeId}
            onChange={handleChange}
            disabled={!!salary}
            required
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 focus:outline-none focus:border-blue-500 disabled:opacity-50"
          >
            <option value={0}>Выберите сотрудника</option>
            {employees.map((emp) => (
              <option key={emp.id} value={emp.id}>
                {emp.name}
              </option>
            ))}
          </select>
        </div>
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-2">
            Месяц *
          </label>
          <input
            type="month"
            name="month"
            value={formData.month}
            onChange={handleChange}
            disabled={!!salary}
            required
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 focus:outline-none focus:border-blue-500 disabled:opacity-50"
          />
        </div>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-2">
            Базовая зарплата ({currencySymbol(currency)})
          </label>
          <input
            type="number"
            name="baseSalary"
            value={formData.baseSalary}
            onChange={handleChange}
            min="0"
            step="0.01"
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 focus:outline-none focus:border-blue-500"
          />
		  <p className="mt-1 text-xs text-slate-500">Можно изменить до одобрения зарплаты</p>
        </div>
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-2">
            Платежи клиентов ({currencySymbol(currency)})
          </label>
          <input
            type="number"
            name="clientPayments"
            value={formData.clientPayments}
            onChange={handleChange}
            step="0.01"
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 focus:outline-none focus:border-blue-500"
          />
        </div>
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-2">
            Прочие удержания ({currencySymbol(currency)})
          </label>
          <input
            type="number"
            name="deductions"
            value={formData.deductions}
            onChange={handleChange}
            step="0.01"
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 focus:outline-none focus:border-blue-500"
          />
        </div>
      </div>

      <div className="grid grid-cols-2 md:grid-cols-4 gap-4 p-4 bg-slate-800/60 border border-slate-700 rounded-lg">
        <div>
		  <span className="block text-sm font-medium text-slate-400">Комиссия менеджера</span>
          <span className="text-lg font-semibold text-slate-100">
            {formatMoney(bonus, currency, 0)}
          </span>
        </div>
        <div>
          <span className="block text-sm font-medium text-slate-400">Начислено</span>
          <span className="text-lg font-semibold text-blue-400">
            {formatMoney(accrued, currency, 0)}
          </span>
        </div>
        <div>
          <span className="block text-sm font-medium text-slate-400">{isKyrgyzstan ? 'Автоматические удержания' : 'Общие удержания (22%)'}</span>
          <span className="text-lg font-semibold text-amber-300">
            {formatMoney(statutoryDeductions, currency, 0)}
          </span>
          <span className="block text-xs text-slate-500">{isKyrgyzstan ? 'Правила для Кыргызстана пока не настроены' : 'ОПВ 10% · ИПН 10% · ВОСМС 2%'}</span>
        </div>
        <div>
          <span className="block text-sm font-medium text-slate-400">К выплате</span>
          <span className="text-lg font-semibold text-emerald-300">
            {formatMoney(netSalary, currency, 0)}
          </span>
        </div>
      </div>

      <div>
        <label className="block text-sm font-medium text-slate-300 mb-2">
          Статус
        </label>
        <select
          name="status"
          value={formData.status}
          onChange={handleChange}
          className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 focus:outline-none focus:border-blue-500"
        >
          <option value={SalaryStatus.DRAFT}>Черновик</option>
          <option value={SalaryStatus.APPROVED}>Одобрено</option>
          <option value={SalaryStatus.PAID}>Оплачено</option>
        </select>
      </div>

      <div className="flex gap-4 pt-6">
        <button
          type="submit"
          disabled={loading}
          className="flex-1 px-6 py-3 bg-blue-600 text-white rounded-lg font-semibold hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        >
          {loading ? 'Сохранение...' : salary ? 'Обновить' : 'Добавить зарплату'}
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
