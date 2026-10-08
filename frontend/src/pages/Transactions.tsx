import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { transactionsApi, type Transaction } from '../api/transactions'
import CategoryBadge from '../components/CategoryBadge'
import { Plus, Trash2, Pencil, Loader2, ChevronLeft, ChevronRight } from 'lucide-react'
import { format } from 'date-fns'
import { clientsApi } from '../api/clientsApi'
import { useAuth } from '../context/AuthContext'
import { useSearchParams } from 'react-router-dom'
import { formatMoney } from '../utils/currency'

const CATEGORIES = ['Первоначальная оплата клиента', 'Получено от клиентов', 'Оплата клиента', 'Продажи', 'Услуги', 'Офис', 'Аренда', 'Коммунальные услуги', 'Зарплата', 'Оборудование', 'Маркетинг', 'Транспорт', 'Налоги', 'Прочее']

interface TxFormData {
  amount: string
  currency_code: 'KZT' | 'KGS' | 'USD'
  exchange_rate: string
  type: 'income' | 'expense'
  category: string
  description: string
  date: string
	client_id: string
}

const emptyForm = (baseCurrency: 'KZT' | 'KGS' = 'KZT'): TxFormData => ({
  amount: '',
  currency_code: baseCurrency,
  exchange_rate: '1',
  type: 'expense',
  category: 'Прочее',
  description: '',
  date: new Date().toISOString().slice(0, 10),
	client_id: '',
})

