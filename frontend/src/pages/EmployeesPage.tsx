// src/pages/EmployeesPage.tsx

import { useState, useEffect } from 'react';
import { EmployeeStatus, EmployeeRole, type Employee } from '../types/employee';
import { employeesApi } from '../api/employeesApi';
import { EmployeeForm } from '../components/EmployeeForm';
import { useAuth } from '../context/AuthContext';
import { formatMoney } from '../utils/currency';

export function EmployeesPage() {
  const { user } = useAuth();
  const [employees, setEmployees] = useState<Employee[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [showForm, setShowForm] = useState(false);
  const [selectedEmployee, setSelectedEmployee] = useState<Employee | undefined>(undefined);
  const [deleteConfirm, setDeleteConfirm] = useState<number | null>(null);

  // Filter states
  const [statusFilter, setStatusFilter] = useState<EmployeeStatus | 'all'>('all');
  const [roleFilter, setRoleFilter] = useState<EmployeeRole | 'all'>('all');

  const loadEmployees = async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await employeesApi.getEmployees(statusFilter, roleFilter);
      setEmployees(Array.isArray(data) ? data : []);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load employees');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadEmployees();
  }, [statusFilter, roleFilter]);

  const handleCreateNew = () => {
    setSelectedEmployee(undefined);
    setShowForm(true);
  };

  const handleEdit = (employee: Employee) => {
    setSelectedEmployee(employee);
    setShowForm(true);
  };

  const handleFormSuccess = () => {
    setShowForm(false);
    setSelectedEmployee(undefined);
    loadEmployees();
  };

  const handleFormCancel = () => {
    setShowForm(false);
    setSelectedEmployee(undefined);
  };

  const handleDelete = async (id: number) => {
    try {
      await employeesApi.deleteEmployee(id);
      setDeleteConfirm(null);
      loadEmployees();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete employee');
    }
  };

  const getStatusBadgeColor = (status: EmployeeStatus): string => {
    switch (status) {
      case EmployeeStatus.ACTIVE:
        return 'bg-green-100 text-green-800';
      case EmployeeStatus.INACTIVE:
        return 'bg-slate-700/60 text-slate-300';
      case EmployeeStatus.ON_LEAVE:
        return 'bg-yellow-100 text-yellow-800';
      default:
        return 'bg-slate-700/60 text-slate-300';
    }
  };

  const getStatusLabel = (status: EmployeeStatus): string => {
    switch (status) {
      case EmployeeStatus.ACTIVE:
        return 'Активный';
      case EmployeeStatus.INACTIVE:
        return 'Неактивный';
      case EmployeeStatus.ON_LEAVE:
        return 'В отпуске';
      default:
        return status;
    }
  };

  const getRoleLabel = (role: EmployeeRole): string => {
    switch (role) {
      case EmployeeRole.STAFF:
        return 'Сотрудник';
      case EmployeeRole.MANAGER:
        return 'Менеджер';
      case EmployeeRole.ADMIN:
        return 'Админ';
      default:
        return role;
    }
  };

  if (showForm) {
    return (
      <div className="space-y-6">
        <EmployeeForm
          employee={selectedEmployee}
          onSuccess={handleFormSuccess}
          onCancel={handleFormCancel}
        />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold mb-1">Сотрудники</h1>
        <p className="text-sm text-slate-400">Управление командой и информацией о сотрудниках</p>
      </div>

      {error && (
        <div className="mb-6 p-4 bg-rose-500/10 border border-rose-500/20 text-rose-300 rounded-lg">
          {error}
        </div>
      )}

      {/* Filters and Action */}
      <div className="card mb-6">
        <div className="flex flex-col md:flex-row gap-4 items-end justify-between">
          <div className="flex gap-4 flex-1">
            {/* Status Filter */}
            <div className="flex-1">
              <label className="block text-sm font-medium text-slate-300 mb-2">
                Статус
              </label>
              <select
                value={statusFilter}
                onChange={(e) => setStatusFilter(e.target.value as EmployeeStatus | 'all')}
                className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-200 focus:outline-none focus:border-blue-500"
              >
                <option value="all">Все</option>
                <option value={EmployeeStatus.ACTIVE}>Активный</option>
                <option value={EmployeeStatus.INACTIVE}>Неактивный</option>
                <option value={EmployeeStatus.ON_LEAVE}>В отпуске</option>
              </select>
            </div>

            {/* Role Filter */}
            <div className="flex-1">
              <label className="block text-sm font-medium text-slate-300 mb-2">
                Роль
              </label>
              <select
                value={roleFilter}
                onChange={(e) => setRoleFilter(e.target.value as EmployeeRole | 'all')}
                className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-200 focus:outline-none focus:border-blue-500"
              >
                <option value="all">Все</option>
                <option value={EmployeeRole.STAFF}>Сотрудник</option>
                <option value={EmployeeRole.MANAGER}>Менеджер</option>
                <option value={EmployeeRole.ADMIN}>Админ</option>
              </select>
            </div>
          </div>

          <button
            onClick={handleCreateNew}
            className="px-4 py-2.5 bg-blue-600 text-white rounded-lg text-sm font-semibold hover:bg-blue-500 whitespace-nowrap transition-colors"
          >
            + Новый сотрудник
          </button>
        </div>
      </div>

      {/* Table */}
      <div className="card p-0 overflow-hidden">
        {loading ? (
          <div className="p-8 text-center text-slate-500">
            Загрузка сотрудников...
          </div>
        ) : employees.length === 0 ? (
          <div className="p-8 text-center text-slate-500">
            Нет сотрудников для отображения
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full">
              <thead className="bg-slate-800/60 border-b border-slate-800">
                <tr>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">
                    ФИО
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">
                    Email
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">
                    Должность
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">
                    Роль
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">
                    Статус
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">
                    Зарплата
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">
                    Дата найма
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">
                    Действия
                  </th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-800/60">
                {employees.map((employee) => (
                  <tr key={employee.id} className="hover:bg-slate-800/30 transition-colors">
                    <td className="px-6 py-4 text-sm text-slate-200 font-medium">
                      {employee.name}
                    </td>
                    <td className="px-6 py-4 text-sm text-slate-400">
                      {employee.email || '—'}
                    </td>
                    <td className="px-6 py-4 text-sm text-slate-400">
                      {employee.position || '—'}
                    </td>
                    <td className="px-6 py-4 text-sm">
                      <span className="px-3 py-1 bg-blue-500/15 text-blue-300 rounded-full text-xs font-medium">
                        {getRoleLabel(employee.role)}
                      </span>
                    </td>
                    <td className="px-6 py-4 text-sm">
                      <span className={`px-3 py-1 rounded-full text-xs font-medium ${getStatusBadgeColor(employee.status)}`}>
                        {getStatusLabel(employee.status)}
                      </span>
                    </td>
                    <td className="px-6 py-4 text-sm text-slate-100 font-medium">
                      {formatMoney(employee.defaultSalary, user?.base_currency_code || 'KZT', 0)}
                    </td>
                    <td className="px-6 py-4 text-sm text-slate-400">
                      {employee.hireDate
                        ? new Date(employee.hireDate).toLocaleDateString('ru-RU')
                        : '—'}
                    </td>
                    <td className="px-6 py-4 text-sm space-x-2">
                      <button
                        onClick={() => handleEdit(employee)}
                        className="px-3 py-1 bg-blue-500/15 text-blue-300 rounded hover:bg-blue-500/25 font-medium"
                      >
                        Редакт.
                      </button>
                      <button
                        onClick={() => setDeleteConfirm(employee.id)}
                        className="px-3 py-1 bg-rose-500/15 text-rose-300 rounded hover:bg-rose-500/25 font-medium"
                      >
                        Удалить
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {/* Delete Confirmation Modal */}
      {deleteConfirm !== null && (
        <div className="fixed inset-0 bg-slate-950/80 backdrop-blur-sm flex items-center justify-center z-50 p-4">
          <div className="card max-w-sm mx-auto">
            <h3 className="text-lg font-bold text-slate-100 mb-4">
              Удалить сотрудника?
            </h3>
            <p className="text-slate-400 mb-6">
              Это действие нельзя будет отменить.
            </p>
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
