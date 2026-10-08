// src/components/PlanForm.tsx

import { useState, type ChangeEvent, type FormEvent } from 'react';
import { PlanType, type Plan, type CreatePlanRequest, type UpdatePlanRequest } from '../types/plan';
import { plansApi } from '../api/plansApi';
import { useAuth } from '../context/AuthContext';
import { currencySymbol } from '../utils/currency';

interface PlanFormProps {
  plan?: Plan;
  month?: Date;
  onSuccess?: () => void;
  onCancel?: () => void;
}

const INCOME_CATEGORIES = ['Первоначальная оплата клиента', 'Получено от клиентов', 'Оплата клиента', 'Продажи', 'Услуги'];
const EXPENSE_CATEGORIES = ['Офис', 'Аренда', 'Коммунальные услуги', 'Зарплата', 'Социальные отчисления', 'Оборудование', 'Маркетинг', 'Транспорт', 'Налоги', 'Прочее'];

export function PlanForm({ plan, month, onSuccess, onCancel }: PlanFormProps) {
  const { user } = useAuth();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [formData, setFormData] = useState<Partial<Plan>>(
    plan || {
      month: month || new Date(),
      type: PlanType.EXPENSE,
      category: '',
      planned_amount: 0,
      actual_amount: 0,
      comments: '',
    }
  );

  const handleChange = (e: ChangeEvent<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>) => {
    const { name, value } = e.target;

    setFormData((prev) => ({
      ...prev,
      [name]: name === 'planned_amount'
        ? parseFloat(value) || 0
        : value,
    }));
  };

  const handleDateChange = (value: string) => {
    setFormData((prev) => ({
      ...prev,
      month: value ? new Date(`${value}-01T00:00:00`) : new Date(),
    }));
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError(null);

    try {
      if (plan?.id) {
        const updateData: UpdatePlanRequest = {
          month: formData.month,
          type: formData.type as PlanType,
          category: formData.category,
          planned_amount: formData.planned_amount,
          comments: formData.comments,
        };
        await plansApi.updatePlan(plan.id, updateData);
      } else {
        const createData: CreatePlanRequest = {
          month: formData.month || new Date(),
          type: formData.type as PlanType,
          category: formData.category || '',
          planned_amount: formData.planned_amount || 0,
          comments: formData.comments,
        };
        await plansApi.createPlan(createData);
      }
      onSuccess?.();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'An error occurred');
    } finally {
      setLoading(false);
    }
  };

  return (
    <form onSubmit={handleSubmit} className="card space-y-6">
      <h2 className="text-xl font-semibold">
        {plan ? 'Редактировать план' : 'Добавить план'}
      </h2>

      {error && (
        <div className="p-4 bg-rose-500/10 border border-rose-500/20 text-rose-300 rounded-lg">
          {error}
        </div>
      )}

      {/* Month and Type */}
      <div>
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-1.5">
            Месяц *
          </label>
          <input
            type="month"
            value={
              formData.month
                ? `${new Date(formData.month).getFullYear()}-${String(new Date(formData.month).getMonth() + 1).padStart(2, '0')}`
                : ''
            }
            onChange={(e) => handleDateChange(e.target.value)}
            required
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 placeholder-slate-500 focus:outline-none focus:border-blue-500"
          />
        </div>
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-1.5">
            Тип *
          </label>
          <select
            name="type"
            value={formData.type || PlanType.EXPENSE}
            onChange={handleChange}
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 focus:outline-none focus:border-blue-500"
          >
            <option value={PlanType.INCOME}>Доход</option>
            <option value={PlanType.EXPENSE}>Расход</option>
          </select>
        </div>
      </div>

      {/* Category */}
      <div>
        <label className="block text-sm font-medium text-slate-300 mb-1.5">
          Категория или направление *
        </label>
        <input
          type="text"
          name="category"
          list="plan-categories"
          value={formData.category || ''}
          onChange={handleChange}
          placeholder="Например, Визы или Реклама"
          required
          className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 placeholder-slate-500 focus:outline-none focus:border-blue-500"
        />
        <datalist id="plan-categories">
          {(formData.type === PlanType.INCOME ? INCOME_CATEGORIES : EXPENSE_CATEGORIES).map((category) => (
            <option key={category} value={category} />
          ))}
        </datalist>
        <p className="mt-1 text-xs text-slate-500">Название должно совпадать с категорией операции для автоматической сверки.</p>
      </div>

      {/* Amounts */}
      <div>
        <div>
          <label className="block text-sm font-medium text-slate-300 mb-1.5">
            Плановая сумма ({currencySymbol(user?.base_currency_code || 'KZT')}) *
          </label>
          <input
            type="number"
            name="planned_amount"
            value={formData.planned_amount || 0}
            onChange={handleChange}
            step="0.01"
            required
            className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 placeholder-slate-500 focus:outline-none focus:border-blue-500"
          />
        </div>
      </div>

      <p className="text-sm text-slate-500">
        Факт рассчитывается автоматически по операциям с совпадающими типом и категорией.
      </p>

      {/* Comments */}
      <div>
        <label className="block text-sm font-medium text-slate-300 mb-1.5">
          Комментарий
        </label>
        <textarea
          name="comments"
          value={formData.comments || ''}
          onChange={handleChange}
          placeholder="Дополнительные заметки"
          rows={3}
          className="w-full px-3 py-2.5 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-100 placeholder-slate-500 focus:outline-none focus:border-blue-500"
        />
      </div>

      {/* Buttons */}
      <div className="flex gap-4 pt-6">
        <button
          type="submit"
          disabled={loading}
          className="flex-1 px-6 py-3 bg-blue-600 text-white rounded-lg font-medium hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          {loading ? 'Сохранение...' : plan ? 'Обновить' : 'Добавить в бюджет'}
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