export default function Transactions() {
  const [searchParams] = useSearchParams()
  const { user } = useAuth()
  const isManager = user?.role === 'manager'
  const qc = useQueryClient()
  const [page, setPage] = useState(1)
  const [filter, setFilter] = useState(() => ({
    type: searchParams.get('type') || '',
    category: searchParams.get('category') || '',
    date_from: searchParams.get('date_from') || '',
    date_to: searchParams.get('date_to') || '',
  }))
  const [showModal, setShowModal] = useState(false)
  const [editTx, setEditTx] = useState<Transaction | null>(null)
  const [form, setForm] = useState<TxFormData>(() => emptyForm(user?.base_currency_code))
	const { data: clients = [] } = useQuery({
		queryKey: ['clients', 'transaction-payment'],
		queryFn: () => clientsApi.getClients(),
		staleTime: 30_000,
		enabled: !isManager,
	})

  const refreshDashboard = () => {
    qc.invalidateQueries({ queryKey: ['summary'] })
    qc.invalidateQueries({ queryKey: ['breakdown'] })
    qc.invalidateQueries({ queryKey: ['cashflow'] })
		qc.invalidateQueries({ queryKey: ['sales-performance'] })
  }

  const { data, isLoading } = useQuery({
    queryKey: ['transactions', page, filter],
    queryFn: () => transactionsApi.list({ page, page_size: 20, ...filter }).then(r => r.data),
  })

  const createMutation = useMutation({
    mutationFn: (d: TxFormData) => transactionsApi.create({
	      amount: parseFloat(d.amount),
	      currency_code: d.currency_code,
	      exchange_rate: d.currency_code === user?.base_currency_code ? undefined : parseFloat(d.exchange_rate),
      type: d.type,
      category: d.category,
      description: d.description,
      date: d.date,
		client_id: d.client_id ? Number(d.client_id) : undefined,
    }),
    onSuccess: () => { qc.invalidateQueries({ queryKey: ['transactions'] }); refreshDashboard(); closeModal() },
  })

  const updateMutation = useMutation({
    mutationFn: ({ id, d }: { id: number; d: TxFormData }) => transactionsApi.update(id, {
	      amount: parseFloat(d.amount),
	      currency_code: d.currency_code,
	      exchange_rate: d.currency_code === user?.base_currency_code ? undefined : parseFloat(d.exchange_rate),
      type: d.type,
      category: d.category,
      description: d.description,
      date: d.date,
		client_id: d.client_id ? Number(d.client_id) : 0,
    }),
    onSuccess: () => { qc.invalidateQueries({ queryKey: ['transactions'] }); refreshDashboard(); closeModal() },
  })

  const deleteMutation = useMutation({
    mutationFn: transactionsApi.delete,
    onSuccess: () => { qc.invalidateQueries({ queryKey: ['transactions'] }); refreshDashboard() },
  })

  const openCreate = () => { setEditTx(null); setForm(emptyForm(user?.base_currency_code)); setShowModal(true) }
  const openEdit = (tx: Transaction) => {
    setEditTx(tx)
    setForm({
	      amount: tx.amount.toString(),
	      currency_code: tx.currency_code,
	      exchange_rate: tx.exchange_rate.toString(),
      type: tx.type,
      category: tx.category,
      description: tx.description,
      date: tx.date.slice(0, 10),
		client_id: tx.client_id?.toString() || '',
    })
    setShowModal(true)
  }
  const closeModal = () => { setShowModal(false); setEditTx(null) }

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    if (editTx) {
      updateMutation.mutate({ id: editTx.id, d: form })
    } else {
      createMutation.mutate(form)
    }
  }

  const transactions = data?.data ?? []
  const total = data?.total ?? 0
  const pageSize = 20
  const totalPages = Math.max(1, Math.ceil(total / pageSize))

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold">Операции</h1>
          <p className="text-slate-400 text-sm mt-1">{isManager ? 'Оплаты закреплённых за вами клиентов' : `Всего записей: ${total}`}</p>
        </div>
        {!isManager && <button
          onClick={openCreate}
          className="flex items-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-500 rounded-lg text-sm font-medium transition-colors"
        >
          <Plus size={16} /> Добавить операцию
        </button>}
      </div>

      {/* Filters */}
      <div className="card flex flex-wrap gap-3">
        <select
          value={filter.type}
          onChange={e => setFilter(f => ({ ...f, type: e.target.value }))}
          className="px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-200"
        >
          <option value="">Все типы</option>
          <option value="income">Доход</option>
          <option value="expense">Расход</option>
        </select>

        <select
          value={filter.category}
          onChange={e => setFilter(f => ({ ...f, category: e.target.value }))}
          className="px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-200"
        >
          <option value="">Все категории</option>
          {CATEGORIES.map(c => <option key={c}>{c}</option>)}
        </select>

        <input
          type="date"
          value={filter.date_from}
          onChange={e => setFilter(f => ({ ...f, date_from: e.target.value }))}
          className="px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-200"
          placeholder="From"
        />
        <input
          type="date"
          value={filter.date_to}
          onChange={e => setFilter(f => ({ ...f, date_to: e.target.value }))}
          className="px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg text-sm text-slate-200"
          placeholder="To"
        />
        <button
          onClick={() => setFilter({ type: '', category: '', date_from: '', date_to: '' })}
          className="px-3 py-2 bg-slate-800 hover:bg-slate-700 border border-slate-700 rounded-lg text-sm text-slate-400 transition-colors"
        >
          Сбросить
        </button>
      </div>

      {/* Table */}
      <div className="card p-0 overflow-hidden">
        {isLoading ? (
          <div className="flex items-center justify-center h-40">
            <Loader2 className="animate-spin text-blue-400" />
          </div>
        ) : transactions.length === 0 ? (
          <div className="text-center py-16 text-slate-500">
            <p className="text-lg">Операций пока нет</p>
            <p className="text-sm mt-1">Добавьте первый доход или расход</p>
          </div>
        ) : (
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b border-slate-800 text-slate-400 text-xs uppercase tracking-wide">
                <th className="px-6 py-3 text-left">Дата</th>
                <th className="px-6 py-3 text-left">Описание</th>
                <th className="px-6 py-3 text-left">Категория</th>
				<th className="px-6 py-3 text-left">Клиент</th>
                <th className="px-6 py-3 text-left">Тип</th>
                <th className="px-6 py-3 text-right">Сумма</th>
                <th className="px-6 py-3 text-left">Источник</th>
                {!isManager && <th className="px-6 py-3 text-right">Действия</th>}
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/50">
              {transactions.map(tx => (
                <tr key={tx.id} className="hover:bg-slate-800/30 transition-colors">
                  <td className="px-6 py-3.5 text-slate-400">
                    {format(new Date(tx.date), 'dd.MM.yyyy')}
                  </td>
                  <td className="px-6 py-3.5 text-slate-200 max-w-xs truncate">{tx.description}</td>
                  {!isManager && <td className="px-6 py-3.5">
                    <CategoryBadge category={tx.category} />
                  </td>}
				  <td className="px-6 py-3.5 text-slate-300">{tx.client_name || '—'}</td>
                  <td className="px-6 py-3.5">
                    <span className={`text-xs font-medium px-2 py-0.5 rounded-full ${
                      tx.type === 'income'
                        ? 'bg-emerald-500/20 text-emerald-300'
                        : 'bg-rose-500/20 text-rose-300'
                    }`}>
                      {tx.type === 'income' ? 'Доход' : 'Расход'}
                    </span>
                  </td>
                  <td className={`px-6 py-3.5 text-right font-medium ${
                    tx.type === 'income' ? 'text-emerald-400' : 'text-rose-400'
                  }`}>
	                    <div>{tx.type === 'income' ? '+' : '-'}{formatMoney(tx.amount, tx.currency_code)}</div>
	                    {tx.currency_code !== tx.base_currency_code && <div className="text-xs text-slate-500">{formatMoney(tx.amount_base, tx.base_currency_code)} · курс {tx.exchange_rate}</div>}
                  </td>
                  <td className="px-6 py-3.5 text-slate-500 text-xs">Вручную</td>
                  <td className="px-6 py-3.5">
                    <div className="flex items-center justify-end gap-2">
                      <button
                        onClick={() => openEdit(tx)}
                        className="p-1.5 hover:bg-slate-700 rounded text-slate-400 hover:text-slate-200 transition-colors"
                      >
                        <Pencil size={14} />
                      </button>
                      <button
                        onClick={() => deleteMutation.mutate(tx.id)}
                        className="p-1.5 hover:bg-rose-500/20 rounded text-slate-400 hover:text-rose-400 transition-colors"
                      >
                        <Trash2 size={14} />
                      </button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      {/* Pagination */}
      {totalPages > 1 && (
        <div className="flex items-center justify-center gap-3">
          <button
            onClick={() => setPage(p => Math.max(1, p - 1))}
            disabled={page === 1}
            className="p-2 rounded-lg bg-slate-800 hover:bg-slate-700 disabled:opacity-40 transition-colors"
          >
            <ChevronLeft size={16} />
          </button>
          <span className="text-sm text-slate-400">Страница {page} из {totalPages}</span>
          <button
            onClick={() => setPage(p => Math.min(totalPages, p + 1))}
            disabled={page === totalPages}
            className="p-2 rounded-lg bg-slate-800 hover:bg-slate-700 disabled:opacity-40 transition-colors"
          >
            <ChevronRight size={16} />
          </button>
        </div>
      )}

      {/* Modal */}
      {showModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm">
          <div className="w-full max-w-md card shadow-2xl">
            <h2 className="text-lg font-semibold mb-4">{editTx ? 'Изменить операцию' : 'Добавить операцию'}</h2>
            <form onSubmit={handleSubmit} className="space-y-4">
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-xs text-slate-400 mb-1">Сумма</label>
                  <input
                    type="number"
                    step="0.01"
                    required
                    value={form.amount}
                    onChange={e => setForm(f => ({ ...f, amount: e.target.value }))}
                    className="w-full px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg text-sm focus:outline-none focus:border-blue-500"
                    placeholder="0.00"
                  />
                </div>
                <div>
                  <label className="block text-xs text-slate-400 mb-1">Тип</label>
                  <select
                    value={form.type}
					onChange={e => {
					  const type = e.target.value as 'income' | 'expense'
					  setForm(f => ({
						...f,
						type,
						client_id: type === 'expense' ? '' : f.client_id,
						category: type === 'expense' && f.category === 'Оплата клиента' ? 'Прочее' : f.category,
					  }))
					}}
                    className="w-full px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg text-sm"
                  >
                    <option value="expense">Расход</option>
                    <option value="income">Доход</option>
                  </select>
                </div>
              </div>

			  <div className="grid grid-cols-2 gap-3">
				<div>
				  <label className="block text-xs text-slate-400 mb-1">Валюта операции</label>
				  <select value={form.currency_code} onChange={e => {
					const currency = e.target.value as 'KZT' | 'KGS' | 'USD'
					setForm(f => ({...f, currency_code: currency, exchange_rate: currency === user?.base_currency_code ? '1' : ''}))
				  }} className="w-full px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg text-sm">
					<option value="KZT">₸ KZT</option><option value="KGS">с KGS</option><option value="USD">$ USD</option>
				  </select>
				</div>
				<div>
				  <label className="block text-xs text-slate-400 mb-1">Курс: {user?.base_currency_code || 'KZT'} за 1 {form.currency_code}</label>
				  <input type="number" min="0.0000000001" step="0.0000000001" required={form.currency_code !== user?.base_currency_code} disabled={form.currency_code === user?.base_currency_code} value={form.exchange_rate} onChange={e => setForm(f => ({...f, exchange_rate: e.target.value}))} className="w-full px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg text-sm disabled:opacity-50" placeholder="Введите курс" />
				</div>
			  </div>
			  {form.amount && form.exchange_rate && form.currency_code !== user?.base_currency_code && <p className="text-xs text-slate-400">В учёте: {formatMoney(Number(form.amount) * Number(form.exchange_rate), user?.base_currency_code || 'KZT')}</p>}

			  <div>
				<label className="block text-xs text-slate-400 mb-1">Оплата от клиента</label>
				<select
				  required={form.category === 'Оплата клиента'}
				  value={form.client_id}
				  onChange={e => {
					const selected = clients.find(client => client.id === Number(e.target.value))
					setForm(f => ({
					  ...f,
					  client_id: e.target.value,
					  type: e.target.value ? 'income' : f.type,
					  category: e.target.value ? 'Оплата клиента' : f.category,
					  description: e.target.value && !f.description ? `Оплата от клиента ${selected?.name || ''}` : f.description,
					}))
				  }}
				  className="w-full px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg text-sm"
				>
				  <option value="">Не связано с клиентом</option>
				  {clients.map(client => <option key={client.id} value={client.id}>{client.name}{client.phone ? ` — ${client.phone}` : ''}</option>)}
				</select>
				<p className="text-xs text-slate-500 mt-1">Выберите клиента — операция станет доходом и попадёт в его оплаты. Не добавляйте первоначальный взнос повторно, если он уже указан в карточке клиента.</p>
			  </div>

              <div>
                <label className="block text-xs text-slate-400 mb-1">Описание</label>
                <input
                  type="text"
                  required
                  value={form.description}
                  onChange={e => setForm(f => ({ ...f, description: e.target.value }))}
                    className="w-full px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg text-sm focus:outline-none focus:border-blue-500"
                  placeholder="e.g. Office rent for March"
                />
              </div>

              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-xs text-slate-400 mb-1">Категория</label>
                  <select
                    value={form.category}
					onChange={e => setForm(f => ({ ...f, category: e.target.value, type: e.target.value === 'Оплата клиента' ? 'income' : f.type }))}
                    className="w-full px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg text-sm"
                  >
                    {CATEGORIES.map(c => <option key={c}>{c}</option>)}
                  </select>
                </div>
                <div>
                  <label className="block text-xs text-slate-400 mb-1">Дата</label>
                  <input
                    type="date"
                    required
                    value={form.date}
                    onChange={e => setForm(f => ({ ...f, date: e.target.value }))}
                    className="w-full px-3 py-2 bg-slate-800 border border-slate-700 rounded-lg text-sm"
                  />
                </div>
              </div>

              <div className="flex gap-3 pt-2">
                <button
                  type="button"
                  onClick={closeModal}
                  className="flex-1 py-2 bg-slate-800 hover:bg-slate-700 rounded-lg text-sm transition-colors"
                >
                  Отмена
                </button>
                <button
                  type="submit"
                  disabled={createMutation.isPending || updateMutation.isPending}
                  className="flex-1 py-2 bg-blue-600 hover:bg-blue-500 disabled:opacity-50 rounded-lg text-sm font-medium transition-colors flex items-center justify-center gap-2"
                >
                  {(createMutation.isPending || updateMutation.isPending) && (
                    <Loader2 size={14} className="animate-spin" />
                  )}
                  {editTx ? 'Сохранить' : 'Добавить'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  )
}
