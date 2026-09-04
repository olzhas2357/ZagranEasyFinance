// src/pages/MonthClosurePage.tsx

import { useState, useEffect } from 'react';
import { MonthClosureStatus, type MonthClosureResponse, type MonthClosureFilter } from '../../types/monthclosure';
import { monthClosureApi } from '../../api/monthClosureApi';

export function MonthClosurePage() {
  const [monthClosures, setMonthClosures] = useState<MonthClosureResponse[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [showForm, setShowForm] = useState(false);
  const [statusFilter, setStatusFilter] = useState<MonthClosureStatus | 'all'>('all');
  const [yearFilter, setYearFilter] = useState<number | 'all'>('all');
  const [closeConfirm, setCloseConfirm] = useState<number | null>(null);
  const [deleteConfirm, setDeleteConfirm] = useState<number | null>(null);
  const [closeNotes, setCloseNotes] = useState('');
  const [newMonth, setNewMonth] = useState('');
  const [newYear, setNewYear] = useState(new Date().getFullYear());
  const [newNotes, setNewNotes] = useState('');

  const loadMonthClosures = async () => {
    setLoading(true);
    setError(null);
    try {
      const filter: MonthClosureFilter = {};
      if (statusFilter !== 'all') filter.status = statusFilter;
      if (yearFilter !== 'all') filter.year = yearFilter;
      const data = await monthClosureApi.getMonthClosures(filter);
      setMonthClosures(Array.isArray(data) ? data : []);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load month closures');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadMonthClosures();
  }, [statusFilter, yearFilter]);

  const handleCreateNew = async () => {
    if (!newMonth || newYear <= 0) {
      setError('Please fill in all required fields');
      return;
    }

    setLoading(true);
    setError(null);
    try {
      await monthClosureApi.createMonthClosure({
        month: newMonth,
        year: newYear,
        notes: newNotes,
      });
      setShowForm(false);
      setNewMonth('');
      setNewYear(new Date().getFullYear());
      setNewNotes('');
      loadMonthClosures();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create month closure');
    } finally {
      setLoading(false);
    }
  };

  const handleCloseMonth = async (id: number) => {
    setLoading(true);
    setError(null);
    try {
      await monthClosureApi.closeMonth(id, { notes: closeNotes });
      setCloseConfirm(null);
      setCloseNotes('');
      loadMonthClosures();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to close month');
    } finally {
      setLoading(false);
    }
  };

  const handleDelete = async (id: number) => {
    try {
      await monthClosureApi.deleteMonthClosure(id);
      setDeleteConfirm(null);
      loadMonthClosures();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete month closure');
    }
  };

  const getStatusLabel = (status: MonthClosureStatus): string => {
    switch (status) {
      case MonthClosureStatus.DRAFT:
        return 'Черновик';
      case MonthClosureStatus.PENDING:
        return 'На рассмотрении';
      case MonthClosureStatus.CLOSED:
        return 'Закрыто';
      default:
        return status;
    }
  };

  const getStatusColor = (status: MonthClosureStatus): string => {
    switch (status) {
      case MonthClosureStatus.DRAFT:
        return 'bg-slate-700/60 text-slate-300';
      case MonthClosureStatus.PENDING:
        return 'bg-amber-500/15 text-amber-300';
      case MonthClosureStatus.CLOSED:
        return 'bg-emerald-500/15 text-emerald-300';
      default:
        return 'bg-slate-700/60 text-slate-300';
    }
  };

  const formatDate = (dateStr?: string): string => {
    if (!dateStr) return '—';
    return new Date(dateStr).toLocaleDateString('ru-RU', {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
    });
  };

  const formatMoney = (value: number) =>
    new Intl.NumberFormat('ru-KZ', { style: 'currency', currency: 'KZT', maximumFractionDigits: 0 }).format(value);

  const inputClass =
    'w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-200 focus:outline-none focus:border-blue-500';
  const labelClass = 'block text-sm font-medium text-slate-300 mb-2';

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold mb-1">Закрытие месяца</h1>
        <p className="text-sm text-slate-400">Управление закрытием финансовых периодов</p>
      </div>

      {error && (
        <div className="p-4 bg-rose-500/10 border border-rose-500/20 text-rose-300 rounded-lg">
          {error}
        </div>
      )}

      {/* Create Form */}
      {showForm && (
        <div className="card">
          <h2 className="text-lg font-semibold text-slate-100 mb-4">Создать закрытие месяца</h2>
          <div className="space-y-4">
            <div className="grid grid-cols-2 gap-4">
              <div>
                <label className={labelClass}>Месяц (YYYY-MM) *</label>
                <input
                  type="text"
                  value={newMonth}
                  onChange={(e) => setNewMonth(e.target.value)}
                  placeholder="2026-09"
                  className={inputClass}
                />
              </div>
              <div>
                <label className={labelClass}>Год *</label>
                <input
                  type="number"
                  value={newYear}
                  onChange={(e) => setNewYear(parseInt(e.target.value))}
                  className={inputClass}
                />
              </div>
            </div>
            <div>
              <label className={labelClass}>Примечания</label>
              <textarea
                value={newNotes}
                onChange={(e) => setNewNotes(e.target.value)}
                className={`${inputClass} resize-none`}
                rows={3}
                placeholder="Дополнительная информация"
              />
            </div>
            <div className="flex gap-4 justify-end pt-2">
              <button
                onClick={() => setShowForm(false)}
                className="px-4 py-2 bg-slate-800 text-slate-300 border border-slate-700 rounded-lg font-medium hover:bg-slate-700"
                disabled={loading}
              >
                Отмена
              </button>
              <button
                onClick={handleCreateNew}
                className="px-4 py-2 bg-blue-600 text-white rounded-lg font-semibold hover:bg-blue-500 disabled:opacity-50"
                disabled={loading}
              >
                {loading ? 'Сохранение...' : 'Создать'}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Filters and Action */}
      <div className="card flex flex-col md:flex-row gap-4 items-end justify-between">
        <div className="flex gap-4 flex-1">
          <div className="flex-1">
            <label className={labelClass}>Статус</label>
            <select
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value as MonthClosureStatus | 'all')}
              className={inputClass}
            >
              <option value="all">Все</option>
              <option value={MonthClosureStatus.DRAFT}>Черновик</option>
              <option value={MonthClosureStatus.PENDING}>На рассмотрении</option>
              <option value={MonthClosureStatus.CLOSED}>Закрыто</option>
            </select>
          </div>

          <div className="flex-1">
            <label className={labelClass}>Год</label>
            <select
              value={yearFilter}
              onChange={(e) => setYearFilter(e.target.value === 'all' ? 'all' : parseInt(e.target.value))}
              className={inputClass}
            >
              <option value="all">Все годы</option>
              <option value={new Date().getFullYear()}>{new Date().getFullYear()}</option>
              <option value={new Date().getFullYear() - 1}>{new Date().getFullYear() - 1}</option>
              <option value={new Date().getFullYear() - 2}>{new Date().getFullYear() - 2}</option>
            </select>
          </div>
        </div>

        <button
          onClick={() => setShowForm(true)}
          className="px-4 py-2.5 bg-blue-600 text-white rounded-lg text-sm font-semibold hover:bg-blue-500 whitespace-nowrap"
        >
          + Новое закрытие
        </button>
      </div>

      {/* Month Closures Table */}
      <div className="card p-0 overflow-hidden">
        {loading ? (
          <div className="p-8 text-center text-slate-500">Загрузка данных...</div>
        ) : monthClosures.length === 0 ? (
          <div className="p-8 text-center text-slate-500">Нет закрытий для отображения</div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead className="bg-slate-800/60 border-b border-slate-800">
                <tr>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Период</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Доход</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Расход</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Результат</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Статус</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Закрыто</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Действия</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-800/60">
                {monthClosures.map((mc) => (
                  <tr key={mc.id} className="hover:bg-slate-800/30 transition-colors">
                    <td className="px-6 py-3 text-slate-200 font-medium">
                      {mc.month} / {mc.year}
                    </td>
                    <td className="px-6 py-3 text-slate-200 font-medium">{formatMoney(mc.total_income)}</td>
                    <td className="px-6 py-3 text-slate-200 font-medium">{formatMoney(mc.total_expense)}</td>
                    <td className={`px-6 py-3 font-medium ${mc.net_result >= 0 ? 'text-emerald-400' : 'text-rose-400'}`}>
                      {formatMoney(mc.net_result)}
                    </td>
                    <td className="px-6 py-3">
                      <span className={`px-3 py-1 rounded-full text-xs font-medium ${getStatusColor(mc.status)}`}>
                        {getStatusLabel(mc.status)}
                      </span>
                    </td>
                    <td className="px-6 py-3 text-slate-400">{formatDate(mc.closed_at)}</td>
                    <td className="px-6 py-3 space-x-2">
                      {mc.status === MonthClosureStatus.DRAFT && (
                        <button
                          onClick={() => setCloseConfirm(mc.id)}
                          className="text-sm px-2 py-1 bg-emerald-500/15 text-emerald-300 rounded hover:bg-emerald-500/25"
                        >
                          Закрыть
                        </button>
                      )}
                      {mc.status === MonthClosureStatus.DRAFT && (
                        <button
                          onClick={() => setDeleteConfirm(mc.id)}
                          className="text-sm px-2 py-1 bg-rose-500/15 text-rose-300 rounded hover:bg-rose-500/25"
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

      {/* Close Month Confirmation Modal */}
      {closeConfirm !== null && (
        <div className="fixed inset-0 bg-slate-950/80 backdrop-blur-sm flex items-center justify-center z-50 p-4">
          <div className="card max-w-sm mx-auto">
            <h3 className="text-lg font-bold text-slate-100 mb-4">Закрыть месяц?</h3>
            <p className="text-slate-400 mb-4">
              План и факт за месяц будут заблокированы для изменений, а факт перенесётся планом на следующий месяц.
            </p>
            <textarea
              value={closeNotes}
              onChange={(e) => setCloseNotes(e.target.value)}
              placeholder="Примечания (опционально)"
              className={`${inputClass} resize-none mb-4`}
              rows={3}
            />
            <div className="flex gap-4 justify-end">
              <button
                onClick={() => {
                  setCloseConfirm(null);
                  setCloseNotes('');
                }}
                className="px-4 py-2 bg-slate-800 text-slate-300 border border-slate-700 rounded-lg font-medium hover:bg-slate-700"
              >
                Отмена
              </button>
              <button
                onClick={() => handleCloseMonth(closeConfirm)}
                className="px-4 py-2 bg-emerald-600 text-white rounded-lg font-medium hover:bg-emerald-500"
              >
                Закрыть месяц
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Delete Confirmation Modal */}
      {deleteConfirm !== null && (
        <div className="fixed inset-0 bg-slate-950/80 backdrop-blur-sm flex items-center justify-center z-50 p-4">
          <div className="card max-w-sm mx-auto">
            <h3 className="text-lg font-bold text-slate-100 mb-4">Удалить закрытие месяца?</h3>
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
