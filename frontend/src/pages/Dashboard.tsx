import { useQuery } from '@tanstack/react-query'
import { dashboardApi } from '../api/dashboard'
import StatCard from '../components/StatCard'
import { TrendingUp, TrendingDown, DollarSign, BarChart3, Users, BadgeCheck, HandCoins, ReceiptText } from 'lucide-react'
import {
  BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer,
  PieChart, Pie, Cell, AreaChart, Area, Legend,
} from 'recharts'
import { useAuth } from '../context/AuthContext'
import { formatMoney } from '../utils/currency'

const PIE_COLORS = ['#2563eb', '#0891b2', '#059669', '#d97706', '#dc2626', '#db2777', '#6366f1', '#0ea5e9']

export default function Dashboard() {
  const { user } = useAuth()
  const fmt = (value: number) => formatMoney(value, user?.base_currency_code || 'KZT', 0)
  const { data: summary, error: summaryError, isLoading: summaryLoading } = useQuery({
    queryKey: ['summary'],
    queryFn: () => dashboardApi.summary().then(r => r.data),
    retry: 0,
  })

  const { data: breakdown = [], error: breakdownError, isLoading: breakdownLoading } = useQuery({
    queryKey: ['breakdown'],
    queryFn: () => dashboardApi.breakdown().then(r => r.data),
    retry: 0,
  })

  const { data: cashflow = [], error: cashflowError, isLoading: cashflowLoading } = useQuery({
    queryKey: ['cashflow'],
    queryFn: () => dashboardApi.cashflow({ granularity: 'week' }).then(r => r.data),
    retry: 0,
  })

	const { data: salesPerformance = [], error: salesError, isLoading: salesLoading } = useQuery({
		queryKey: ['sales-performance'],
		queryFn: () => dashboardApi.salesPerformance().then(r => r.data),
		retry: 0,
	})

  // Show loading state
	if (summaryLoading || breakdownLoading || cashflowLoading || salesLoading) {
    return (
      <div className="flex items-center justify-center min-h-screen">
        <div className="text-center">
          <div className="text-slate-400">Загружаем обзор...</div>
        </div>
      </div>
    )
  }

  // Show error if any API call fails
	if (summaryError || breakdownError || cashflowError || salesError) {
    return (
      <div className="space-y-6">
        <div>
          <h1 className="text-2xl font-bold">Обзор</h1>
          <p className="text-slate-400 text-sm mt-1">Сводка доходов и расходов</p>
        </div>
        <div className="p-4 rounded-lg bg-rose-500/10 border border-rose-500/20 text-rose-400 text-sm">
          <p className="font-medium">Не удалось загрузить данные</p>
          <p className="text-xs mt-1 text-rose-300">
			{summaryError?.message || breakdownError?.message || cashflowError?.message || salesError?.message || 'Неизвестная ошибка'}
          </p>
        </div>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold">Обзор</h1>
        <p className="text-slate-400 text-sm mt-1">Сводка доходов и расходов</p>
      </div>

      {/* KPI cards */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard
          label="Доходы"
          value={fmt(summary?.total_income ?? 0)}
          icon={TrendingUp}
          color="green"
        />
        <StatCard
          label="Расходы"
          value={fmt(summary?.total_expenses ?? 0)}
          icon={TrendingDown}
          color="red"
        />
        <StatCard
          label="Прибыль"
          value={fmt(summary?.profit ?? 0)}
          icon={DollarSign}
          color={(summary?.profit ?? 0) >= 0 ? 'blue' : 'red'}
        />
        <StatCard
          label="Период"
          value={summary?.period ?? '—'}
          icon={BarChart3}
          color="blue"
        />
      </div>

      <div>
        <h2 className="text-sm font-semibold text-slate-300 mb-3">Клиенты и продажи</h2>
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
          <StatCard label="Всего клиентов" value={summary?.total_clients ?? 0} icon={Users} color="blue" />
          <StatCard label="Завершённые продажи" value={summary?.completed_sales ?? 0} icon={BadgeCheck} color="green" />
          <StatCard label="Сумма продаж" value={fmt(summary?.sales_amount ?? 0)} icon={ReceiptText} color="blue" />
          <StatCard label="Получено от клиентов" value={fmt(summary?.client_revenue ?? 0)} icon={HandCoins} color="green" />
        </div>
      </div>

      {/* Charts row */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Cash Flow */}
        <div className="card lg:col-span-2">
          <h2 className="text-sm font-semibold text-slate-300 mb-4">Движение денег</h2>
          {cashflow.length === 0 ? (
            <div className="h-48 flex items-center justify-center text-slate-500 text-sm">
              Пока нет данных. Добавьте операции, чтобы увидеть график
            </div>
          ) : (
            <ResponsiveContainer width="100%" height={220}>
              <AreaChart data={cashflow}>
                <defs>
                  <linearGradient id="incomeGrad" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="5%" stopColor="#10b981" stopOpacity={0.3} />
                    <stop offset="95%" stopColor="#10b981" stopOpacity={0} />
                  </linearGradient>
                  <linearGradient id="expenseGrad" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="5%" stopColor="#f43f5e" stopOpacity={0.3} />
                    <stop offset="95%" stopColor="#f43f5e" stopOpacity={0} />
                  </linearGradient>
                </defs>
                <CartesianGrid strokeDasharray="3 3" stroke="#1e293b" />
                <XAxis dataKey="date" tick={{ fill: '#64748b', fontSize: 11 }} />
                <YAxis tick={{ fill: '#64748b', fontSize: 11 }} />
                <Tooltip
                  contentStyle={{ backgroundColor: '#0f172a', border: '1px solid #1e293b', borderRadius: 8 }}
                  labelStyle={{ color: '#94a3b8' }}
                />
                <Legend />
                <Area type="monotone" dataKey="income" name="Доходы" stroke="#10b981" fill="url(#incomeGrad)" strokeWidth={2} />
                <Area type="monotone" dataKey="expense" name="Расходы" stroke="#f43f5e" fill="url(#expenseGrad)" strokeWidth={2} />
              </AreaChart>
            </ResponsiveContainer>
          )}
        </div>

        {/* Category Pie */}
        <div className="card">
          <h2 className="text-sm font-semibold text-slate-300 mb-4">Расходы по категориям</h2>
          {breakdown.length === 0 ? (
            <div className="h-48 flex items-center justify-center text-slate-500 text-sm">
              Пока нет расходов
            </div>
          ) : (
            <>
              <ResponsiveContainer width="100%" height={160}>
                <PieChart>
                  <Pie
                    data={breakdown}
                    dataKey="amount"
                    nameKey="category"
                    cx="50%"
                    cy="50%"
                    outerRadius={70}
                    strokeWidth={0}
                  >
                    {breakdown.map((_, i) => (
                      <Cell key={i} fill={PIE_COLORS[i % PIE_COLORS.length]} />
                    ))}
                  </Pie>
                  <Tooltip
                    contentStyle={{ backgroundColor: '#0f172a', border: '1px solid #1e293b', borderRadius: 8 }}
                    formatter={(v) => [fmt(v as number), 'Сумма']}
                  />
                </PieChart>
              </ResponsiveContainer>
              <div className="mt-2 space-y-1.5">
                {breakdown.slice(0, 5).map((item, i) => (
                  <div key={item.category} className="flex items-center justify-between text-xs">
                    <div className="flex items-center gap-1.5">
                      <div
                        className="w-2.5 h-2.5 rounded-full"
                        style={{ backgroundColor: PIE_COLORS[i % PIE_COLORS.length] }}
                      />
                      <span className="text-slate-300">{item.category}</span>
                    </div>
                    <span className="text-slate-400">{item.percent.toFixed(1)}%</span>
                  </div>
                ))}
              </div>
            </>
          )}
        </div>
      </div>

		<div className="card p-0 overflow-hidden">
			<div className="px-6 py-5 border-b border-slate-800">
				<h2 className="text-sm font-semibold text-slate-200">Результаты менеджеров</h2>
				<p className="text-xs text-slate-500 mt-1">Продажи считаются по клиентам на завершённом этапе; доход — по внесённым оплатам</p>
			</div>
			{salesPerformance.length === 0 ? (
				<div className="p-8 text-center text-slate-500 text-sm">Пока нет назначенных менеджеров</div>
			) : (
				<div className="overflow-x-auto"><table className="w-full">
					<thead className="bg-slate-800/50"><tr>
						<th className="px-6 py-3 text-left text-xs font-semibold text-slate-400">Менеджер</th>
						<th className="px-6 py-3 text-right text-xs font-semibold text-slate-400">Клиенты</th>
						<th className="px-6 py-3 text-right text-xs font-semibold text-slate-400">Продажи</th>
						<th className="px-6 py-3 text-right text-xs font-semibold text-slate-400">Сумма продаж</th>
						<th className="px-6 py-3 text-right text-xs font-semibold text-slate-400">Получено</th>
					</tr></thead>
					<tbody className="divide-y divide-slate-800/60">{salesPerformance.map(item => (
						<tr key={item.manager_id} className="hover:bg-slate-800/30">
							<td className="px-6 py-4 text-sm font-medium text-slate-200">{item.manager_name}</td>
							<td className="px-6 py-4 text-sm text-right text-slate-300">{item.client_count}</td>
							<td className="px-6 py-4 text-sm text-right font-semibold text-emerald-300">{item.completed_sales}</td>
							<td className="px-6 py-4 text-sm text-right text-slate-300">{fmt(item.sales_amount)}</td>
							<td className="px-6 py-4 text-sm text-right font-medium text-emerald-300">{fmt(item.client_revenue)}</td>
						</tr>
					))}</tbody>
				</table></div>
			)}
		</div>

      {/* Monthly bar */}
      <div className="card">
        <h2 className="text-sm font-semibold text-slate-300 mb-4">Расходы по категориям</h2>
        {breakdown.length === 0 ? (
          <div className="h-32 flex items-center justify-center text-slate-500 text-sm">
            Пока нет данных по категориям
          </div>
        ) : (
          <ResponsiveContainer width="100%" height={200}>
            <BarChart data={breakdown}>
              <CartesianGrid strokeDasharray="3 3" stroke="#1e293b" />
              <XAxis dataKey="category" tick={{ fill: '#64748b', fontSize: 11 }} />
              <YAxis tick={{ fill: '#64748b', fontSize: 11 }} />
                  <Tooltip
                    contentStyle={{ backgroundColor: '#0f172a', border: '1px solid #1e293b', borderRadius: 8 }}
                    formatter={(v) => [fmt(v as number), 'Сумма']}
                  />
                  <Bar dataKey="amount" fill="#2563eb" radius={[4, 4, 0, 0]} />
            </BarChart>
          </ResponsiveContainer>
        )}
      </div>
    </div>
  )
}
