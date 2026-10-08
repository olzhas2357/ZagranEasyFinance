import { useCallback, useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { MonthClosureStatus, type MonthClosureFilter, type MonthClosureResponse } from '../../types/monthclosure';
import { monthClosureApi } from '../../api/monthClosureApi';
import { useAuth } from '../../context/AuthContext';
import { formatMoney as formatCurrency } from '../../utils/currency';

export function MonthClosurePage() {
  const { user } = useAuth();
  const navigate = useNavigate();
  const [closures, setClosures] = useState<MonthClosureResponse[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [statusFilter, setStatusFilter] = useState<MonthClosureStatus | 'all'>('all');
  const [yearFilter, setYearFilter] = useState<number | 'all'>('all');

  const loadClosures = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const filter: MonthClosureFilter = {};
      if (statusFilter !== 'all') filter.status = statusFilter;
      if (yearFilter !== 'all') filter.year = yearFilter;
      const data = await monthClosureApi.getMonthClosures(filter);
      setClosures(Array.isArray(data) ? data : []);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Не удалось загрузить историю закрытий');
    } finally {
      setLoading(false);
    }
  }, [statusFilter, yearFilter]);

  useEffect(() => {
    loadClosures();
  }, [loadClosures]);

  const formatMoney = (value: number) => formatCurrency(value, user?.base_currency_code || 'KZT', 0);

  const formatMonth = (month: string) =>
    new Date(`${month}-01T00:00:00`).toLocaleDateString('ru-RU', { year: 'numeric', month: 'long' });

  const formatDate = (value?: string) =>
    value ? new Date(value).toLocaleString('ru-RU', { dateStyle: 'medium', timeStyle: 'short' }) : '—';

  const statusLabel = (status: MonthClosureStatus) => {
    if (status === MonthClosureStatus.CLOSED) return 'Закрыто';
    if (status === MonthClosureStatus.PENDING) return 'На рассмотрении';
    return 'Черновик';
  };

  const inputClass = 'w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-200';

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
        <div>
          <h1 className="text-2xl font-bold mb-1">История закрытий</h1>
          <p className="text-sm text-slate-400">Зафиксированные финансовые результаты по месяцам</p>
        </div>
        <button onClick={() => navigate('/plans')} className="px-4 py-2.5 bg-blue-600 text-white rounded-lg text-sm font-semibold hover:bg-blue-500">
          Перейти к плану и контролю
        </button>
      </div>

      {error && <div className="p-4 bg-rose-500/10 border border-rose-500/20 text-rose-300 rounded-lg">{error}</div>}

      <div className="card grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-2">Статус</label>
          <select value={statusFilter} onChange={(e) => setStatusFilter(e.target.value as MonthClosureStatus | 'all')} className={inputClass}>
            <option value="all">Все</option>
            <option value={MonthClosureStatus.CLOSED}>Закрыто</option>
            <option value={MonthClosureStatus.DRAFT}>Черновик</option>
            <option value={MonthClosureStatus.PENDING}>На рассмотрении</option>
          </select>
        </div>
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-2">Год</label>
          <select value={yearFilter} onChange={(e) => setYearFilter(e.target.value === 'all' ? 'all' : Number(e.target.value))} className={inputClass}>
            <option value="all">Все годы</option>
            {[0, 1, 2, 3].map((offset) => {
              const year = new Date().getFullYear() - offset;
              return <option key={year} value={year}>{year}</option>;
            })}
          </select>
        </div>
      </div>

      <div className="card p-0 overflow-hidden">
        {loading ? (
          <div className="p-8 text-center text-slate-500">Загрузка истории...</div>
        ) : closures.length === 0 ? (
          <div className="p-10 text-center">
            <p className="text-slate-300 font-medium">Закрытых периодов пока нет</p>
            <p className="text-sm text-slate-500 mt-1">Закройте готовый месяц на странице «План и контроль».</p>
          </div>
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
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Дата закрытия</th>
                  <th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Комментарий</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-800/60">
                {closures.map((closure) => (
                  <tr key={closure.id} className="hover:bg-slate-800/30">
                    <td className="px-6 py-4 text-slate-100 font-medium capitalize">{formatMonth(closure.month)}</td>
                    <td className="px-6 py-4 text-emerald-300">{formatMoney(closure.total_income)}</td>
                    <td className="px-6 py-4 text-rose-300">{formatMoney(closure.total_expense)}</td>
                    <td className={`px-6 py-4 font-semibold ${closure.net_result >= 0 ? 'text-emerald-300' : 'text-rose-300'}`}>{formatMoney(closure.net_result)}</td>
                    <td className="px-6 py-4">
                      <span className={`px-3 py-1 rounded-full text-xs font-medium ${closure.status === MonthClosureStatus.CLOSED ? 'bg-emerald-500/15 text-emerald-300' : 'bg-slate-700/60 text-slate-300'}`}>
                        {statusLabel(closure.status)}
                      </span>
                    </td>
                    <td className="px-6 py-4 text-slate-400">{formatDate(closure.closed_at)}</td>
                    <td className="px-6 py-4 text-slate-400 max-w-xs truncate">{closure.notes || '—'}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  );
}
