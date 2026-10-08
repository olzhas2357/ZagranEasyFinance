// src/pages/PlansPage.tsx

import { useState, useEffect, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import { PlanType, type Plan, type PlanSummary } from '../../types/plan';
import { plansApi } from '../../api/plansApi';
import { PlanForm } from '../../components/PlanForm';
import { getMonthClosureError, monthClosureApi } from '../../api/monthClosureApi';
import type { MonthReadiness } from '../../types/monthclosure';
import { useAuth } from '../../context/AuthContext';
import { formatMoney as formatCurrency } from '../../utils/currency';

export function PlansPage() {
  const { user } = useAuth();
  const navigate = useNavigate();
  const [plans, setPlans] = useState<Plan[]>([]);
  const [summary, setSummary] = useState<PlanSummary | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [showForm, setShowForm] = useState(false);
  const [selectedPlan, setSelectedPlan] = useState<Plan | undefined>(undefined);
  const [currentMonth, setCurrentMonth] = useState(new Date());
  const [deleteConfirm, setDeleteConfirm] = useState<number | null>(null);
  const [readiness, setReadiness] = useState<MonthReadiness | null>(null);
  const [showCloseDialog, setShowCloseDialog] = useState(false);
  const [closing, setClosing] = useState(false);
  const [closeNotes, setCloseNotes] = useState('');
  const [carryForward, setCarryForward] = useState(true);

  const formatMoney = (value: number) => formatCurrency(value, user?.base_currency_code || 'KZT', 0);

 const loadData = useCallback(async () => {
  setLoading(true);
  setError(null);
  try {
    const [plansData, summaryData] = await Promise.all([
      plansApi.getPlans(currentMonth),
      plansApi.getPlanSummary(currentMonth),
    ]);
    
    // ✅ Убедись что это всегда массив
    setPlans(Array.isArray(plansData) ? plansData : []);
    setSummary(
      summaryData
        ? {
            ...summaryData,
            categories: Array.isArray(summaryData.categories) ? summaryData.categories : [],
          }
        : null
    );
  } catch (err) {
    setError(err instanceof Error ? err.message : 'Failed to load data');
    setPlans([]);  // ✅ Установи пустой массив при ошибке
  } finally {
    setLoading(false);
  }
}, [currentMonth]);

  useEffect(() => {
    loadData();
  }, [loadData]);

  const handlePreviousMonth = () => {
    const prev = new Date(currentMonth);
    prev.setMonth(prev.getMonth() - 1);
    setCurrentMonth(prev);
  };

  const handleNextMonth = () => {
    const next = new Date(currentMonth);
    next.setMonth(next.getMonth() + 1);
    setCurrentMonth(next);
  };

  const handleAddPlan = () => {
    setSelectedPlan(undefined);
    setShowForm(true);
  };

  const handleEditPlan = (plan: Plan) => {
    setSelectedPlan(plan);
    setShowForm(true);
  };

  const handleFormSuccess = () => {
    setShowForm(false);
    setSelectedPlan(undefined);
    loadData();
  };

  const handleFormCancel = () => {
    setShowForm(false);
    setSelectedPlan(undefined);
  };

  const handleDeletePlan = async (id: number) => {
    try {
      await plansApi.deletePlan(id);
      setDeleteConfirm(null);
      loadData();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete plan');
    }
  };

  const selectedMonth = `${currentMonth.getFullYear()}-${String(currentMonth.getMonth() + 1).padStart(2, '0')}`;
  const selectedMonthEnd = `${selectedMonth}-${String(new Date(currentMonth.getFullYear(), currentMonth.getMonth() + 1, 0).getDate()).padStart(2, '0')}`;

  const handleOpenCloseDialog = async () => {
    setError(null);
    setClosing(true);
    try {
      const data = await monthClosureApi.getMonthReadiness(selectedMonth);
      setReadiness(data);
      setShowCloseDialog(true);
    } catch (err) {
      setError(getMonthClosureError(err, 'Не удалось проверить готовность месяца'));
    } finally {
      setClosing(false);
    }
  };

  const handleClosePeriod = async () => {
    setClosing(true);
    setError(null);
    try {
      await monthClosureApi.closePeriod({
        month: selectedMonth,
        notes: closeNotes,
        carry_forward: carryForward,
      });
      setShowCloseDialog(false);
      setCloseNotes('');
      await loadData();
    } catch (err) {
      setError(getMonthClosureError(err, 'Не удалось закрыть месяц'));
    } finally {
      setClosing(false);
    }
  };

  const incomePlans = Array.isArray(plans) 
    ? plans.filter((p) => p.type === PlanType.INCOME) 
    : [];
    
  const expensePlans = Array.isArray(plans) 
    ? plans.filter((p) => p.type === PlanType.EXPENSE) 
    : [];

  if (showForm) {
    return (
      <div className="space-y-6">
        <PlanForm
          plan={selectedPlan}
          month={currentMonth}
          onSuccess={handleFormSuccess}
          onCancel={handleFormCancel}
        />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div>
        <h1 className="text-2xl font-bold mb-1">План и контроль</h1>
        <p className="text-sm text-slate-400">Финансы компании на сегодня</p>
      </div>

      {error && (
        <div className="mb-6 p-4 bg-rose-500/10 border border-rose-500/20 text-rose-300 rounded-lg">
          {error}
        </div>
      )}

      {/* Month Navigation */}
      <div className="card mb-6 flex flex-wrap gap-4 items-center justify-between">
        <button
          onClick={handlePreviousMonth}
          className="px-3 py-2 text-sm font-medium text-slate-400 hover:text-slate-200"
        >
          ← Предыдущий месяц
        </button>
        <h2 className="text-lg font-semibold text-slate-100">
          {currentMonth.toLocaleDateString('ru-RU', { year: 'numeric', month: 'long' })}
        </h2>
        <button
          onClick={handleNextMonth}
          className="px-3 py-2 text-sm font-medium text-slate-400 hover:text-slate-200"
        >
          Следующий месяц →
        </button>
      </div>

      {/* Summary Cards */}
      {summary && (
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
          {/* Income */}
          <div className="card">
            <p className="text-sm text-slate-400 mb-2">Доход: план / факт</p>
            <p className="text-xl font-bold text-emerald-400">
              {formatMoney(summary.income_total)} / {formatMoney(summary.income_actual)}
            </p>
          </div>

          {/* Expense */}
          <div className="card">
            <p className="text-sm text-slate-400 mb-2">Расход: план / факт</p>
            <p className="text-xl font-bold text-rose-400">
              {formatMoney(summary.expense_total)} / {formatMoney(summary.expense_actual)}
            </p>
          </div>

          {/* Balance Planned */}
          <div className="card">
            <p className="text-sm text-slate-400 mb-2">Баланс: план / факт</p>
            <p
              className={`text-xl font-bold ${
                summary.balance_planned >= 0 ? 'text-emerald-400' : 'text-rose-400'
              }`}
            >
              {formatMoney(summary.balance_planned)} / {formatMoney(summary.balance_actual)}
            </p>
          </div>

          {/* Unreconciled operations */}
          <div
            className="card cursor-pointer hover:border-slate-600 transition-colors"
            onClick={() => navigate(`/transactions?date_from=${selectedMonth}-01&date_to=${selectedMonthEnd}`)}
            onKeyDown={(event) => event.key === 'Enter' && navigate(`/transactions?date_from=${selectedMonth}-01&date_to=${selectedMonthEnd}`)}
            role="button"
            tabIndex={0}
          >
            <p className="text-sm text-slate-400 mb-2">Операций без сверки</p>
            <p className={`text-2xl font-bold ${summary.unreconciled_count > 0 ? 'text-amber-300' : 'text-emerald-400'}`}>
              {summary.unreconciled_count}
            </p>
            {summary.unreconciled_count > 0 && (
              <p className="text-xs text-slate-500 mt-1">{formatMoney(summary.unreconciled_amount)}</p>
            )}
            <p className="text-xs text-blue-400 mt-2">Открыть операции месяца →</p>
          </div>
        </div>
      )}

      {/* Action Buttons */}
      <div className="card mb-6 flex flex-wrap gap-3">
        <button
          onClick={handleAddPlan}
          disabled={summary?.is_closed}
          className="px-4 py-2.5 bg-blue-600 text-white rounded-lg text-sm font-semibold hover:bg-blue-500 disabled:opacity-40"
        >
          + Бюджет
        </button>
        <button
          onClick={() => navigate('/documents')}
          className="px-4 py-2.5 bg-slate-800 text-slate-300 border border-slate-700 rounded-lg text-sm font-medium hover:bg-slate-700"
        >
          + Счёт или акт
        </button>
        <button
          onClick={handleOpenCloseDialog}
          disabled={closing || summary?.is_closed}
          className="px-4 py-2.5 bg-slate-800 text-slate-300 border border-slate-700 rounded-lg text-sm font-medium hover:bg-slate-700"
        >
          {summary?.is_closed ? 'Месяц закрыт' : closing ? 'Проверка...' : `Закрыть ${currentMonth.toLocaleDateString('ru-RU', { month: 'long' })}`}
        </button>
        <button
          onClick={() => navigate('/month-closure')}
          className="px-4 py-2.5 text-slate-400 rounded-lg text-sm font-medium hover:text-slate-200"
        >
          История закрытий
        </button>
      </div>

      {/* Plans Tables */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-6">
        {/* Income Plans */}
        <div className="card p-0 overflow-hidden">
          <div className="px-6 py-4 border-b border-slate-800">
            <h3 className="text-lg font-semibold text-emerald-300">Доход</h3>
          </div>
          {loading ? (
            <div className="p-6 text-center text-slate-500">Загрузка...</div>
          ) : incomePlans.length === 0 ? (
            <div className="p-6 text-center text-slate-500">Нет планов доходов</div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead className="bg-slate-800/60">
                  <tr>
                    <th className="px-6 py-3 text-left text-xs font-medium text-slate-400">Категория</th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-slate-400">План</th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-slate-400">Факт</th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-slate-400">Действия</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-800/60">
                  {incomePlans.map((plan) => (
                    <tr key={plan.id} className="hover:bg-slate-800/30 transition-colors">
                      <td className="px-6 py-3 text-slate-200 font-medium">{plan.category}</td>
                      <td className="px-6 py-3 text-slate-400">
                        {formatMoney(plan.planned_amount)}
                      </td>
                      <td className="px-6 py-3 text-slate-400">
                        {formatMoney(plan.actual_amount)}
                      </td>
                      <td className="px-6 py-3 space-x-2">
                        {summary?.is_closed ? <span className="text-xs text-slate-500">Период закрыт</span> : <>
                          <button
                            onClick={() => handleEditPlan(plan)}
                            className="text-sm px-2 py-1 bg-blue-500/15 text-blue-300 rounded hover:bg-blue-500/25"
                          >
                            Редакт.
                          </button>
                          <button
                            onClick={() => setDeleteConfirm(plan.id)}
                            className="text-sm px-2 py-1 bg-rose-500/15 text-rose-300 rounded hover:bg-rose-500/25"
                          >
                            Удалить
                          </button>
                        </>}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>

        {/* Expense Plans */}
        <div className="card p-0 overflow-hidden">
          <div className="px-6 py-4 border-b border-slate-800">
            <h3 className="text-lg font-semibold text-rose-300">Расход</h3>
          </div>
          {loading ? (
            <div className="p-6 text-center text-slate-500">Загрузка...</div>
          ) : expensePlans.length === 0 ? (
            <div className="p-6 text-center text-slate-500">Нет планов расходов</div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead className="bg-slate-800/60">
                  <tr>
                    <th className="px-6 py-3 text-left text-xs font-medium text-slate-400">Категория</th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-slate-400">План</th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-slate-400">Факт</th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-slate-400">Действия</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-800/60">
                  {expensePlans.map((plan) => (
                    <tr key={plan.id} className="hover:bg-slate-800/30 transition-colors">
                      <td className="px-6 py-3 text-slate-200 font-medium">{plan.category}</td>
                      <td className="px-6 py-3 text-slate-400">
                        {formatMoney(plan.planned_amount)}
                      </td>
                      <td className="px-6 py-3 text-slate-400">
                        {formatMoney(plan.actual_amount)}
                      </td>
                      <td className="px-6 py-3 space-x-2">
                        {summary?.is_closed ? <span className="text-xs text-slate-500">Период закрыт</span> : <>
                          <button
                            onClick={() => handleEditPlan(plan)}
                            className="text-sm px-2 py-1 bg-blue-500/15 text-blue-300 rounded hover:bg-blue-500/25"
                          >
                            Редакт.
                          </button>
                          <button
                            onClick={() => setDeleteConfirm(plan.id)}
                            className="text-sm px-2 py-1 bg-rose-500/15 text-rose-300 rounded hover:bg-rose-500/25"
                          >
                            Удалить
                          </button>
                        </>}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>

      {/* Delete Confirmation Modal */}
      {deleteConfirm !== null && (
        <div className="fixed inset-0 bg-slate-950/80 backdrop-blur-sm flex items-center justify-center z-50 p-4">
          <div className="card max-w-sm mx-auto">
            <h3 className="text-lg font-bold text-slate-100 mb-4">Удалить план?</h3>
            <p className="text-slate-400 mb-6">Это действие нельзя будет отменить.</p>
            <div className="flex gap-4 justify-end">
              <button
                onClick={() => setDeleteConfirm(null)}
                className="px-4 py-2 bg-slate-800 text-slate-300 border border-slate-700 rounded-lg font-medium hover:bg-slate-700"
              >
                Отмена
              </button>
              <button
                onClick={() => handleDeletePlan(deleteConfirm)}
                className="px-4 py-2 bg-rose-600 text-white rounded-lg font-medium hover:bg-rose-500"
              >
                Удалить
              </button>
            </div>
          </div>
        </div>
      )}

      {showCloseDialog && readiness && (
        <div className="fixed inset-0 bg-slate-950/80 backdrop-blur-sm flex items-center justify-center z-50 p-4">
          <div className="card w-full max-w-lg">
            <h3 className="text-lg font-bold text-slate-100 mb-1">
              Закрыть {currentMonth.toLocaleDateString('ru-RU', { year: 'numeric', month: 'long' })}?
            </h3>
            <p className="text-sm text-slate-400 mb-5">После закрытия планы и операции этого периода нельзя будет изменить.</p>

            <div className="space-y-2 mb-5">
              {[
                ['Зарплаты рассчитаны', readiness.missing_salaries === 0, readiness.missing_salaries],
                ['Зарплаты оплачены', readiness.unpaid_salaries === 0, readiness.unpaid_salaries],
                ['Все операции сверены с бюджетом', readiness.unreconciled_count === 0, readiness.unreconciled_count],
                ['Документы завершены', readiness.pending_documents === 0, readiness.pending_documents],
              ].map(([label, ok, count]) => (
                <div key={String(label)} className="flex items-center justify-between rounded-lg bg-slate-800/60 px-3 py-2">
                  <span className="text-sm text-slate-300">{ok ? '✓' : '!'} {label}</span>
                  <span className={`text-sm font-semibold ${ok ? 'text-emerald-300' : 'text-amber-300'}`}>
                    {ok ? 'Готово' : `${count} шт.`}
                  </span>
                </div>
              ))}
            </div>

            <label className="flex items-center gap-3 text-sm text-slate-300 mb-4">
              <input type="checkbox" checked={carryForward} onChange={(e) => setCarryForward(e.target.checked)} />
              Перенести фактические суммы как план следующего месяца
            </label>
            <textarea
              value={closeNotes}
              onChange={(e) => setCloseNotes(e.target.value)}
              placeholder="Комментарий к закрытию (необязательно)"
              rows={3}
              className="w-full px-3 py-2.5 mb-5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 focus:outline-none focus:border-blue-500"
            />

            {!readiness.can_close && (
              <p className="text-sm text-amber-300 mb-4">Сначала устраните пункты, отмеченные предупреждением.</p>
            )}
            <div className="flex gap-3 justify-end">
              <button onClick={() => setShowCloseDialog(false)} className="px-4 py-2 bg-slate-800 text-slate-300 border border-slate-700 rounded-lg">
                Отмена
              </button>
              <button
                onClick={handleClosePeriod}
                disabled={!readiness.can_close || closing}
                className="px-4 py-2 bg-emerald-600 text-white rounded-lg font-medium disabled:opacity-40"
              >
                {closing ? 'Закрытие...' : 'Подтвердить закрытие'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
