// src/pages/SalariesPage.tsx

import { useState, useEffect, useCallback } from 'react';
import { SalaryStatus, type Salary } from '../types/salary';
import type { Employee } from '../types/employee';
import { getSalaryError, salariesApi } from '../api/salariesApi';
import { employeesApi } from '../api/employeesApi';
import { SalaryForm } from '../components/SalaryForm';
import { useAuth } from '../context/AuthContext';
import { formatMoney as formatCurrency } from '../utils/currency';

function currentMonth(): string {
  const d = new Date();
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`;
}

export function SalariesPage() {
  const { user } = useAuth();
  const [salaries, setSalaries] = useState<Salary[]>([]);
  const [employees, setEmployees] = useState<Employee[]>([]);
  const [loading, setLoading] = useState(false);
  const [calculating, setCalculating] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [showForm, setShowForm] = useState(false);
  const [selectedSalary, setSelectedSalary] = useState<Salary | undefined>(undefined);
  const [deleteConfirm, setDeleteConfirm] = useState<number | null>(null);

  const [monthFilter, setMonthFilter] = useState<string>(currentMonth());
  const [statusFilter, setStatusFilter] = useState<SalaryStatus | 'all'>('all');

  const employeeName = (id: number) => employees.find((e) => e.id === id)?.name || `#${id}`;

  const loadSalaries = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await salariesApi.getSalaries(monthFilter, statusFilter);
      setSalaries(Array.isArray(data) ? data : []);
    } catch (err) {
      setError(getSalaryError(err, 'Не удалось загрузить зарплаты'));
    } finally {
      setLoading(false);
    }
  }, [monthFilter, statusFilter]);

  useEffect(() => {
    employeesApi
      .getEmployees()
      .then((data) => setEmployees(Array.isArray(data) ? data : []))
      .catch(() => setEmployees([]));
  }, []);

  useEffect(() => {
    loadSalaries();
  }, [loadSalaries]);

  const handleCreateNew = () => {
    setSelectedSalary(undefined);
    setShowForm(true);
  };

  const handleEdit = (salary: Salary) => {
    setSelectedSalary(salary);
    setShowForm(true);
  };

  const handleFormSuccess = () => {
    setShowForm(false);
    setSelectedSalary(undefined);
    loadSalaries();
  };

  const handleFormCancel = () => {
    setShowForm(false);
    setSelectedSalary(undefined);
  };

  const handleDelete = async (id: number) => {
    try {
      await salariesApi.deleteSalary(id);
      setDeleteConfirm(null);
      loadSalaries();
    } catch (err) {
      setError(getSalaryError(err, 'Не удалось удалить зарплату'));
    }
  };

  const handleApprove = async (id: number) => {
    try {
      await salariesApi.approveSalary(id);
      loadSalaries();
    } catch (err) {
      setError(getSalaryError(err, 'Не удалось одобрить зарплату'));
    }
  };

  const handlePay = async (id: number) => {
    try {
      await salariesApi.markAsPaid(id);
      loadSalaries();
    } catch (err) {
      setError(getSalaryError(err, 'Не удалось отметить зарплату оплаченной'));
    }
  };

  const handleCalculateAll = async () => {
    setCalculating(true);
    setError(null);
    try {
      await salariesApi.calculateMonthlySalaries(`${monthFilter}-01`);
      loadSalaries();
    } catch (err) {
      setError(getSalaryError(err, 'Не удалось рассчитать зарплаты'));
    } finally {
      setCalculating(false);
    }
  };

  const getStatusBadgeColor = (status: SalaryStatus): string => {
    switch (status) {
      case SalaryStatus.PAID:
        return 'bg-green-100 text-green-800';
      case SalaryStatus.APPROVED:
        return 'bg-yellow-100 text-yellow-800';
      case SalaryStatus.DRAFT:
      default:
        return 'bg-slate-700/60 text-slate-300';
    }
  };

  const getStatusLabel = (status: SalaryStatus): string => {
    switch (status) {
      case SalaryStatus.PAID:
        return 'Оплачено';
      case SalaryStatus.APPROVED:
        return 'Одобрено';
      case SalaryStatus.DRAFT:
        return 'Черновик';
      default:
        return status;
    }
  };

  const formatMoney = (value: number, currency = user?.base_currency_code || 'KZT') =>
    formatCurrency(value, currency, 0);

  if (showForm) {
    return (
      <div className="space-y-6">
        <SalaryForm salary={selectedSalary} onSuccess={handleFormSuccess} onCancel={handleFormCancel} />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold mb-1">Зарплаты</h1>
        <p className="text-sm text-slate-400">Расчёт и учёт зарплат сотрудников по месяцам</p>
      </div>

      {error && (
        <div className="mb-6 p-4 bg-rose-500/10 border border-rose-500/20 text-rose-300 rounded-lg">
          {error}
        </div>
      )}

      {user?.country_code === 'KG' && <div className="p-4 rounded-lg border border-amber-500/20 bg-amber-500/10 text-amber-200 text-sm">Автоматический расчёт налогов и удержаний для Кыргызстана пока не настроен. Система не применяет казахстанские удержания.</div>}

      <div className="card mb-6">
        <div className="flex flex-col md:flex-row gap-4 items-end justify-between">
          <div className="flex gap-4 flex-1">
            <div className="flex-1">
              <label className="block text-sm font-medium text-slate-300 mb-2">Месяц</label>
              <input
                type="month"
                value={monthFilter}
                onChange={(e) => setMonthFilter(e.target.value)}
                className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-200 focus:outline-none focus:border-blue-500"
              />
            </div>
            <div className="flex-1">
              <label className="block text-sm font-medium text-slate-300 mb-2">Статус</label>
              <select
                value={statusFilter}
                onChange={(e) => setStatusFilter(e.target.value as SalaryStatus | 'all')}
                className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-200 focus:outline-none focus:border-blue-500"
              >
                <option value="all">Все</option>
                <option value={SalaryStatus.DRAFT}>Черновик</option>
                <option value={SalaryStatus.APPROVED}>Одобрено</option>
                <option value={SalaryStatus.PAID}>Оплачено</option>
              </select>
            </div>
          </div>

          <div className="flex gap-3">
            <button
              onClick={handleCalculateAll}
              disabled={calculating}
              className="px-6 py-2 bg-cyan-600 text-white rounded-lg font-medium hover:bg-cyan-700 disabled:opacity-50 whitespace-nowrap"
            >
              {calculating ? 'Расчёт...' : 'Рассчитать все за месяц'}
            </button>
            <button
              onClick={handleCreateNew}
              className="px-6 py-2 bg-blue-600 text-white rounded-lg font-medium hover:bg-blue-700 whitespace-nowrap"
            >
              + Новая зарплата
            </button>
          </div>
        </div>
      </div>

      <div className="card p-0 overflow-hidden">
        {loading ? (
          <div className="p-8 text-center text-slate-500">Загрузка зарплат...</div>
        ) : salaries.length === 0 ? (
          <div className="p-8 text-center text-slate-500">Нет данных за выбранный период</div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full">
              <thead className="bg-slate-800/60 border-b border-slate-800">
                <tr>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Сотрудник</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Месяц</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">База</th>
				  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Часы план / факт</th>
				  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Оплаты клиентов</th>
				  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Комиссия</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Прочие удержания</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Начислено</th>
				  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">ОПВ</th>
				  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">ИПН</th>
				  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">ВОСМС</th>
				  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Общие удержания</th>
				  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">К выплате</th>
				  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Соц. отчисления</th>
				  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Расход компании</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Статус</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Действия</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-800/60">
                {salaries.map((s) => (
                  <tr key={s.id} className="hover:bg-slate-800/30 transition-colors">
                    <td className="px-6 py-4 text-sm text-slate-200 font-medium">{employeeName(s.employeeId)}</td>
                    <td className="px-6 py-4 text-sm text-slate-400">
                      {new Date(s.month).toLocaleDateString('ru-RU', { year: 'numeric', month: 'long' })}
                    </td>
                    <td className="px-6 py-4 text-sm text-slate-400">{formatMoney(s.baseSalary, s.currencyCode)}</td>
					<td className="px-6 py-4 text-sm text-slate-400">{s.plannedHours} / <span className="text-emerald-300">{s.workedHours}</span>{s.missingHours>0&&<div className="text-xs text-rose-300">−{s.missingHours} ч</div>}{s.overtimeHours>0&&<div className="text-xs text-amber-300">+{s.overtimeHours} ч</div>}</td>
					<td className="px-6 py-4 text-sm text-slate-400">{formatMoney(s.clientPayments)}</td>
                    <td className="px-6 py-4 text-sm text-slate-400">{formatMoney(s.bonus)}</td>
                    <td className="px-6 py-4 text-sm text-slate-400">{formatMoney(s.deductions)}</td>
                    <td className="px-6 py-4 text-sm text-slate-100 font-semibold">{formatMoney(s.totalSalary)}</td>
					<td className="px-6 py-4 text-sm text-amber-300">{formatMoney(s.pensionContribution)} ({s.pensionRate}%)</td>
					<td className="px-6 py-4 text-sm text-amber-300">{formatMoney(s.incomeTax)} ({s.incomeTaxRate}%)</td>
					<td className="px-6 py-4 text-sm text-amber-300">{formatMoney(s.medicalContribution)} ({s.medicalRate}%)</td>
					<td className="px-6 py-4 text-sm text-rose-300 font-semibold">{formatMoney(s.statutoryDeductions)}</td>
					<td className="px-6 py-4 text-sm text-emerald-300 font-semibold">{formatMoney(s.netSalary)}</td>
					<td className="px-6 py-4 text-sm text-slate-400">{formatMoney(s.socialContribution)} ({s.socialRate}%)</td>
					<td className="px-6 py-4 text-sm text-blue-300">{formatMoney(s.employerCost)}</td>
                    <td className="px-6 py-4 text-sm">
                      <span className={`px-3 py-1 rounded-full text-xs font-medium ${getStatusBadgeColor(s.status)}`}>
                        {getStatusLabel(s.status)}
                      </span>
                    </td>
                    <td className="px-6 py-4 text-sm space-x-2 whitespace-nowrap">
                      {s.status === SalaryStatus.DRAFT && (
                        <>
                          <button
                            onClick={() => handleEdit(s)}
                            className="px-3 py-1 bg-blue-500/15 text-blue-300 rounded hover:bg-blue-500/25 font-medium"
                          >
                            Изменить
                          </button>
                          <button
                            onClick={() => handleApprove(s.id)}
                            className="px-3 py-1 bg-amber-500/15 text-amber-300 rounded hover:bg-amber-500/25 font-medium"
                          >
                            Одобрить
                          </button>
                        </>
                      )}
                      {s.status === SalaryStatus.APPROVED && (
                        <button
                          onClick={() => handlePay(s.id)}
                          className="px-3 py-1 bg-emerald-500/15 text-emerald-300 rounded hover:bg-emerald-500/25 font-medium"
                        >
                          Оплатить
                        </button>
                      )}
                      {s.status === SalaryStatus.DRAFT && (
                        <button
                          onClick={() => setDeleteConfirm(s.id)}
                          className="px-3 py-1 bg-rose-500/15 text-rose-300 rounded hover:bg-rose-500/25 font-medium"
                        >
                          Удалить
                        </button>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {deleteConfirm !== null && (
        <div className="fixed inset-0 bg-slate-950/80 backdrop-blur-sm flex items-center justify-center z-50 p-4">
          <div className="card max-w-sm mx-auto">
            <h3 className="text-lg font-bold text-slate-100 mb-4">Удалить запись о зарплате?</h3>
            <p className="text-slate-400 mb-6">Это действие нельзя будет отменить.</p>
            <div className="flex gap-4 justify-end">
              <button
                onClick={() => setDeleteConfirm(null)}
                className="px-4 py-2 bg-slate-800 text-slate-300 border border-slate-700 rounded-lg font-medium hover:bg-slate-700"
              >
                Отмена
              </button>
              <button
                onClick={() => handleDelete(deleteConfirm)}
                className="px-4 py-2 bg-rose-600 text-white rounded-lg font-medium hover:bg-rose-500"
              >
                Удалить
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
