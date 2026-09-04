// src/pages/PlansPage.tsx

import { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { PlanType, type Plan, type PlanSummary } from '../../types/plan';
import { plansApi } from '../../api/plansApi';
import { PlanForm } from '../../components/PlanForm';

export function PlansPage() {
  const navigate = useNavigate();
  const [plans, setPlans] = useState<Plan[]>([]);
  const [summary, setSummary] = useState<PlanSummary | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [showForm, setShowForm] = useState(false);
  const [selectedPlan, setSelectedPlan] = useState<Plan | undefined>(undefined);
  const [currentMonth, setCurrentMonth] = useState(new Date());
  const [deleteConfirm, setDeleteConfirm] = useState<number | null>(null);

  const formatMoney = (value: number) =>
    new Intl.NumberFormat('ru-KZ', { style: 'currency', currency: 'KZT', maximumFractionDigits: 0 }).format(value);

 const loadData = async () => {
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
};

  useEffect(() => {
    loadData();
  }, [currentMonth]);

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
              {formatMoney(summary.income_total)} / {formatMoney(summary.categories.filter((c) => c.type === PlanType.INCOME).reduce((total, c) => total + c.actual_amount, 0))}
            </p>
          </div>

          {/* Expense */}
          <div className="card">
            <p className="text-sm text-slate-400 mb-2">Расход: план / факт</p>
            <p className="text-xl font-bold text-rose-400">
              {formatMoney(summary.expense_total)} / {formatMoney(summary.categories.filter((c) => c.type === PlanType.EXPENSE).reduce((total, c) => total + c.actual_amount, 0))}
            </p>
          </div>

          {/* Balance Planned */}
          <div className="card">
            <p className="text-sm text-slate-400 mb-2">Баланс плановый</p>
            <p
              className={`text-2xl font-bold ${
                summary.balance_planned >= 0 ? 'text-emerald-400' : 'text-rose-400'
              }`}
            >
              {formatMoney(summary.balance_planned)}
            </p>
          </div>

          {/* Balance Actual */}
          <div className="card">
            <p className="text-sm text-slate-400 mb-2">Операций без сверки</p>
            <p className="text-2xl font-bold text-slate-100">0</p>
          </div>
        </div>
      )}

      {/* Action Buttons */}
      <div className="card mb-6 flex flex-wrap gap-3">
        <button
          onClick={handleAddPlan}
          className="px-4 py-2.5 bg-blue-600 text-white rounded-lg text-sm font-semibold hover:bg-blue-500"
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
          onClick={() => navigate('/month-closure')}
          className="px-4 py-2.5 bg-slate-800 text-slate-300 border border-slate-700 rounded-lg text-sm font-medium hover:bg-slate-700"
        >
          Закрыть месяц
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
    </div>
  );
}
